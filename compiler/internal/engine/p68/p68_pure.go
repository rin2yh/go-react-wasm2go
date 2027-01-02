package p68

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p67"
	"unsafe"
)

func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e8, a, e9, fa, fb, E, d, aR, aS, aT, aU, fc, fd, fe, aV, y int32
	var ff, fg, fh, fi, fj, fk, e, aW, X, aX, g, fl, aY, fm, fn, fo int32
	var Y, fp, fq, fr, aZ, fs, ft, fu, fv, fw, z, j, o, fx, a0, a1 int32
	var Z, fy, fz, fA, fB, fC, fD, fE, fF, a2, aa, fG, fH, fI, fJ, fK int32
	var fL, a3, fM, fN, a4, ab, h, a5, fO, fP, fQ, ac, fR, fS, fT, fU int32
	var fV, a6, a7, a8, fW, fX, a9, fY, fZ, f0, f1, f2, ba, f3, bb, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var bc, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, F, G, bd, gw, gx int32
	var gy, ad, gz, gA, be, gB, bf, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, ae, gM, gN, bg, gO, bh, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, af, g5, g6, g7, g8, g9, H, I, bi int32
	var ha, hb, hc, hd, he, hf, ag, hg, hh, hi, hj, hk, hl, hm, J, p int32
	var hn, bj, bk, ah, ho, hp, hq, hr, hs, ht, hu, hv, bl, ai, hw, hx int32
	var hy, hz, hA, hB, bm, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, bn, aj, bo, bp, k, hO, bq, hP, hQ, br, i, hR, hS, bs, hT int32
	var hU, hV, hW, hX, bt, ak, hY, hZ, A, h0, bu, al, h1, h2, B, h3 int32
	var h4, h5, h6, h7, h8, am, bv, bw, l, h9, ia, bx, ib, ic, by, n int32
	var id, ie, bz, ig, ih, ii int32
	var c, ij, ik, il, im, in, io, ip, iq, ir, is, bA, bB, bC, bD, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, bE, iD, bF, iE, iF, iG, iH int64
	var q, iI, iJ, r, bG, bH, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bI int64
	var bJ, bK, bL, iT, iU, iV, iW, bM, bN, bO, iX, bP, iY, bQ, an, ao int64
	var bR, iZ, i0, bS, bT, ap, bU, K, s, aq, bV, bW, i1, i2, i3, i4 int64
	var bX, bY, i5, i6, i7, i8, i9, ja, bZ, b0, jb, jc, jd, je, b1, b2 int64
	var jf, b3, jg, jh, ji, ar, b4, b5, t, b6, b7, jj, jk, jl, jm, b8 int64
	var b9, jn, jo, jp, jq, ca, cb, jr, cc, js, jt, ju, jv, jw, cd, jx int64
	var jy, jz, jA, ce, jB, cf, cg, jC, jD, ch, ci, u, jE, jF, jG, jH int64
	var v, cj, ck, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, cl, cm int64
	var as, at, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, C, cn, co, cp int64
	var au, av, j3, j4, j5, j6, L, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, cq, kh, ki, cr, cs, aw, ax, kj, kk, kl, km, kn, ko, ct, cu int64
	var ay, az, kp, kq, kr, ks, kt, ku, N, kv, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, O, kJ, aA, aB, cv, cw, kK, kL, kM int64
	var kN, kO, kP, cx, cy, cz, cA, kQ, kR, cB, cC, cD, cE, cF, kS, cG int64
	var cH, kT, kU, cI, kV, cJ, cK, kW, kX, kY, kZ, cL, cM, k0, k1, k2 int64
	var k3, k4, k5, cN, cO, k6, k7, k8, k9, la, lb, cP, lc, cQ, cR, ld int64
	var le, cS, lf, aC, aD, lg, lh, li, lj, cT, cU, lk, ll, lm, ln, lo int64
	var lp, lq, lr, ls, lt, cV, lu, lv, lw, lx, ly, cW, cX, cY, cZ, c0 int64
	var lz, c1, c2, c3, lA, c4, c5, c6, lB, c7, c8, P, lC, c9, da, db int64
	var dc, lD, lE, lF, lG, Q, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var dd, lR, lS, de, df, aE, aF, lT, lU, lV, lW, lX, lY, dg, dh, di int64
	var dj, lZ, l4, l5, l6, l7, l8, dk, l9, dl, dm, dn, ma, mb, mc, do int64
	var md, dp, dq, R, me, dr, ds, aG, aH, mf, mg, mh, mi, mj, mk, S int64
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, dt, mv, mw, du, dv, aI int64
	var aJ, mx, my, mz, mA, mB, mC, dw, dx, dy, dz, mD, mE, mF, mG, mH int64
	var mI, T, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int64
	var mX, mY, dA, mZ, dB, dC, dD, m0, dE, dF, dG, dH, m1, m2, m3, m4 int64
	var dI, m5, dJ, dK, m6, m7, m8, m9, na, nb, dL, nc, nd, ne, nf, ng int64
	var nh, ni, dM, dN, nj, nk, nl, nm, nn, no, np, nq, dO, dP, dQ, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, dR, nA, nB, nC, nD, nE, U, nF int64
	var nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, dS int64
	var nV, dT, dU, dV, nW, dW, dX, dY, nX, nY, nZ, dZ, n0, d0, d1, n1 int64
	var n2, n3, n4, n5, n6, d2, n7, n8, n9, oa, ob, oc, od, oe, of, og int64
	var oh, oi, oj, ok, ol, om, on, d3, d4, d5, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ox, oy, oz, oA, d6, d7, oB, d8, oC, d9, aK, aL, ea int64
	var oD, oE, eb, ec, aM, ed, V, w, aN, ee, oF, oG, ef, eg, eh, oH int64
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, ei, ej, oT, ek, oU int64
	var oV, oW, aO, el, em, x, en, eo, oX, oY, oZ, o0, ep, eq, o1, o2 int64
	var o3, o4, er, es, o5, et, o6, o7, o8, o9, pa, eu, pb, pc, pd, pe int64
	var ev, pf, pg, ph, pi, pj, ew, ex, pk, pl, pm, pn, po, pp, pq, pr int64
	var ps, pt, ey, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG int64
	var pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW int64
	var pX, pY, W, pZ, p0, ez, p1, p2, p3, p4, p5, p6, eA, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, eB, qi, eC, eD, qj, qk, aP, ql int64
	var eE, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, aQ, qw, eF, qx, qy int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int64
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int64
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, D, eG, rh, ri int64
	var rj, rk, eH, rl, rm, eI, rn, ro, rp, rq, rr, rs, eJ, rt, ru, rv int64
	var rw, rx, ry, rz, rA, rB, rC, rD int64
	var eK, rE, f, rF, eL, eM, rG, eN, rH, rI, rJ, eO, eP, rK, eQ, rL float64
	var eR, eS, eT, rM, rN, rO, rP, rQ, rR, rS, rT, rU, eU, eV, rV, rW float64
	var rX, rY, eW, eX, rZ, r0, r1, r2, r3, r4, r5, eY, r6, r7, r8, eZ float64
	var e0, r9, sa, sb, sc, e1, e2, e3, e4, e5, e6, sd, e7, se, sf float64
	e8 = m.G0
	a = e8 - 8288
	m.G0 = a
	if 33030144 <= uint32(a+6240) {
		goto C
	}
	e9 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e9-(a+6240)) < 131073 {
		goto C
	}
	Fn8678(m, a+6240)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
C:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	ij = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = ik
	Fn1924(m, a+6224, l1, a+4384)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	E = 0
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	aR = 2
	aS = Fn10106(m, E, aR)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aS))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = base.F64_convert_i32_u(aS)
	aT = Fn10106(m, E, aR)
	b = m.M
	aU = d + aT
	*(*int32)(unsafe.Add(b, uint32(aU))) = E
	il = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = im
	Fn10157(m, a+6192, a+4368, 471712, 5428320)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 72
	eK = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = eK
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = io
	Fn9934(m, a+5376, a+4352)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = is
	Fn9212(m, a+5360, a+4336, a+4320)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = eK
	aV = 0
	y = *(*int32)(unsafe.Add(b, _consts[120]))
	ff = Fn10113(m, y+8577, aV)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = base.F64_convert_i32_u(ff)
	fg = *(*int32)(unsafe.Add(b, uint32(aU)+12))
	if fg == aV {
		goto Z
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = bA
	Fn10157(m, a+6112, a+4304, 435952, 5428392)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = bC
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = iw
	Fn9870(m, a+6144, a+4288, a+4272, a+4256)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
aa:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = bE
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = iD
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bF
	if base.I32_wrap_i64(bE) == 72 {
		goto ab
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = iF
	Fn9115(m, a+6176, a+4208)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = iH
	Fn10116(m, a+4192)
	b = m.M
ab:
	e = d + l1
	rE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	aW = base.I32_trunc_sat_f64_u(rE)
	X = d + aW
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	f = base.F64_convert_i32_u(l1)
	g = 0
b:
	fl = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if fl != 72 {
		goto ac
	}
	aY = *(*int32)(unsafe.Add(b, uint32(X)))
	if aY <= g {
		goto d
	}
	if uint32(aY) <= uint32(g) {
		goto e
	}
	fm = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(fm) <= uint32(g) {
		goto e
	}
	fn = *(*int32)(unsafe.Add(b, uint32(X)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fn+g<<3)))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = q
f:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bO
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iX
	if base.I32_wrap_i64(bO) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = base.F64_convert_i32_u(aW)
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bP
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = iY
	Fn9424(m, a+6128, a+4048, g)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
ae:
	z = a + 6128
	j = g + 1
g:
	bQ = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bQ
	an = *(*int64)(unsafe.Add(b, uint32(z)+8))
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = an
	eN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	o = base.I32_wrap_i64(an)
	if uint32(o+-80) < 12 {
		aq = ao
		goto D
	}
	bR = 0
	if o == 72 {
		K = bR
		goto E
	}
	if o == 195 {
		K = bR
		goto E
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = i0
	Fn9115(m, a+5360, a+4032)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bS
	Fn10116(m, a+4016)
	b = m.M
	rH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	a0 = base.I32_trunc_sat_f64_u(rH)
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	bU = ap & 4294967295
	if bU != 0 {
		goto F
	}
	if a0 != 0 {
		goto F
	}
	K = ap
E:
	if o != 72 {
		aq = K
		goto D
	}
	a1 = base.I32_trunc_sat_f64_u(eN)
	Z = d + a1
	fy = *(*int32)(unsafe.Add(b, uint32(Z)))
	if fy == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if fz == 0 {
		goto h
	}
	fA = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+fA)))
	if s == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = s
i:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = b2
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jf
	if base.I32_wrap_i64(b2) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = base.F64_convert_i32_u(a1)
	b3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = b3
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = jg
	Fn9424(m, a+6064, a+4000, 0)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
ag:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ji
	ar = K
G:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = b4
	if o != 72 {
		goto ah
	}
	a2 = base.I32_trunc_sat_f64_u(eN)
	aa = d + a2
	fG = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(fG) < 2 {
		goto j
	}
	fH = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(fH) <= 1 {
		goto j
	}
	fI = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+fI)+8))
	if t == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = t
k:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cb
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = jr
	if base.I32_wrap_i64(cb) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = base.F64_convert_i32_u(a2)
	cc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = cc
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = js
	Fn9424(m, a+6032, a+3824, 1)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
aj:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ju
H:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = jw
	a3 = 0
	cd = ar
ak:
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = jy
	if cd != 0 {
		goto al
	}
	if a3 == 0 {
		goto am
	}
al:
	Fn10117(m)
	b = m.M
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = jA
	Fn9116(m, a+5360, a+3808)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
am:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = ce
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jB
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cf
	cg = ce & 4294967295
	if cg == 72 {
		goto an
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = jD
	Fn9115(m, a+5360, a+3792)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ch
	Fn10116(m, a+3776)
	b = m.M
an:
	rI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	a4 = base.I32_trunc_sat_f64_u(rI)
	ab = d + a4
	h = 0
ao:
	if cg != 72 {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(ab)))
	if a5 <= h {
		goto l
	}
	if uint32(a5) <= uint32(h) {
		goto m
	}
	fO = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(fO) <= uint32(h) {
		goto m
	}
	fP = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+fP+h<<3)))
	if u == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(u) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = u
n:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = d7
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = oB
	if base.I32_wrap_i64(d7) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = base.F64_convert_i32_u(a4)
	d8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d8
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = oC
	Fn9424(m, a+5984, a+1008, h)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
ar:
	J = h + 1
o:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = d9
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aL
	eY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	p = base.I32_wrap_i64(aL)
	if uint32(p+-80) < 12 {
		aN = aK
		goto I
	}
	ea = 0
	if p == 72 {
		V = ea
		goto J
	}
	if p == 195 {
		V = ea
		goto J
	}
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = oE
	Fn9115(m, a+5360, a+992)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eb
	Fn10116(m, a+976)
	b = m.M
	r6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	bj = base.I32_trunc_sat_f64_u(r6)
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	ed = aM & 4294967295
	if ed != 0 {
		goto K
	}
	if bj != 0 {
		goto K
	}
	V = aM
J:
	if p != 72 {
		aN = V
		goto I
	}
	bk = base.I32_trunc_sat_f64_u(eY)
	ah = d + bk
	ho = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ho == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if hp == 0 {
		goto p
	}
	hq = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+hq)))
	if w == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(w) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = w
q:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ej
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = oT
	if base.I32_wrap_i64(ej) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = base.F64_convert_i32_u(bk)
	ek = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ek
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = oU
	Fn9424(m, a+5920, a+960, 0)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
at:
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = oW
	aO = V
L:
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = el
	if p != 72 {
		goto au
	}
	bl = base.I32_trunc_sat_f64_u(eY)
	ai = d + bl
	hw = *(*int32)(unsafe.Add(b, uint32(ai)))
	if uint32(hw) < 2 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if uint32(hx) <= 1 {
		goto r
	}
	hy = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+hy)+8))
	if x == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(x) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = x
s:
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = es
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = o5
	if base.I32_wrap_i64(es) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = base.F64_convert_i32_u(bl)
	et = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = et
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = o6
	Fn9424(m, a+5888, a+784, 1)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
aw:
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = o8
M:
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = pa
	bm = 0
	eu = aO
ax:
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = pc
	if eu != 0 {
		goto ay
	}
	if bm == 0 {
		goto az
	}
ay:
	Fn10117(m)
	b = m.M
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = pe
	Fn9116(m, a+5360, a+768)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
az:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = f
	ev = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	r7 = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = r7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ev
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = pf
	Fn10157(m, a+5872, a+752, 487464, 5428464)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = pj
	Fn10157(m, a+5840, a+736, 268120, 5428536)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ew
	Fn10157(m, a+5808, a+720, 433120, 5428608)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = pn
	Fn10157(m, a+5776, a+704, 368, 5428680)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = pp
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = pt
	Fn9870(m, a+5088, a+688, a+672, a+656)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	if base.B2i32(ey == 0) == 0 {
		goto aA
	}
	eZ = float64(1)
aB:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = eZ
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = pv
	Fn10157(m, a+5744, a+640, 139328, 5428752)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	if pw&4294967167 != 67 {
		goto aC
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = px
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = py
aD:
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = pE
	Fn10157(m, a+5712, a+608, 136616, 5428824)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	if pF&4294967167 != 67 {
		goto aE
	}
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = pH
aF:
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = pN
	Fn10157(m, a+5680, a+576, 368, 5428896)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	if pO&4294967167 != 67 {
		goto aG
	}
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = pQ
aH:
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = pV
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = pY
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = 4694343110715506688
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = 4694343385593413632
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = 4693625541939429376
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = p0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = 4662254757212061696
	bn = 7
	Fn10143(m, a+5648, bn, a+4976)
	b = m.M
	aj = Fn10106(m, 0, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = f
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[163]))))
	e0 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = base.I64_extend_i32_u(bo) & 255
	bp = 3
	Fn9120(m, a+5600, bp)
	b = m.M
	r9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	k = d + base.I32_trunc_sat_f64_u(r9)
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(bo)
	hO = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(hO)
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(bn)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = e0
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[165])))
	if bq != 0 {
		goto aI
	}
	hP = Fn10115(m, 709696)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = base.F64_convert_i32_u(hP)
	ez = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ez
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = p3
	Fn9394(m, a+5360, a+544, 2468904, a+528)
	b = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
aJ:
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p5
	Fn10112(m, aj, 0, a+512)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aj))) = 1
	br = 4
	Fn9120(m, a+5584, br)
	b = m.M
	sa = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	i = d + base.I32_trunc_sat_f64_u(sa)
	hR = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(hR)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4694342492240216064
	sb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = sb
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(p6)
	hS = 1864
	*(*uint16)(unsafe.Add(b, uint32(i)+18)) = uint16(hS)
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(br)
	bs = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[168])))
	if bs != 0 {
		goto aK
	}
	hT = Fn10115(m, 709736)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = base.F64_convert_i32_u(hT)
	eA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eA
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p9
	Fn9394(m, a+5360, a+496, 2468976, a+480)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
aL:
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = qb
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = qh
	Fn9876(m, a+5360, a+464, a+448, a+432, a+416)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = f
	eB = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1120)))
	sc = *(*float64)(unsafe.Add(b, uint32(e)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = sc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eB
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = qi
	Fn10157(m, a+5360, a+400, 487464, 5428968)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = eC
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = qk
	Fn10157(m, a+5360, a+384, 139328, 5429040)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aP
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ql
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	if aP != 1 {
		goto aM
	}
	A = base.B2i32(eE == 1) & base.F64_eq(e2, e1)
t:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_s(A)
	if A == 0 {
		goto aN
	}
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = qu
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = qv
	Fn10157(m, a+5360, a+304, 136616, 5429112)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = aQ
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = qw
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	if aQ != 1 {
		goto aO
	}
	B = base.B2i32(eF == 1) & base.F64_eq(e4, e3)
c:
	e5 = base.F64_convert_i32_s(B)
aP:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = e5
aN:
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = qG
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if qH&4294967167 != 67 {
		goto aQ
	}
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = qJ
aR:
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if qO&4294967167 != 67 {
		goto aS
	}
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = qQ
aT:
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = qW
	Fn10157(m, a+5760, a+192, 139328, 5429184)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	if qX&4294967167 != 67 {
		goto aU
	}
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = qY
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = qZ
aV:
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = q2
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q5
	Fn10157(m, a+5728, a+160, 136616, 5429256)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	if q6&4294967167 != 67 {
		goto aW
	}
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = q8
aX:
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = rc
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = re
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = rg
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = 4694344828702425088
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = D
	eG = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = 4694345034860855296
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = ri
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = eG
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = rk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = D
	eH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = eH
	Fn10143(m, a+5696, 9, a+4800)
	b = m.M
	am = Fn10106(m, 0, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = f
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[163]))))
	e6 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = base.I64_extend_i32_u(bv) & 255
	bw = 3
	Fn9120(m, a+5360, bw)
	b = m.M
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = rm
	sd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	l = d + base.I32_trunc_sat_f64_u(sd)
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(bv)
	h9 = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(h9)
	ia = 7
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(ia)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = e6
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = eH
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(bw)
	bx = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[189])))
	if bx != 0 {
		goto aY
	}
	ib = Fn10115(m, 709896)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(ib)
	eI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eI
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = rp
	Fn9394(m, a+5360, a+128, 2469048, a+112)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
aZ:
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = rr
	Fn10112(m, am, 0, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+am))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 72
	e7 = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = e7
	by = 3
	Fn9120(m, a+5616, by)
	b = m.M
	se = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	n = d + base.I32_trunc_sat_f64_u(se)
	id = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(id)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4694344210227134464
	sf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(b, uint32(n)+32)) = sf
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*uint8)(unsafe.Add(b, uint32(n)+17)) = uint8(rs)
	ie = 72
	*(*uint8)(unsafe.Add(b, uint32(n)+18)) = uint8(ie)
	*(*float64)(unsafe.Add(b, uint32(n)+40)) = e7
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(by)
	bz = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[192])))
	if bz != 0 {
		goto a0
	}
	ig = Fn10115(m, 709936)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = base.F64_convert_i32_u(ig)
	eJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eJ
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = rv
	Fn9394(m, a+5360, a+80, 2469120, a+64)
	b = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
a1:
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a))) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = rD
	Fn9876(m, a+5360, a+48, a+32, a+16, a)
	b = m.M
	ii = m.ExcPending
	if ii == 0 {
		h = J
		goto ao
	}
a:
	return
Z:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = iA
	Fn8739(m, a+5360, a+4240, a+4224)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = iC
	goto aa
e:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = bN
	goto f
d:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if iM != 0 {
		goto a2
	}
	rG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if base.I32_trunc_sat_f64_u(rG) == 0 {
		goto a3
	}
a2:
	Fn10117(m)
	b = m.M
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = iO
	Fn9116(m, a+5360, a+4144)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
a3:
	iP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = iS
	Fn10157(m, a+5360, a+4128, 434816, 5432568)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = bJ
	bK = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = bK
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = bI
	iT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	iU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = iT
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = iW
	Fn9876(m, a+5360, a+4112, a+4096, a+4080, a+4064)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(b, uint32(l0))) = bM
	m.G0 = a + 8288
	return
ac:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = iJ
	Fn9207(m, a+6096, a+4176)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	rF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	Y = d + base.I32_trunc_sat_f64_u(rF)
	fp = *(*int32)(unsafe.Add(b, uint32(Y)))
	if uint32(fp) < 3 {
		goto u
	}
	fq = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(fq) <= 2 {
		goto u
	}
	fr = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fr)+16))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = r
v:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	if 1 < uint64(bH+-1) {
		goto a5
	}
	eL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) != 1 {
		z = a + 6096
		j = g
		goto g
	}
	goto d
ad:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
u:
	bG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = bG
	goto v
a4:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
a5:
	aZ = a + 6096
	if bH == 0 {
		z = aZ
		j = g
		goto g
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = iL
	fs = Fn10003(m, a+4160)
	b = m.M
	if fs == 0 {
		z = aZ
		j = g
		goto g
	}
	goto d
h:
	b1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = b1
	goto i
F:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ja
	Fn9207(m, a+5360, a+3984)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bZ
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = jc
	Fn9207(m, a+5360, a+3968)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = je
	a3 = base.B2i32(bU == 0) | base.B2i32(a0 != 0)
	cd = ap
	goto ak
D:
	if o&-129 != 67 {
		goto a6
	}
	bV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = bV
	bW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = bW
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = bW
	Fn9060(m, a+5360, a+3920, a+3904)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = i4
	ar = aq
	goto G
af:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
a6:
	bX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = bX
	bY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = bY
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bY
	Fn9878(m, a+5360, a+3952, a+3936)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = i8
	ar = aq
	goto G
j:
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = ca
	goto k
ah:
	if o&-129 != 67 {
		goto a7
	}
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = b6
	b7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = b7
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = b7
	Fn9060(m, a+5360, a+3856, a+3840)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jm
	goto H
ai:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
a7:
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = b8
	b9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = b9
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = b9
	Fn9878(m, a+5360, a+3888, a+3872)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jq
	goto H
m:
	d6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = d6
	goto n
l:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if jK != 0 {
		goto a8
	}
	rK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(rK) == 0 {
		goto a9
	}
a8:
	Fn10117(m)
	b = m.M
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = jM
	Fn9116(m, a+5360, a+3728)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
a9:
	a6 = 0
	a7 = Fn10106(m, a6, 2)
	b = m.M
	a8 = d + a7
	*(*int32)(unsafe.Add(b, uint32(a8))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = 72
	eQ = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = eQ
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = jO
	Fn9920(m, a+4736, a+3712)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = jS
	Fn9212(m, a+5360, a+3696, a+3680)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eQ
	a9 = 0
	fY = Fn10113(m, y+8578, a9)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(fY)
	fZ = *(*int32)(unsafe.Add(b, uint32(a8)+12))
	if fZ == a9 {
		goto ba
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = cl
	Fn10157(m, a+5360, a+3664, 435952, 5429472)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = as
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = jW
	Fn9870(m, a+6016, a+3648, a+3632, a+3616)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
bb:
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = C
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = C
	if C == 0 {
		goto N
	}
	rL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	ba = base.I32_trunc_sat_f64_u(rL)
	if C != 7 {
		goto bc
	}
	if ba == 0 {
		goto N
	}
bc:
	f3 = Fn10113(m, y+8579, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = base.F64_convert_i32_u(f3)
	bb = base.I32_wrap_i64(C)
	if bb == 81 {
		goto bd
	}
	if bb != 72 {
		goto be
	}
	f4 = *(*int32)(unsafe.Add(b, uint32(d+ba)+12))
	if f4 == 0 {
		goto bf
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = co
	Fn10157(m, a+5360, a+3424, 97256, 5429904)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = au
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = j6
	Fn9870(m, a+6000, a+3408, a+3392, a+3376)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
bg:
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ke
O:
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = kI
	Fn9900(m, a+5360, a+3248, a+3232)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	if O == 0 {
		goto P
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	if O != 7 {
		goto bh
	}
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		goto P
	}
bh:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = O
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = kJ
	Fn10157(m, a+5360, a+3216, 434760, 5430048)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = aB
	cv = 4684288695354785792
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aA
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = kN
	Fn9876(m, a+5360, a+3200, a+3184, a+3168, a+3152)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	g = j
	goto b
ap:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = jF
	Fn9207(m, a+5360, a+3760)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = jH
	rJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	ac = d + base.I32_trunc_sat_f64_u(rJ)
	fR = *(*int32)(unsafe.Add(b, uint32(ac)))
	if uint32(fR) < 3 {
		goto w
	}
	fS = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(fS) <= 2 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+fT)+16))
	if v == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(v) {
		goto bi
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = v
x:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	if 1 < uint64(ck+-1) {
		goto bj
	}
	eO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) != 1 {
		J = h
		goto o
	}
	goto l
aq:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
w:
	cj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = cj
	goto x
bi:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto x
bj:
	if ck == 0 {
		J = h
		goto o
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = jJ
	fU = Fn10003(m, a+3744)
	b = m.M
	if fU == 0 {
		J = h
		goto o
	}
	goto l
ba:
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = j0
	Fn8739(m, a+5360, a+3600, a+3584)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = j2
	goto bb
Q:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = kC
	goto O
y:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = N
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = N
	Fn9106(m, a+5360, a+3472, a+3456, a+3440)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kA
	goto Q
N:
	Fn10017(m, 42, 97192)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ct
	Fn10157(m, a+5360, a+3312, 97256, 6289080)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ay
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ks
	Fn9870(m, a+5360, a+3296, a+3280, a+3264)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ku
	goto O
bd:
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = kg
	Fn8778(m, a+4704, a+3568)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	if 1 < uint64(cq+-1) {
		goto bk
	}
	eR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto R
	}
	goto y
bf:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = L
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ka
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = L
	Fn8733(m, a+5360, a+3360, a+3344, a+3328)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = kc
	goto bg
R:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cr
	Fn10157(m, a+5360, a+3536, 97256, 5429976)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aw
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = km
	Fn9870(m, a+5360, a+3520, a+3504, a+3488)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ko
	goto Q
bk:
	if cq == 0 {
		goto y
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = ki
	f8 = Fn10003(m, a+3552)
	b = m.M
	if f8 == 0 {
		goto y
	}
	goto R
P:
	kO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = kP
	Fn10157(m, a+5360, a+3136, 214592, 5430120)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cx
	Fn10157(m, a+5360, a+3120, 139232, 5430192)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cz
	gk = Fn10129(m, a+3104, 139328, 6)
	b = m.M
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kR
	rM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	bc = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(rM))+12))
	if gk == 0 {
		goto bl
	}
	if bc == 0 {
		goto bm
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = cB
	Fn10157(m, a+5360, a+3088, 111680, 5430264)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cE
	cF = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rN = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = rN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cF
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = kS
	Fn10157(m, a+5360, a+3072, 183736, 5430336)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cG
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = kU
	cI = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rO = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = rO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cI
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = kV
	Fn10157(m, a+5792, a+3056, 188632, 5430408)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cJ
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = kZ
	Fn9870(m, a+5360, a+3040, a+3024, a+3008)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = cM
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = k5
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cM
	Fn9876(m, a+5360, a+2992, a+2976, a+2960, a+2944)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = cO
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = k9
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cN
	Fn9870(m, a+5360, a+2928, a+2912, a+2896)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = lb
	g = j
	goto b
bl:
	if bc == 0 {
		goto bn
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cW
	Fn10157(m, a+5360, a+2688, 111680, 5430624)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cZ
	c0 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rR = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = rR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c0
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = lz
	Fn10157(m, a+5360, a+2672, 195976, 5430696)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c1
	ad = Fn10106(m, 0, 2)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 37
	rS = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = rS
	c3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c3
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = lA
	Fn10157(m, a+5360, a+2656, 196040, 5430768)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c5
	c6 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rT = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = rT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c6
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = lB
	Fn10157(m, a+5360, a+2640, 186728, 5430840)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c7
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = P
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = lC
	if P == 0 {
		goto S
	}
	rU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	be = base.I32_trunc_sat_f64_u(rU)
	if P != 7 {
		goto bo
	}
	if be == 0 {
		goto S
	}
bo:
	gB = Fn10113(m, y+8580, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = base.F64_convert_i32_u(gB)
	bf = base.I32_wrap_i64(P)
	if bf == 81 {
		goto bp
	}
	if bf != 72 {
		goto bq
	}
	gC = *(*int32)(unsafe.Add(b, uint32(d+be)+12))
	if gC == 0 {
		goto br
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c9
	Fn10157(m, a+5632, a+2480, 97256, 5431272)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = db
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = lG
	Fn9870(m, a+5664, a+2464, a+2448, a+2432)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
bs:
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = lO
T:
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = nN
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = nS
	Fn9870(m, a+5360, a+2304, a+2288, a+2272)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = nU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = f
	dS = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	r2 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = r2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dS
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = nV
	Fn10157(m, a+5360, a+2256, 179528, 5431416)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = dT
	dV = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	r3 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = r3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = dV
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = nW
	Fn10157(m, a+5360, a+2240, 183536, 5431488)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	r4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = r4
	dW = 4681372515640016896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = dW
	dX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = dY
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = nX
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = nZ
	Fn9870(m, a+5520, a+2224, a+2208, a+2192)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	ag = Fn10106(m, 0, 2)
	b = m.M
	r5 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = r5
	dZ = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = dZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = n0
	Fn10157(m, a+5488, a+2176, 188632, 5431560)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = d0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = n4
	Fn9870(m, a+4576, a+2160, a+2144, a+2128)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = n6
	Fn10112(m, ag, 0, a+2112)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ag))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(ag)
	d2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d2
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = od
	Fn9876(m, a+5440, a+2096, a+2080, a+2064, a+2048)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = oj
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ol
	Fn9876(m, a+4560, a+2032, a+2016, a+2000, a+1984)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = on
	Fn10112(m, ad, 0, a+1968)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ad))) = 1
	d3 = 4683242784918863872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = d3
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = base.F64_convert_i32_u(ad)
	d4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = d4
	d5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = d4
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = op
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = or
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = d3
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = os
	Fn9876(m, a+5408, a+1952, a+1936, a+1920, a+1904)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = oy
	Fn9870(m, a+5360, a+1888, a+1872, a+1856)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = oA
	g = j
	goto b
bm:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = f
	cP = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rP = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = rP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cP
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = lc
	Fn10157(m, a+5360, a+2880, 183736, 5430480)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = f
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = le
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cQ
	cS = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rQ = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = rQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cS
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = lf
	Fn10157(m, a+5360, a+2864, 188632, 5430552)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aC
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = lj
	Fn9870(m, a+5360, a+2848, a+2832, a+2816)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = cU
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = lp
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cU
	Fn9876(m, a+5360, a+2800, a+2784, a+2768, a+2752)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = lr
	F = Fn10049(m, aX, 72)
	b = m.M
	G = d + F
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = F + 16
	bd = 0
	*(*int32)(unsafe.Add(b, uint32(G))) = bd
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = lt
	Fn10109(m, F, bd, a+2736)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(G))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = base.F64_convert_i32_u(F)
	cV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = cV
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = lw
	Fn9301(m, a+5360, a+2720, a+2704)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ly
	g = j
	goto b
U:
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = nM
	goto T
z:
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = U
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = nI
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = U
	Fn9106(m, a+5360, a+2528, a+2512, a+2496)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = nK
	goto U
A:
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = mW
	Fn9870(m, a+5360, a+1472, a+1456, a+1440)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = mY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = f
	dA = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rZ = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = rZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dA
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = mZ
	Fn10157(m, a+5360, a+1424, 179528, 5432352)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = dC
	dD = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	r0 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = r0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dD
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = m0
	Fn10157(m, a+5360, a+1408, 183536, 5432424)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = dF
	dG = 4681372515640016896
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = dG
	dH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dE
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = m2
	Fn9870(m, a+5360, a+1392, a+1376, a+1360)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = m4
	af = Fn10106(m, 0, 2)
	b = m.M
	r1 = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = r1
	dI = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dI
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = m5
	Fn10157(m, a+5360, a+1344, 188632, 5432496)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dJ
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = m9
	Fn9870(m, a+4464, a+1328, a+1312, a+1296)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = nb
	Fn10112(m, af, 0, a+1280)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+af))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = base.F64_convert_i32_u(af)
	dL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dL
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ni
	Fn9876(m, a+5360, a+1264, a+1248, a+1232, a+1216)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = dN
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = no
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dN
	Fn9876(m, a+4448, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = nq
	Fn10112(m, ae, 0, a+1136)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ae))) = 1
	dO = 4683242784918863872
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = dO
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_convert_i32_u(ae)
	dP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dP
	dQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dP
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = nu
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dO
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = nv
	Fn9876(m, a+5360, a+1120, a+1104, a+1088, a+1072)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = nx
	H = Fn10049(m, aX, 72)
	b = m.M
	I = d + H
	*(*int64)(unsafe.Add(b, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(I)+4)) = H + 16
	bi = 0
	*(*int32)(unsafe.Add(b, uint32(I))) = bi
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = nz
	Fn10109(m, H, bi, a+1056)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(I))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = base.F64_convert_i32_u(H)
	dR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dR
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = nC
	Fn9301(m, a+5360, a+1040, a+1024)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = nE
	g = j
	goto b
V:
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = mQ
	goto A
B:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = T
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = mM
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = T
	Fn9106(m, a+5360, a+1696, a+1680, a+1664)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = mO
	goto V
W:
	Fn10017(m, 42, 97192)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 97192)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = f
	dk = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rV = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = rV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dk
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = l9
	Fn10157(m, a+5360, a+1840, 195976, 5431632)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = dl
	ae = Fn10106(m, 0, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = f
	dn = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rW = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = rW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dn
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ma
	Fn10157(m, a+5856, a+1824, 196040, 5431704)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = mc
	do = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[237]))))
	rX = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = rX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = do
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = md
	Fn10157(m, a+5360, a+1808, 186728, 5431776)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = dp
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = R
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = me
	if R == 0 {
		goto W
	}
	rY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	bg = base.I32_trunc_sat_f64_u(rY)
	if R != 7 {
		goto bt
	}
	if bg == 0 {
		goto W
	}
bt:
	gO = Fn10113(m, y+8581, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = base.F64_convert_i32_u(gO)
	bh = base.I32_wrap_i64(R)
	if bh == 81 {
		goto bu
	}
	if bh != 72 {
		goto bv
	}
	gP = *(*int32)(unsafe.Add(b, uint32(d+bg)+12))
	if gP == 0 {
		goto bw
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dr
	Fn10157(m, a+5360, a+1648, 97256, 5432208)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aG
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = mi
	Fn9870(m, a+5360, a+1632, a+1616, a+1600)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = mk
bx:
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ms
	goto A
bq:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = dg
	Fn10157(m, a+5360, a+2368, 97256, 6289152)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = di
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = lZ
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = l6
	Fn9870(m, a+5360, a+2352, a+2336, a+2320)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = l8
	goto T
bp:
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = lQ
	Fn8778(m, a+4624, a+2624)
	b = m.M
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	if 1 < uint64(dd+-1) {
		goto by
	}
	eU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto X
	}
	goto z
br:
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = Q
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = lK
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = Q
	Fn8733(m, a+5360, a+2416, a+2400, a+2384)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = lM
	goto bs
X:
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = de
	Fn10157(m, a+5360, a+2592, 97256, 5431344)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aE
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = lW
	Fn9870(m, a+5360, a+2576, a+2560, a+2544)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = lY
	goto U
by:
	if dd == 0 {
		goto z
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = lS
	gG = Fn10003(m, a+2608)
	b = m.M
	if gG == 0 {
		goto z
	}
	goto X
bv:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dw
	Fn10157(m, a+5456, a+1536, 97256, 6289224)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dy
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = mG
	Fn9870(m, a+5360, a+1520, a+1504, a+1488)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = mI
	goto A
bu:
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = mu
	Fn8778(m, a+4512, a+1792)
	b = m.M
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	if 1 < uint64(dt+-1) {
		goto bz
	}
	eW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto Y
	}
	goto B
bw:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = S
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = mo
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = S
	Fn8733(m, a+5360, a+1584, a+1568, a+1552)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = mq
	goto bx
Y:
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = du
	Fn10157(m, a+5360, a+1760, 97256, 5432280)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aI
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = mA
	Fn9870(m, a+5360, a+1744, a+1728, a+1712)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = mC
	goto V
bz:
	if dt == 0 {
		goto B
	}
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = mw
	gT = Fn10003(m, a+1776)
	b = m.M
	if gT == 0 {
		goto B
	}
	goto Y
p:
	ei = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = ei
	goto q
K:
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = oM
	Fn9207(m, a+5952, a+944)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = oP
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = oQ
	Fn9207(m, a+5360, a+928)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = oS
	bm = base.B2i32(ed == 0) | base.B2i32(bj != 0)
	eu = aM
	goto ax
I:
	if p&-129 != 67 {
		goto bA
	}
	ee = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = ee
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = oG
	ef = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ee
	Fn9060(m, a+5936, a+880, a+864)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	aO = aN
	goto L
as:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto q
bA:
	eg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = eg
	eh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = eh
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = oI
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eh
	Fn9878(m, a+5360, a+912, a+896)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = oK
	aO = aN
	goto L
r:
	er = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = er
	goto s
au:
	if p&-129 != 67 {
		goto bB
	}
	en = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = en
	eo = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = eo
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = oY
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eo
	Fn9060(m, a+5360, a+816, a+800)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = o0
	goto M
av:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto s
bB:
	ep = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = ep
	eq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = eq
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = o2
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eq
	Fn9878(m, a+5360, a+848, a+832)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = o4
	goto M
aA:
	r8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[279])))
	eZ = base.F64_convert_i32_u(base.B2i32(ey == 7) & base.B2i32(base.I32_trunc_sat_f64_u(r8) == 0))
	goto aB
aC:
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = pA
	Fn9072(m, a+5360, a+624)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto aD
aE:
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = pJ
	Fn9072(m, a+5360, a+592)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto aF
aG:
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = pS
	Fn9072(m, a+5360, a+560)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto aH
aI:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(bq)
	goto aJ
aK:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(bs)
	goto aL
aM:
	bt = base.I32_wrap_i64(eE)
	ak = base.I32_wrap_i64(aP)
	if ak&-129 != 67 {
		goto bC
	}
	if bt&-129 == 67 {
		qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
		*(*int64)(unsafe.Add(b, uint32(a)+344)) = qm
		qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
		*(*int64)(unsafe.Add(b, uint32(a)+336)) = qn
		qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
		*(*int64)(unsafe.Add(b, uint32(a)+320)) = qo
		qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
		*(*int64)(unsafe.Add(b, uint32(a)+328)) = qp
		hY = Fn10130(m, a+336, a+320)
		b = m.M
		A = hY
		goto t
	}
bC:
	if ak != bt {
		e5 = float64(0)
		goto aP
	}
	if ak == 4 {
		qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
		*(*int64)(unsafe.Add(b, uint32(a)+376)) = qq
		qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
		*(*int64)(unsafe.Add(b, uint32(a)+368)) = qr
		qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
		*(*int64)(unsafe.Add(b, uint32(a)+352)) = qs
		qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
		*(*int64)(unsafe.Add(b, uint32(a)+360)) = qt
		hZ = Fn10146(m, a+368, a+352)
		b = m.M
		A = base.B2i32(hZ == 0)
		goto t
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(e2) == base.I32_trunc_sat_f64_u(e1))
	goto t
aO:
	bu = base.I32_wrap_i64(eF)
	al = base.I32_wrap_i64(aQ)
	if al&-129 != 67 {
		goto bD
	}
	if bu&-129 == 67 {
		qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(b, uint32(a)+264)) = qx
		qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(b, uint32(a)+256)) = qy
		qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(b, uint32(a)+240)) = qz
		qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
		*(*int64)(unsafe.Add(b, uint32(a)+248)) = qA
		h1 = Fn10130(m, a+256, a+240)
		b = m.M
		B = h1
		goto c
	}
bD:
	if al != bu {
		B = 0
		goto c
	}
	if al == 4 {
		qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(b, uint32(a)+296)) = qB
		qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(b, uint32(a)+288)) = qC
		qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
		*(*int64)(unsafe.Add(b, uint32(a)+272)) = qD
		qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
		*(*int64)(unsafe.Add(b, uint32(a)+280)) = qE
		h2 = Fn10146(m, a+288, a+272)
		b = m.M
		B = base.B2i32(h2 == 0)
		goto c
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(e4) == base.I32_trunc_sat_f64_u(e3))
	goto c
aQ:
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = qK
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = qL
	Fn9072(m, a+5360, a+224)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto aR
aS:
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = qS
	Fn9072(m, a+5360, a+208)
	b = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto aT
aU:
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q1
	Fn9072(m, a+5360, a+176)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto aV
aW:
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ra
	Fn9072(m, a+5360, a+144)
	b = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto aX
aY:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(bx)
	goto aZ
a0:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(bz)
	goto a1
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hA, b, hB, hC, hD, hE, hF, hG, hH, cg, c, u, hI, v, aU, hJ int32
	var ch, ci, cj, hK, hL, ck, w, hM, x, aV, hN, cl, cm, cn, hO, hP int32
	var co, y, hQ, z, aW, hR, cp, cq, cr, hS, hT, aX, cs, hU, hV, aY int32
	var ct, hW, hX, aZ, cu, hY, hZ, a0, cv, h0, h1, h2, h3, h4, cw, A int32
	var h5, B, a1, h6, cx, cy, cz, h7, h8, h9, ia, ib, ic, id, ie, cA int32
	var C, ig, D, a2, ih, cB, cC, cD, ii, ij, ik, il, E, im, in, cE int32
	var F, io, G, a3, ip, cF, cG, cH, iq, ir, is, cI, H, it, I, a4 int32
	var iu, cJ, cK, cL, iv, iw, ix, cM, J, iy, K, a5, iz, cN, cO, cP int32
	var iA, iB, iC, iD, iE, cQ, L, iF, N, a6, iG, cR, cS, cT, iH, iI int32
	var iJ, cU, O, iK, P, a7, iL, cV, cW, cX, iM, iN, iO, cY, Q, iP int32
	var R, a8, iQ, cZ, c0, c1, iR, iS, iT, iU, iV, c2, S, iW, T, a9 int32
	var iX, c3, c4, c5, iY, iZ, c6, U, i0, V, ba, i1, c7, c8, c9, i2 int32
	var i3, i4, da, W, i5, X, bb, i6, db, dc, dd, i7, i8, de, Y, i9 int32
	var Z, bc, ja, df, dg, dh, jb, jc, jd, je, di, aa, jf, ab, bd, jg int32
	var dj, dk, dl, jh, ji, jj, jk, jl, dm, dn, ac, jm, ad, be, jn, do int32
	var dp, dq, jo, jp, jq, jr, js, ae, af, dr, jt, ju, jv, jw, jx, ds int32
	var jy, dt, ag, jz, ah, bf, jA, du, dv, dw, jB, jC, jD, jE, jF, ai int32
	var aj, dx, jG, jH, jI, jJ, jK, jL, jM, dy, ak, jN, al, bg, jO, dz int32
	var dA, dB, jP, jQ, jR, dC, am, jS, an, bh, jT, dD, dE, dF, jU, jV int32
	var jW, jX, jY, dG, dH, ao, jZ, ap, bi, j0, dI, dJ, dK, j1, j2, j3 int32
	var j4, j5, aq, ar, dL, j6, j7, j8, j9, dM, as, ka, at, bj, kb, dN int32
	var dO, dP, kc, kd, ke, dQ, au, kf, av, bk, kg, dR, dS, dT, kh, ki int32
	var kj, dU, aw, kk, ax, bl, kl, dV, dW, dX, km, kn, ko, kp, kq, dY int32
	var ay, kr, az, bm, ks, dZ, d0, d1, kt, ku, kv, d2, aA, kw, aB, bn int32
	var kx, d3, d4, d5, ky, kz, bo, kA, kB, d6, aC, kC, aD, bp, kD, d7 int32
	var d8, d9, kE, kF, kG, kH, kI, kJ, aE, aF, ea, kK, kL, kM, eb, aG int32
	var kN, aH, bq, kO, ec, ed, ee, kP, kQ, kR, kS, kT, kU, kV, ef, aI int32
	var kW, aJ, br, kX, eg, eh, ei, kY, ej, ek, kZ, k0, k1, el, aK, k2 int32
	var aL, bs, k3, em, en, eo, k4, k5, k6, k7, k8, ep, aM, k9, aN, bt int32
	var la, eq, er, es, lb, lc, et, aO, ld, aP, bu, le, eu, ev, ew, lf int32
	var lg, lh, li int32
	var d, ex, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int64
	var lx, ly, lz, lA, bv, lB, lC, lD, ey, ez, lE, lF, lG, lH, lI, lJ int64
	var eA, lK, eB, eC, lL, lM, lN, lO, lP, lQ, lR, lS, eD, eE, lT, lU int64
	var lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, n, eF int64
	var mt, mu, eG, eH, mv, mw, eI, mx, my, mz, mA, mB, mC, mD, mE, bw int64
	var bx, eJ, eK, mF, mG, mH, mI, mJ, mK, mL, mM, by, bz, eL, eM, mN int64
	var mO, mP, mQ, mR, mS, f, mT, mU, mV, mW, eN, mX, mY, bA, bB, mZ int64
	var m0, m1, m2, eO, eP, m3, m4, eQ, m5, m6, m7, m8, m9, na, nb, nc int64
	var bC, bD, eR, eS, nd, ne, eT, nf, ng, nh, ni, nj, nk, eU, eV, nl int64
	var nm, nn, no, bE, np, nq, nr, bF, ns, nt, nu, nv, nw, nx, ny, eW int64
	var eX, eY, eZ, nz, nA, nB, nC, nD, nE, nF, nG, bG, bH, e0, e1, nH int64
	var nI, e2, e3, nJ, nK, nL, nM, nN, nO, e4, e5, nP, nQ, nR, nS, bI int64
	var nT, nU, nV, bJ, nW, nX, nY, i, g, aQ, nZ, n0, n1, n2, e6, e7 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, bK, bL, e8, e9, ob, oc, fa, od int64
	var oe, fb, of, og, oh, oi, oj, ok, bM, bN, ol, om, on, oo, op, oq int64
	var or, os, ot, ou, bO, bP, fc, fd, ov, ow, fe, ox, oy, ff, oz, oA int64
	var oB, oC, oD, oE, oF, oG, fg, fh, oH, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, oQ, oR, oS, aR, oT, oU, oV, oW, oX, oY, oZ, bQ, bR, o0, o1 int64
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, fi, pg int64
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int64
	var o, fj, px, py, pz, pA, pB, pC, bS, bT, pD, pE, pF, pG, pH, pI int64
	var pJ, pK, pL, pM, pN, pO, fk, fl, pP, pQ, pR, pS, pT, pU, pV, pW int64
	var fm, pX, pY, pZ, p0, p1, p2, p3, p4, p5, fn, fo, p6, p7, p8, p9 int64
	var qa, qb, fp, fq, qc, qd, fr, qe, qf, fs, ft, qg, qh, fu, qi, qj int64
	var fv, qk, ql, qm, qn, qo, qp, bU, bV, qq, qr, qs, qt, fw, qu, qv int64
	var qw, qx, qy, qz, qA, qB, fx, fy, qC, qD, fz, fA, qE, qF, qG, qH int64
	var qI, qJ, qK, qL, aS, qM, qN, qO, qP, qQ, qR, qS, bW, bX, qT, qU int64
	var qV, qW, qX, qY, fB, fC, bY, bZ, qZ, q0, q1, q2, q3, q4, q5, q6 int64
	var fD, q7, q8, q9, ra, rb, rc, rd, re, rf, fE, fF, rg, rh, ri, rj int64
	var rk, rl, rm, rn, ro, rp, rq, rr, b0, b1, fG, fH, rs, rt, fI, ru int64
	var rv, rw, rx, ry, rz, rA, rB, b2, b3, fJ, fK, rC, rD, fL, fM, rE int64
	var rF, rG, rH, rI, rJ, fN, fO, rK, rL, rM, rN, fP, fQ, fR, rO, rP int64
	var rQ, rR, rS, rT, fS, fT, fU, rU, rV, rW, p, rX, rY, rZ, r0, r1 int64
	var r2, fV, fW, r3, r4, r5, r6, r7, r8, fX, r9, sa, aT, fY, fZ, f0 int64
	var f1, f2, sb, b4, f3, f4, f5, f6, sc, b5, f7, f8, f9, ga, sd, b6 int64
	var gb, gc, gd, se, b7, ge, gf, gg, gh, sf, b8, gi, gj, gk, sg, b9 int64
	var sh, si, sj, sk, sl, sm, sn, so, sp, sq, gl, gm, sr, ss, st, su int64
	var gn, sv, gp, gq, ca, cb, sw, sx, sy, sz, sA, sB, gr, sC, sD, sE int64
	var sF, sG, sH, sI, sJ, sK, gs, gt, sL, sM, sN, sO, sP, sQ, sR, sS int64
	var sT, sU, gu, gv, sV, sW, gw, sX, sY, gx, gy, sZ, s0, gz, s1, s2 int64
	var gA, gB, s3, s4, gC, s5, s6, s7, s8, s9, ta, tb, tc, gD, gE, gF int64
	var gG, td, gH, gI, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp int64
	var cc, cd, tq, tr, ts, tt, gJ, tu, tv, tw, tx, ty, tz, tA, tB, tC int64
	var tD, tE, tF, ce, cf, gK, gL, tG, tH, tI, tJ, tK, tL, tM, tN, gM int64
	var tO, tP, tQ, tR, tS int64
	var tT, tU, tV, gN, tW, tX, tY, tZ, t0, gO, gP, gQ, gR, t1, t2, t3 float64
	var t4, gS, gT, e, gU, gV, t5, t6, gW, gX, t7, t8, gY, gZ, t9, ua float64
	var g0, g1, ub, uc, g2, ud, ue, g3, g4, uf, ug, g5, g6, j, h, uh float64
	var ui, uj, uk, g7, g8, ul, um, un, uo, up, g9, ha, hb, hc, uq, ur float64
	var us, ut, uu, uv, uw, ux, hd, he, hf, hg, uy, uz, uA, hh, hi, uB float64
	var uC, uD, uE, uF, uG, uH, hj, hk, uI, uJ, hl, hm, hn, uK, uL, ho float64
	var hp, uM, uN, uO, k, uP, uQ, hq, hr, l, q, r, s, t, uR, uS float64
	var uT, uU, uV, uW, hs, ht, hu, hv, hw, hx, uX, uY, uZ, u0, u1, hy float64
	var hz, u2, u3, u4, u5 float64
	hA = m.G0
	b = hA - 6880
	m.G0 = b
	if 33030144 <= uint32(b+4816) {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hB-(b+4816)) < 131073 {
		goto y
	}
	Fn8678(m, b+4816)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
y:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = d
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ex == d {
		goto z
	}
	if ex != 7 {
		goto aJ
	}
	tT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(tT) == 0 {
		goto z
	}
aJ:
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lk
	Fn10157(m, b+6864, b+3656, 277880, 3151032)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	tU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	lm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ln
	Fn10157(m, b+4784, b+3640, 277896, 3151104)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lr
	Fn10157(m, b+4752, b+3624, 277912, 3151176)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lv
	Fn10157(m, b+4720, b+3608, 277928, 3151248)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lz
	Fn10157(m, b+6864, b+3592, 277944, 3151320)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	cg = 0
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	tV = *(*float64)(unsafe.Add(a, uint32(l2)))
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lA == 7 {
		goto aK
	}
	u = cg
aL:
	if u == 0 {
		v = cg
		goto aM
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = hI
aM:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	gN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	if v == 0 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[282])))
	if int32(uint32(aU)>>16) != v {
		goto A
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ch = c + hJ
	ci = aU & 65535
	cj = ci << 3
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = lB
	tW = *(*float64)(unsafe.Add(a, uint32(ch+cj+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tW
aN:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ey
	Fn10157(m, b+4672, b+3560, 263400, 3151464)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = lF
	ck = 0
	tX = *(*float64)(unsafe.Add(a, uint32(l2)))
	lG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lG == 7 {
		goto aO
	}
	w = ck
aP:
	if w == 0 {
		x = ck
		goto aQ
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = hM
aQ:
	if x == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[283])))
	if int32(uint32(aV)>>16) != x {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	cl = c + hN
	cm = aV & 65535
	cn = cm << 3
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = lH
	tY = *(*float64)(unsafe.Add(a, uint32(cl+cn+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = tY
aR:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = eA
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = lK
	if base.I32_wrap_i64(eA) == 0 {
		goto aS
	}
	eB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = eB
	eC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = eC
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eC
	Fn9166(m, b+6864, b+3528, 263400, b+3512, 3151608, 1)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = lO
	co = 0
	tZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lP == 7 {
		goto aT
	}
	y = co
aU:
	if y == 0 {
		z = co
		goto aV
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = hQ
aV:
	if z == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[284])))
	if int32(uint32(aW)>>16) != z {
		goto C
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	cp = c + hR
	cq = aW & 65535
	cr = cq << 3
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = lQ
	t0 = *(*float64)(unsafe.Add(a, uint32(cp+cr+aW&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t0
aW:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eD
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = lU
	Fn9881(m, b+4656, b+3480, b+3464)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = lW
	aX = 0
	cs = Fn10106(m, aX, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cs))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(cs)
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	if hU == aX {
		goto aX
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = l4
	Fn9166(m, b+4640, b+3448, 159584, b+3432, 3151752, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = l6
	aY = 0
	ct = Fn10106(m, aY, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ct))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(ct)
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	if hW == aY {
		goto aY
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ma
	Fn9166(m, b+6864, b+3416, 130624, b+3400, 3151824, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = me
	aZ = 0
	cu = Fn10106(m, aZ, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cu))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(cu)
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	if hY == aZ {
		goto aZ
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mi
	Fn9166(m, b+6864, b+3384, 159568, b+3368, 3151896, 1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = mm
	a0 = 0
	cv = Fn10106(m, a0, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cv))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(cv)
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	if h0 == a0 {
		goto a0
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mq
	Fn9166(m, b+6864, b+3352, 159608, b+3336, 3151968, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = ms
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = n
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if 1 < uint64(eF+-1) {
		goto a1
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	gP = float64(0)
	if base.F64_gt(gO, gP)|base.F64_lt(gO, gP) == 1 {
		goto D
	}
f:
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = mI
	cA = 0
	t3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mJ == 7 {
		goto a2
	}
	C = cA
a3:
	if C == 0 {
		D = cA
		goto a4
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = ig
a4:
	if D == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[285])))
	if int32(uint32(a2)>>16) != D {
		goto E
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	cB = c + ih
	cC = a2 & 65535
	cD = cC << 3
	mK = int64(*(*uint8)(unsafe.Add(a, uint32(cB+cC+cD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = mK
	t4 = *(*float64)(unsafe.Add(a, uint32(cB+cD+a2&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t4
a5:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = by
	eL = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bz
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eL
	Fn9870(m, b+6864, b+3176, b+3160, b+3144)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gS = float64(0)
	gT = float64(8)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = gS
	ik = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	if ik == 0 {
		goto a7
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = mS
	Fn9166(m, b+4688, b+3128, 159704, b+3112, 3152184, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	f = ll
	e = tU
d:
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mW
	Fn9906(m, b+4144, b+3096, b+3080)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	if 1 < uint64(eN+-1) {
		goto a8
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	gV = float64(0)
	if base.F64_gt(gU, gV)|base.F64_lt(gU, gV) != 1 {
		goto h
	}
a9:
	tk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = tl
	el = 0
	u0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tm == 7 {
		goto ba
	}
	aK = el
bb:
	if aK == 0 {
		aL = el
		goto bc
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aK)+6)))
	aL = k2
bc:
	if aL == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+aL<<2&28)+uint32(_consts[286])))
	if int32(uint32(bs)>>16) != aL {
		goto F
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c+aK)+12))
	em = c + k3
	en = bs & 65535
	eo = en << 3
	tn = int64(*(*uint8)(unsafe.Add(a, uint32(em+en+eo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = tn
	u1 = *(*float64)(unsafe.Add(a, uint32(em+eo+bs&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = u1
bd:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cc
	tq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = tt
	Fn9870(m, b+6864, b+3032, b+3016, b+3000)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	if 1 < uint64(gJ+-1) {
		goto be
	}
	hy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	hz = float64(0)
	if base.F64_gt(hy, hz)|base.F64_lt(hy, hz) == 1 {
		goto G
	}
i:
	tA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = tB
	ep = 0
	u2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	tC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tC == 7 {
		goto bf
	}
	aM = ep
bg:
	if aM == 0 {
		aN = ep
		goto bh
	}
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aM)+6)))
	aN = k9
bh:
	if aN == 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+aN<<2&28)+uint32(_consts[287])))
	if int32(uint32(bt)>>16) != aN {
		goto H
	}
	la = *(*int32)(unsafe.Add(a, uint32(c+aM)+12))
	eq = c + la
	er = bt & 65535
	es = er << 3
	tD = int64(*(*uint8)(unsafe.Add(a, uint32(eq+er+es&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = tD
	u3 = *(*float64)(unsafe.Add(a, uint32(eq+es+bt&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = u3
bi:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = cf
	gK = 4681822765651591168
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = gK
	gL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ce
	tG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = tJ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gL
	Fn9876(m, l0, b+2920, b+2904, b+2888, b+2872)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	et = 0
	u4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	tK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if tK == 7 {
		goto bj
	}
	aO = et
bk:
	if aO == 0 {
		aP = et
		goto bl
	}
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(c+aO)+6)))
	aP = ld
bl:
	if aP == 0 {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+aP<<2&28)+uint32(_consts[288])))
	if int32(uint32(bu)>>16) != aP {
		goto I
	}
	le = *(*int32)(unsafe.Add(a, uint32(c+aO)+12))
	eu = c + le
	ev = bu & 65535
	ew = ev << 3
	tL = int64(*(*uint8)(unsafe.Add(a, uint32(eu+ev+ew&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = tL
	u5 = *(*float64)(unsafe.Add(a, uint32(eu+ew+bu&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = u5
J:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = gM
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = tO
	if base.I32_wrap_i64(gM) == 0 {
		goto bm
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = tS
	Fn9166(m, b+6864, b+2840, 263400, b+2824, 3155784, 1)
	a = m.M
	lg = m.ExcPending
	if lg == 0 {
		m.G0 = b + 6880
		return
	}
a:
	return
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96968)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	u = base.I32_trunc_sat_f64_u(tV)
	goto aL
A:
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lD
	Fn9162(m, b+6864, b+3576, 245536, 3151392)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto aN
aO:
	w = base.I32_trunc_sat_f64_u(tX)
	goto aP
B:
	lI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lJ
	Fn9162(m, b+6864, b+3544, 245536, 3151536)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto aR
aT:
	y = base.I32_trunc_sat_f64_u(tZ)
	goto aU
C:
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lS
	Fn9162(m, b+6864, b+3496, 244960, 3151680)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto aW
D:
	eG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = eG
	eH = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = eH
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eG
	Fn9906(m, b+4208, b+3304, b+3288)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	if 1 < uint64(eI+-1) {
		goto bn
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	gR = float64(0)
	if base.F64_gt(gQ, gR)|base.F64_lt(gQ, gR) != 1 {
		goto f
	}
bo:
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = mA
	cw = 0
	t1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mB == 7 {
		goto bp
	}
	A = cw
bq:
	if A == 0 {
		B = cw
		goto br
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = h5
br:
	if B == 0 {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[289])))
	if int32(uint32(a1)>>16) != B {
		goto K
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	cx = c + h6
	cy = a1 & 65535
	cz = cy << 3
	mC = int64(*(*uint8)(unsafe.Add(a, uint32(cx+cy+cz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = mC
	t2 = *(*float64)(unsafe.Add(a, uint32(cx+cz+a1&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t2
bs:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = bw
	eJ = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = eJ
	eK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bx
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eJ
	Fn9870(m, b+6864, b+3240, b+3224, b+3208)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	gS = float64(1)
	gT = float64(9)
	goto a6
a1:
	if eF == 0 {
		goto f
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mu
	h2 = Fn10003(m, b+3320)
	a = m.M
	if h2 == 0 {
		goto f
	}
	goto D
bn:
	if eI == 0 {
		goto f
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = my
	h4 = Fn10003(m, b+3272)
	a = m.M
	if h4 == 0 {
		goto f
	}
	goto bo
bp:
	A = base.I32_trunc_sat_f64_u(t1)
	goto bq
K:
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = mE
	Fn9162(m, b+6864, b+3256, 268080, 3152040)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto bs
a2:
	C = base.I32_trunc_sat_f64_u(t3)
	goto a3
E:
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = mM
	Fn9162(m, b+6864, b+3192, 268080, 3152112)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto a5
a7:
	Fn10017(m, 42, 96824)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = 2
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = bA
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = bA
	cE = 0
	t5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mZ == bB {
		goto bt
	}
	F = cE
bu:
	if F == 0 {
		G = cE
		goto bv
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = io
bv:
	if G == 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+3152256+G<<2&28)))
	if int32(uint32(a3)>>16) != G {
		goto L
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	cF = c + ip
	cG = a3 & 65535
	cH = cG << 3
	m0 = int64(*(*uint8)(unsafe.Add(a, uint32(cF+cG+cH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = m0
	t6 = *(*float64)(unsafe.Add(a, uint32(cF+cH+a3&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t6
bw:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eO
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = m4
	Fn9881(m, b+4528, b+2792, b+2776)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	if 1 < uint64(eQ+-1) {
		goto bx
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	gX = float64(0)
	if base.F64_gt(gW, gX)|base.F64_lt(gW, gX) == 1 {
		goto M
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = f
	if 1 < uint64(f+-1) {
		goto by
	}
	g2 = float64(0)
	if base.F64_gt(e, g2)|base.F64_lt(e, g2) != 1 {
		i = f
		j = e
		goto c
	}
bz:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = nC
	cU = 0
	ud = *(*float64)(unsafe.Add(a, uint32(l2)))
	nD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nD == 7 {
		goto bA
	}
	O = cU
bB:
	if O == 0 {
		P = cU
		goto bC
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = iK
bC:
	if P == 0 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+3152760+P<<2&28)))
	if int32(uint32(a7)>>16) != P {
		goto N
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	cV = c + iL
	cW = a7 & 65535
	cX = cW << 3
	nE = int64(*(*uint8)(unsafe.Add(a, uint32(cV+cW+cX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = nE
	ue = *(*float64)(unsafe.Add(a, uint32(cV+cX+a7&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ue
bD:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = bG
	e0 = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = e0
	e1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bG
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = nH
	Fn9870(m, b+4096, b+2504, b+2488, b+2472)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	if 1 < uint64(e2+-1) {
		goto bE
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	g4 = float64(0)
	if base.F64_gt(g3, g4)|base.F64_lt(g3, g4) != 1 {
		i = f
		j = e
		goto c
	}
bF:
	cY = 0
	uf = *(*float64)(unsafe.Add(a, uint32(l2)))
	nL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nL == 7 {
		goto bG
	}
	Q = cY
bH:
	if Q == 0 {
		R = cY
		goto bI
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = iP
bI:
	if R == 0 {
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+3152832+R<<2&28)))
	if int32(uint32(a8)>>16) != R {
		goto O
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cZ = c + iQ
	c0 = a8 & 65535
	c1 = c0 << 3
	nM = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+c0+c1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = nM
	ug = *(*float64)(unsafe.Add(a, uint32(cZ+c1+a8&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ug
bJ:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e4
	nP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = nQ
	Fn9881(m, b+4496, b+2424, b+2408)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nS
	Fn10157(m, b+6864, b+2392, 97528, 3152904)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = bI
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = nT
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if bI != 1 {
		goto bK
	}
	if base.F64_eq(g5, float64(14)) != 0 {
		i = f
		j = e
		goto c
	}
P:
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = nV
	Fn10157(m, b+6864, b+2376, 97528, 3152976)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bJ
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = nW
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	if bJ != 1 {
		goto bL
	}
	if base.F64_eq(g6, float64(17)) != 0 {
		i = f
		j = e
		goto c
	}
Q:
	nX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = nY
	Fn9907(m, b+6864, b+2360)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 4607182418800017408
	g = f
	h = e
	aQ = -2234207627640831
j:
	c2 = 0
	uh = *(*float64)(unsafe.Add(a, uint32(l2)))
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nZ == 7 {
		goto bM
	}
	S = c2
bN:
	if S == 0 {
		T = c2
		goto bO
	}
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = iW
bO:
	if T == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+3153048+T<<2&28)))
	if int32(uint32(a9)>>16) != T {
		goto R
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	c3 = c + iX
	c4 = a9 & 65535
	c5 = c4 << 3
	n0 = int64(*(*uint8)(unsafe.Add(a, uint32(c3+c4+c5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = n0
	ui = *(*float64)(unsafe.Add(a, uint32(c3+c5+a9&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ui
bP:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e6
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = n4
	Fn9881(m, b+4480, b+2328, b+2312)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = n6
	c6 = 0
	uj = *(*float64)(unsafe.Add(a, uint32(l2)))
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n7 == 7 {
		goto bQ
	}
	U = c6
bR:
	if U == 0 {
		V = c6
		goto bS
	}
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = i0
bS:
	if V == 0 {
		goto S
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+3153120+V<<2&28)))
	if int32(uint32(ba)>>16) != V {
		goto S
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	c7 = c + i1
	c8 = ba & 65535
	c9 = c8 << 3
	n8 = int64(*(*uint8)(unsafe.Add(a, uint32(c7+c8+c9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = n8
	uk = *(*float64)(unsafe.Add(a, uint32(c7+c9+ba&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uk
bT:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = bK
	e8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = e8
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bK
	ob = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ob
	Fn9870(m, b+4064, b+2280, b+2264, b+2248)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if 1 < uint64(fa+-1) {
		goto bU
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	g8 = float64(0)
	if base.F64_gt(g7, g8)|base.F64_lt(g7, g8) == 1 {
		goto T
	}
U:
	fp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = fp
	fq = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = fq
	qc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fp
	Fn9906(m, b+3968, b+1400, b+1384)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(fr+-1) {
		goto bV
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	he = float64(0)
	if base.F64_gt(hd, he)|base.F64_lt(hd, he) != 1 {
		goto k
	}
l:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if fv == 0 {
		goto V
	}
	if fv != 7 {
		goto bW
	}
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if base.I32_trunc_sat_f64_u(uy) == 0 {
		goto V
	}
bW:
	qk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = ql
	dy = 0
	uz = *(*float64)(unsafe.Add(a, uint32(l2)))
	qm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qm == 7 {
		goto bX
	}
	ak = dy
bY:
	if ak == 0 {
		al = dy
		goto bZ
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = jN
bZ:
	if al == 0 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+3153984+al<<2&28)))
	if int32(uint32(bg)>>16) != al {
		goto W
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	dz = c + jO
	dA = bg & 65535
	dB = dA << 3
	qn = int64(*(*uint8)(unsafe.Add(a, uint32(dz+dA+dB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = qn
	uA = *(*float64)(unsafe.Add(a, uint32(dz+dB+bg&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uA
b0:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bU
	qq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qt
	Fn9870(m, b+6864, b+1288, b+1272, b+1256)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
V:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	if 1 < uint64(fw+-1) {
		goto b1
	}
	hh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	hi = float64(0)
	if base.F64_gt(hh, hi)|base.F64_lt(hh, hi) == 1 {
		goto X
	}
m:
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qL
	Fn10157(m, b+4464, b+1128, 159584, 3154272)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = aS
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = qM
	if aS == 0 {
		goto Y
	}
	uD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	dG = base.I32_trunc_sat_f64_u(uD)
	if aS != 7 {
		goto b2
	}
	if dG == 0 {
		goto Y
	}
b2:
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = qO
	dH = 0
	uE = *(*float64)(unsafe.Add(a, uint32(l2)))
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qP == 7 {
		goto b3
	}
	ao = dH
b4:
	if ao == 0 {
		ap = dH
		goto b5
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = jZ
b5:
	if ap == 0 {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+3154344+ap<<2&28)))
	if int32(uint32(bi)>>16) != ap {
		goto Z
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	dI = c + j0
	dJ = bi & 65535
	dK = dJ << 3
	qQ = int64(*(*uint8)(unsafe.Add(a, uint32(dI+dJ+dK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = qQ
	uF = *(*float64)(unsafe.Add(a, uint32(dI+dK+bi&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uF
b6:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bW
	qT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qY
	Fn9876(m, b+4384, b+1096, b+1080, b+1064, b+1048)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if base.I32_wrap_i64(aS) != 72 {
		goto b7
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c+dG)+12))
	if j3 == 0 {
		goto b8
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fB
	Fn10157(m, b+6864, b+968, 111680, 3154416)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q2
	Fn9870(m, b+6864, b+952, b+936, b+920)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = q4
b9:
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = rd
e:
	eb = 0
	uV = *(*float64)(unsafe.Add(a, uint32(l2)))
	sR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sR == 7 {
		goto ca
	}
	aG = eb
cb:
	if aG == 0 {
		aH = eb
		goto cc
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(c+aG)+6)))
	aH = kN
cc:
	if aH == 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+3155280+aH<<2&28)))
	if int32(uint32(bq)>>16) != aH {
		goto aa
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c+aG)+12))
	ec = c + kO
	ed = bq & 65535
	ee = ed << 3
	sS = int64(*(*uint8)(unsafe.Add(a, uint32(ec+ed+ee&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = sS
	uW = *(*float64)(unsafe.Add(a, uint32(ec+ee+bq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uW
cd:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gu
	sV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sW
	Fn9881(m, b+6864, b+232, b+216)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	if 1 < uint64(gw+-1) {
		goto ce
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	ht = float64(0)
	if base.F64_gt(hs, ht)|base.F64_lt(hs, ht) != 1 {
		f = g
		e = h
		goto d
	}
cf:
	gx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = gx
	gy = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gy
	sZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gx
	Fn9906(m, b+3736, b+184, b+168)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	if 1 < uint64(gz+-1) {
		goto cg
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+3736))
	hv = float64(0)
	if base.F64_gt(hu, hv)|base.F64_lt(hu, hv) == 1 {
		f = g
		e = h
		goto d
	}
ab:
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gA
	gB = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = gB
	s3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gA
	Fn9906(m, b+3704, b+136, b+120)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	if 1 < uint64(gC+-1) {
		goto ch
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+3704))
	hx = float64(0)
	if base.F64_gt(hw, hx)|base.F64_lt(hw, hx) == 1 {
		f = g
		e = h
		goto d
	}
ac:
	s7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = s8
	ef = 0
	uX = *(*float64)(unsafe.Add(a, uint32(l2)))
	s9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s9 == 7 {
		goto ci
	}
	aI = ef
cj:
	if aI == 0 {
		aJ = ef
		goto ck
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(c+aI)+6)))
	aJ = kW
ck:
	if aJ == 0 {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+3155352+aJ<<2&28)))
	if int32(uint32(br)>>16) != aJ {
		goto ad
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c+aI)+12))
	eg = c + kX
	eh = br & 65535
	ei = eh << 3
	ta = int64(*(*uint8)(unsafe.Add(a, uint32(eg+eh+ei&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = ta
	uY = *(*float64)(unsafe.Add(a, uint32(eg+ei+br&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uY
cl:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = gE
	gF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = gF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = gF
	ej = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_convert_i32_u(ej)
	ek = c + ej
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(ek)+944)))
	uZ = *(*float64)(unsafe.Add(a, uint32(ek)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gG
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = td
	Fn10157(m, b+6864, b+72, 275976, 3155424)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = gI
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	th = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = th
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tg
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tj
	Fn9876(m, b+6864, b+56, b+40, b+24, b+8)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	f = g
	e = h
	goto d
a8:
	if eN == 0 {
		goto h
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mY
	in = Fn10003(m, b+3064)
	a = m.M
	if in != 0 {
		goto a9
	}
	goto h
bt:
	F = base.I32_trunc_sat_f64_u(t5)
	goto bu
L:
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = m2
	Fn9162(m, b+6864, b+2808, 244960, 3152256)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto bw
c:
	g = i
	h = j
	aQ = -2234207627640832
	goto j
M:
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = m8
	cI = 0
	t7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m9 == 7 {
		goto cm
	}
	H = cI
cn:
	if H == 0 {
		I = cI
		goto co
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = it
co:
	if I == 0 {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+3152328+I<<2&28)))
	if int32(uint32(a4)>>16) != I {
		goto ae
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	cJ = c + iu
	cK = a4 & 65535
	cL = cK << 3
	na = int64(*(*uint8)(unsafe.Add(a, uint32(cJ+cK+cL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = na
	t8 = *(*float64)(unsafe.Add(a, uint32(cJ+cL+a4&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = t8
cp:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = bC
	eR = 4638074297494011904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = eR
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bC
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = nd
	Fn9870(m, b+4128, b+2728, b+2712, b+2696)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	if 1 < uint64(eT+-1) {
		goto cq
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	gZ = float64(0)
	if base.F64_gt(gY, gZ)|base.F64_lt(gY, gZ) != 1 {
		goto b
	}
cr:
	cM = 0
	t9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nh == 7 {
		goto cs
	}
	J = cM
ct:
	if J == 0 {
		K = cM
		goto cu
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = iy
cu:
	if K == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+3152400+K<<2&28)))
	if int32(uint32(a5)>>16) != K {
		goto af
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cN = c + iz
	cO = a5 & 65535
	cP = cO << 3
	ni = int64(*(*uint8)(unsafe.Add(a, uint32(cN+cO+cP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = ni
	ua = *(*float64)(unsafe.Add(a, uint32(cN+cP+a5&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ua
cv:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eU
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = nm
	Fn9881(m, b+4512, b+2648, b+2632)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = no
	Fn10157(m, b+6864, b+2616, 97528, 3152472)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = bE
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = np
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if bE != 1 {
		goto cw
	}
	if base.F64_eq(g0, float64(14)) != 0 {
		goto b
	}
ag:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = nr
	Fn10157(m, b+6864, b+2600, 97528, 3152544)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bF
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = ns
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	if bF != 1 {
		goto cx
	}
	if base.F64_eq(g1, float64(17)) != 0 {
		goto b
	}
ah:
	nt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = nu
	Fn9907(m, b+6864, b+2584)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	cQ = 0
	ub = *(*float64)(unsafe.Add(a, uint32(l2)))
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nv == 7 {
		goto cy
	}
	L = cQ
cz:
	if L == 0 {
		N = cQ
		goto cA
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = iF
cA:
	if N == 0 {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+3152616+N<<2&28)))
	if int32(uint32(a6)>>16) != N {
		goto ai
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cR = c + iG
	cS = a6 & 65535
	cT = cS << 3
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(cR+cS+cT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = nw
	uc = *(*float64)(unsafe.Add(a, uint32(cR+cT+a6&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uc
cB:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eW
	Fn10157(m, b+6864, b+2552, 262944, 3152688)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = eY
	i = 2
	j = float64(0)
	goto c
bx:
	if eQ == 0 {
		goto b
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = m6
	is = Fn10003(m, b+2760)
	a = m.M
	if is == 0 {
		goto b
	}
	goto M
cm:
	H = base.I32_trunc_sat_f64_u(t7)
	goto cn
ae:
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = nc
	Fn9162(m, b+6864, b+2744, 267832, 3152328)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto cp
cq:
	if eT == 0 {
		goto b
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ng
	ix = Fn10003(m, b+2680)
	a = m.M
	if ix == 0 {
		goto b
	}
	goto cr
cs:
	J = base.I32_trunc_sat_f64_u(t9)
	goto ct
af:
	nj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nk
	Fn9162(m, b+6864, b+2664, 264728, 3152400)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto cv
cw:
	if base.I32_wrap_i64(bE) != 1 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(g0) == 14 {
		goto b
	}
	goto ag
cx:
	if base.I32_wrap_i64(bF) != 1 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(g1) == 17 {
		goto b
	}
	goto ah
cy:
	L = base.I32_trunc_sat_f64_u(ub)
	goto cz
ai:
	nx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ny
	Fn9162(m, b+6864, b+2568, 245536, 3152616)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto cB
by:
	if f == 0 {
		i = 0
		j = e
		goto c
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = nA
	iJ = Fn10003(m, b+2536)
	a = m.M
	if iJ == 0 {
		i = f
		j = e
		goto c
	}
	goto bz
bA:
	O = base.I32_trunc_sat_f64_u(ud)
	goto bB
N:
	nF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = nG
	Fn9162(m, b+6864, b+2520, 267832, 3152760)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto bD
bE:
	e3 = -2234207627640832
	if e2 == 0 {
		g = f
		h = e
		aQ = e3
		goto j
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = nK
	iO = Fn10003(m, b+2456)
	a = m.M
	if iO == 0 {
		g = f
		h = e
		aQ = e3
		goto j
	}
	goto bF
bG:
	Q = base.I32_trunc_sat_f64_u(uf)
	goto bH
O:
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = nO
	Fn9162(m, b+6864, b+2440, 264728, 3152832)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto bJ
bK:
	if base.I32_wrap_i64(bI) != 1 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(g5) == 14 {
		i = f
		j = e
		goto c
	}
	goto P
bL:
	if base.I32_wrap_i64(bJ) != 1 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(g6) == 17 {
		i = f
		j = e
		goto c
	}
	goto Q
bM:
	S = base.I32_trunc_sat_f64_u(uh)
	goto bN
R:
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n2
	Fn9162(m, b+6864, b+2344, 278344, 3153048)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto bP
bQ:
	U = base.I32_trunc_sat_f64_u(uj)
	goto bR
S:
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = oa
	Fn9162(m, b+6864, b+2296, 264544, 3153120)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto bT
T:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if fb == 0 {
		goto aj
	}
	if fb != 7 {
		goto cC
	}
	ul = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	if base.I32_trunc_sat_f64_u(ul) == 0 {
		goto aj
	}
cC:
	of = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = og
	da = 0
	um = *(*float64)(unsafe.Add(a, uint32(l2)))
	oh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oh == 7 {
		goto cD
	}
	W = da
cE:
	if W == 0 {
		X = da
		goto cF
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = i5
cF:
	if X == 0 {
		goto ak
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+3153192+X<<2&28)))
	if int32(uint32(bb)>>16) != X {
		goto ak
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	db = c + i6
	dc = bb & 65535
	dd = dc << 3
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(db+dc+dd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = oi
	un = *(*float64)(unsafe.Add(a, uint32(db+dd+bb&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = un
cG:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bM
	ol = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = oo
	Fn9870(m, b+6864, b+2200, b+2184, b+2168)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
aj:
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = oq
	de = 0
	uo = *(*float64)(unsafe.Add(a, uint32(l2)))
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if or == 7 {
		goto cH
	}
	Y = de
cI:
	if Y == 0 {
		Z = de
		goto cJ
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = i9
cJ:
	if Z == 0 {
		goto al
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+3153264+Z<<2&28)))
	if int32(uint32(bc)>>16) != Z {
		goto al
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	df = c + ja
	dg = bc & 65535
	dh = dg << 3
	os = int64(*(*uint8)(unsafe.Add(a, uint32(df+dg+dh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = os
	up = *(*float64)(unsafe.Add(a, uint32(df+dh+bc&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = up
cK:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = bO
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fc
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bO
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ov
	Fn9870(m, b+4032, b+2136, b+2120, b+2104)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(fe+-1) {
		goto cL
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ha = float64(0)
	if base.F64_gt(g9, ha)|base.F64_lt(g9, ha) == 1 {
		goto am
	}
an:
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pw
	Fn10157(m, b+6864, b+1688, 159568, 3153768)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = o
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fj
	if o == 0 {
		goto cM
	}
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	ds = base.I32_trunc_sat_f64_u(uv)
	if o != 7 {
		goto ao
	}
	if ds != 0 {
		goto ao
	}
cM:
	Fn10017(m, 42, 97192)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if fa == 0 {
		goto U
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = oe
	i4 = Fn10003(m, b+2232)
	a = m.M
	if i4 == 0 {
		goto U
	}
	goto T
cD:
	W = base.I32_trunc_sat_f64_u(um)
	goto cE
ak:
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ok
	Fn9162(m, b+6864, b+2216, 227976, 3153192)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto cG
cH:
	Y = base.I32_trunc_sat_f64_u(uo)
	goto cI
al:
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ou
	Fn9162(m, b+6864, b+2152, 264544, 3153264)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto cK
am:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	if 1 < uint64(ff+-1) {
		goto cN
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	hc = float64(0)
	if base.F64_gt(hb, hc)|base.F64_lt(hb, hc) == 1 {
		goto ap
	}
n:
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oS
	Fn10157(m, b+4416, b+1960, 159608, 3153552)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = aR
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = oT
	if aR == 0 {
		goto aq
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	dm = base.I32_trunc_sat_f64_u(us)
	if aR != 7 {
		goto cO
	}
	if dm == 0 {
		goto aq
	}
cO:
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = oV
	dn = 0
	ut = *(*float64)(unsafe.Add(a, uint32(l2)))
	oW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oW == 7 {
		goto cP
	}
	ac = dn
cQ:
	if ac == 0 {
		ad = dn
		goto cR
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = jm
cR:
	if ad == 0 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+3153624+ad<<2&28)))
	if int32(uint32(be)>>16) != ad {
		goto ar
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	do = c + jn
	dp = be & 65535
	dq = dp << 3
	oX = int64(*(*uint8)(unsafe.Add(a, uint32(do+dp+dq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = oX
	uu = *(*float64)(unsafe.Add(a, uint32(do+dq+be&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uu
cS:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bQ
	o0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = o5
	Fn9876(m, b+4336, b+1928, b+1912, b+1896, b+1880)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if base.I32_wrap_i64(aR) != 72 {
		goto cT
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c+dm)+12))
	if jq == 0 {
		goto cU
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o7
	Fn10157(m, b+4288, b+1800, 111680, 3153696)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pd
	Fn9870(m, b+4304, b+1784, b+1768, b+1752)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
cV:
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = pm
	goto e
cL:
	if fe == 0 {
		goto an
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = oy
	jd = Fn10003(m, b+2088)
	a = m.M
	if jd == 0 {
		goto an
	}
	goto am
ap:
	oB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = oC
	di = 0
	uq = *(*float64)(unsafe.Add(a, uint32(l2)))
	oD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oD == 7 {
		goto cW
	}
	aa = di
cX:
	if aa == 0 {
		ab = di
		goto cY
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = jf
cY:
	if ab == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+3153336+ab<<2&28)))
	if int32(uint32(bd)>>16) != ab {
		goto as
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	dj = c + jg
	dk = bd & 65535
	dl = dk << 3
	oE = int64(*(*uint8)(unsafe.Add(a, uint32(dj+dk+dl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = oE
	ur = *(*float64)(unsafe.Add(a, uint32(dj+dl+bd&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ur
cZ:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fg
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = oI
	Fn10157(m, b+4368, b+2040, 128032, 3153408)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oK
	Fn10157(m, b+4352, b+2024, 128016, 3153480)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oO = *(*int64)(unsafe.Add(a, uint32(l2)))
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = oN
	Fn9870(m, b+6864, b+2008, b+1992, b+1976)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto n
cN:
	if ff == 0 {
		goto n
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = oA
	je = Fn10003(m, b+2072)
	a = m.M
	if je == 0 {
		goto n
	}
	goto ap
cW:
	aa = base.I32_trunc_sat_f64_u(uq)
	goto cX
as:
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = oG
	Fn9162(m, b+6864, b+2056, 227976, 3153336)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto cZ
aq:
	Fn10017(m, 42, 97192)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	ac = base.I32_trunc_sat_f64_u(ut)
	goto cQ
ar:
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = oZ
	Fn9162(m, b+6864, b+1944, 278728, 3153624)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto cS
cT:
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = po
	Fn10157(m, b+4240, b+1864, 111680, 6201384)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = pu
	Fn9870(m, b+4320, b+1848, b+1832, b+1816)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto e
cU:
	ae = Fn10049(m, E, 72)
	a = m.M
	af = c + ae
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae + 16
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = dr
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = pf
	Fn10109(m, ae, dr, b+1736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(ae)
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fi
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pi
	Fn9301(m, b+6864, b+1720, b+1704)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = pk
	goto cV
ao:
	px = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = py
	dt = 0
	uw = *(*float64)(unsafe.Add(a, uint32(l2)))
	pz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pz == 7 {
		goto c0
	}
	ag = dt
c1:
	if ag == 0 {
		ah = dt
		goto c2
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = jz
c2:
	if ah == 0 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+3153840+ah<<2&28)))
	if int32(uint32(bf)>>16) != ah {
		goto at
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	du = c + jA
	dv = bf & 65535
	dw = dv << 3
	pA = int64(*(*uint8)(unsafe.Add(a, uint32(du+dv+dw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = pA
	ux = *(*float64)(unsafe.Add(a, uint32(du+dw+bf&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = ux
c3:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bS
	pD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = pK
	Fn9933(m, b+6864, b+1656, b+1640, b+1624, b+1608, b+1592)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = pM
	if base.I32_wrap_i64(o) != 72 {
		goto c4
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c+ds)+12))
	if jD == 0 {
		goto c5
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pO
	Fn10157(m, b+6864, b+1512, 111680, 3153912)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fk
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pS
	Fn9870(m, b+6864, b+1496, b+1480, b+1464)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = pU
c6:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = p3
	goto e
c0:
	ag = base.I32_trunc_sat_f64_u(uw)
	goto c1
at:
	pB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pC
	Fn9162(m, b+6864, b+1672, 278696, 3153840)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto c3
c4:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = p5
	Fn10157(m, b+6864, b+1576, 111680, 6201456)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fn
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = p9
	Fn9870(m, b+6864, b+1560, b+1544, b+1528)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = qb
	goto e
c5:
	ai = Fn10049(m, E, 72)
	a = m.M
	aj = c + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai + 16
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pW
	Fn10109(m, ai, dx, b+1448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(ai)
	fm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fm
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pZ
	Fn9301(m, b+6864, b+1432, b+1416)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = p1
	goto c6
o:
	rm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = rn
	dM = 0
	uG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ro = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ro == 7 {
		goto c7
	}
	as = dM
c8:
	if as == 0 {
		at = dM
		goto c9
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(c+as)+6)))
	at = ka
c9:
	if at == 0 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+3154488+at<<2&28)))
	if int32(uint32(bj)>>16) != at {
		goto au
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c+as)+12))
	dN = c + kb
	dO = bj & 65535
	dP = dO << 3
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(dN+dO+dP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = rp
	uH = *(*float64)(unsafe.Add(a, uint32(dN+dP+bj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uH
da:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = b0
	fG = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = fG
	fH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	rs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = rt
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rs
	Fn9870(m, b+3888, b+840, b+824, b+808)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if 1 < uint64(fI+-1) {
		goto db
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	hk = float64(0)
	if base.F64_gt(hj, hk)|base.F64_lt(hj, hk) != 1 {
		goto p
	}
q:
	dU = 0
	uK = *(*float64)(unsafe.Add(a, uint32(l2)))
	rG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rG == 7 {
		goto dc
	}
	aw = dU
dd:
	if aw == 0 {
		ax = dU
		goto de
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(c+aw)+6)))
	ax = kk
de:
	if ax == 0 {
		goto av
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+3154632+ax<<2&28)))
	if int32(uint32(bl)>>16) != ax {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c+aw)+12))
	dV = c + kl
	dW = bl & 65535
	dX = dW << 3
	rH = int64(*(*uint8)(unsafe.Add(a, uint32(dV+dW+dX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = rH
	uL = *(*float64)(unsafe.Add(a, uint32(dV+dX+bl&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uL
df:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fN
	rK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rL
	Fn9881(m, b+4272, b+680, b+664)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rN
	Fn10157(m, b+6864, b+648, 97528, 3154704)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fP
	Fn5023(m, b+6864, b+632)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	if 1 < uint64(fR+-1) {
		goto dg
	}
	ho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	hp = float64(0)
	if base.F64_gt(ho, hp)|base.F64_lt(ho, hp) != 1 {
		goto g
	}
dh:
	dY = 0
	uM = *(*float64)(unsafe.Add(a, uint32(l2)))
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rQ == 7 {
		goto di
	}
	ay = dY
dj:
	if ay == 0 {
		az = dY
		goto dk
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay)+6)))
	az = kr
dk:
	if az == 0 {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+3154776+az<<2&28)))
	if int32(uint32(bm)>>16) != az {
		goto aw
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c+ay)+12))
	dZ = c + ks
	d0 = bm & 65535
	d1 = d0 << 3
	rR = int64(*(*uint8)(unsafe.Add(a, uint32(dZ+d0+d1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = rR
	uN = *(*float64)(unsafe.Add(a, uint32(dZ+d1+bm&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uN
dl:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fS
	Fn10157(m, b+6864, b+584, 3152, 3154848)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fU
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = rU
	uO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	rV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rW
	Fn9907(m, b+6864, b+568)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	p = fU
	k = uO
r:
	rX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = rY
	d2 = 0
	uP = *(*float64)(unsafe.Add(a, uint32(l2)))
	rZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rZ == 7 {
		goto dm
	}
	aA = d2
dn:
	if aA == 0 {
		aB = d2
		goto do
	}
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(c+aA)+6)))
	aB = kw
do:
	if aB == 0 {
		goto ax
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+3154920+aB<<2&28)))
	if int32(uint32(bn)>>16) != aB {
		goto ax
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c+aA)+12))
	d3 = c + kx
	d4 = bn & 65535
	d5 = d4 << 3
	r0 = int64(*(*uint8)(unsafe.Add(a, uint32(d3+d4+d5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = r0
	uQ = *(*float64)(unsafe.Add(a, uint32(d3+d5+bn&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uQ
dp:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fV
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = r8
	if base.B2i32(bv == 0)|base.B2i32(bv == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gN) == 0) == 0 {
		aT = bv
		l = gN
		goto dq
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	if 1 < uint64(fX+-1) {
		goto dr
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	hr = float64(0)
	bo = base.F64_gt(hq, hr) | base.F64_lt(hq, hr) ^ 1
ay:
	aT = 2
	l = base.F64_convert_i32_u(bo)
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = l
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fY
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	f0 = fZ + -1
	if 3 < uint64(f0) {
		goto s
	}
	switch base.I32_wrap_i64(f0) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto ds
	}
	f1 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(f1) {
		goto dt
	}
	f2 = f1
du:
	b4 = f2
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b4
	r = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	f4 = f3 + -1
	if 3 < uint64(f4) {
		goto t
	}
	switch base.I32_wrap_i64(f4) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto dv
	}
	f5 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(f5) {
		goto dw
	}
	f6 = f5
dx:
	b5 = f6
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b5
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	f8 = f7 + -1
	if 3 < uint64(f8) {
		goto u
	}
	switch base.I32_wrap_i64(f8) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto dy
	}
	f9 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f9) {
		goto dz
	}
	ga = f9
dA:
	b6 = ga
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = b6
	gb = p + -1
	if 3 < uint64(gb) {
		goto v
	}
	switch base.I32_wrap_i64(gb) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto dB
	}
	gc = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(gc) {
		goto dC
	}
	gd = gc
dD:
	b7 = gd
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = b7
	t = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	gf = ge + -1
	if 3 < uint64(gf) {
		goto w
	}
	switch base.I32_wrap_i64(gf) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto dE
	}
	gg = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gg) {
		goto dF
	}
	gh = gg
dG:
	b8 = gh
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b8
	gi = aT + -1
	if 3 < uint64(gi) {
		goto x
	}
	switch base.I32_wrap_i64(gi) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto dH
	}
	gj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(gj) {
		goto dI
	}
	gk = gj
dJ:
	b9 = gk
aE:
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sh
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b9
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	sk = *(*int64)(unsafe.Add(a, uint32(l2)))
	sl = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sj
	Fn9895(m, b+4256, b+520, b+504, b+488, 7, b+3768)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if kB != 7 {
		goto aF
	}
	uR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if base.I32_trunc_sat_f64_u(uR) != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 4607182418800017408
	d6 = 0
	uS = *(*float64)(unsafe.Add(a, uint32(l2)))
	sn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if sn == 7 {
		goto dK
	}
	aC = d6
dL:
	if aC == 0 {
		aD = d6
		goto dM
	}
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC)+6)))
	aD = kC
dM:
	if aD == 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+3154992+aD<<2&28)))
	if int32(uint32(bp)>>16) != aD {
		goto aG
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c+aC)+12))
	d7 = c + kD
	d8 = bp & 65535
	d9 = d8 << 3
	so = int64(*(*uint8)(unsafe.Add(a, uint32(d7+d8+d9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = so
	uT = *(*float64)(unsafe.Add(a, uint32(d7+d9+bp&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uT
dN:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gl
	Fn10157(m, b+4448, b+264, 245552, 3155064)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = ss
	goto e
k:
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fs
	ft = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ft
	qg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fs
	Fn9906(m, b+3936, b+1352, b+1336)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(fu+-1) {
		goto dO
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	hg = float64(0)
	if base.F64_gt(hf, hg)|base.F64_lt(hf, hg) == 1 {
		goto l
	}
	goto o
bV:
	if fr == 0 {
		goto k
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qf
	jK = Fn10003(m, b+1368)
	a = m.M
	if jK != 0 {
		goto l
	}
	goto k
dO:
	if fu == 0 {
		goto o
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qj
	jM = Fn10003(m, b+1320)
	a = m.M
	if jM == 0 {
		goto o
	}
	goto l
bX:
	ak = base.I32_trunc_sat_f64_u(uz)
	goto bY
W:
	qo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qp
	Fn9162(m, b+6864, b+1304, 227976, 3153984)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto b0
X:
	qw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = qx
	dC = 0
	uB = *(*float64)(unsafe.Add(a, uint32(l2)))
	qy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qy == 7 {
		goto dP
	}
	am = dC
dQ:
	if am == 0 {
		an = dC
		goto dR
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = jS
dR:
	if an == 0 {
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+3154056+an<<2&28)))
	if int32(uint32(bh)>>16) != an {
		goto aH
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	dD = c + jT
	dE = bh & 65535
	dF = dE << 3
	qz = int64(*(*uint8)(unsafe.Add(a, uint32(dD+dE+dF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = qz
	uC = *(*float64)(unsafe.Add(a, uint32(dD+dF+bh&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uC
dS:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fx
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qD
	Fn10157(m, b+6864, b+1208, 128032, 3154128)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fz
	Fn10157(m, b+4400, b+1192, 128016, 3154200)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l2)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qJ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qG
	Fn9870(m, b+6864, b+1176, b+1160, b+1144)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto m
b1:
	if fw == 0 {
		goto m
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qv
	jR = Fn10003(m, b+1240)
	a = m.M
	if jR == 0 {
		goto m
	}
	goto X
dP:
	am = base.I32_trunc_sat_f64_u(uB)
	goto dQ
aH:
	qA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qB
	Fn9162(m, b+6864, b+1224, 227976, 3154056)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto dS
Y:
	Fn10017(m, 42, 97192)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	ao = base.I32_trunc_sat_f64_u(uE)
	goto b4
Z:
	qR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qS
	Fn9162(m, b+6864, b+1112, 278832, 3154344)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto b6
b7:
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = rf
	Fn10157(m, b+6864, b+1032, 111680, 6201528)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fE
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = rj
	Fn9870(m, b+6864, b+1016, b+1000, b+984)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = rl
	goto e
b8:
	aq = Fn10049(m, E, 72)
	a = m.M
	ar = c + aq
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq + 16
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q6
	Fn10109(m, aq, dL, b+904)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aq)
	fD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fD
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q9
	Fn9301(m, b+6864, b+888, b+872)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = rb
	goto b9
c7:
	as = base.I32_trunc_sat_f64_u(uG)
	goto c8
au:
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rr
	Fn9162(m, b+6864, b+856, 267832, 3154488)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto da
g:
	p = 195
	k = float64(127168)
	goto r
p:
	rw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = rx
	dQ = 0
	uI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ry = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ry == 7 {
		goto dT
	}
	au = dQ
dU:
	if au == 0 {
		av = dQ
		goto dV
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(c+au)+6)))
	av = kf
dV:
	if av == 0 {
		goto aI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+3154560+av<<2&28)))
	if int32(uint32(bk)>>16) != av {
		goto aI
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c+au)+12))
	dR = c + kg
	dS = bk & 65535
	dT = dS << 3
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(dR+dS+dT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = rz
	uJ = *(*float64)(unsafe.Add(a, uint32(dR+dT+bk&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = uJ
dW:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = b2
	fJ = 4637089135075524608
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fJ
	fK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	rC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rC
	Fn9870(m, b+3856, b+760, b+744, b+728)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if 1 < uint64(fL+-1) {
		goto dX
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	hm = float64(0)
	if base.F64_gt(hl, hm)|base.F64_lt(hl, hm) == 1 {
		goto q
	}
	goto g
db:
	if fI == 0 {
		goto p
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rv
	ke = Fn10003(m, b+792)
	a = m.M
	if ke != 0 {
		goto q
	}
	goto p
dT:
	au = base.I32_trunc_sat_f64_u(uI)
	goto dU
aI:
	rA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = rB
	Fn9162(m, b+6864, b+776, 267832, 3154560)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto dW
dX:
	hn = float64(127168)
	fM = 195
	if fL == 0 {
		p = fM
		k = hn
		goto r
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rF
	kj = Fn10003(m, b+712)
	a = m.M
	if kj == 0 {
		p = fM
		k = hn
		goto r
	}
	goto q
dc:
	aw = base.I32_trunc_sat_f64_u(uK)
	goto dd
av:
	rI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rJ
	Fn9162(m, b+6864, b+696, 264728, 3154632)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto df
dg:
	if fR == 0 {
		goto g
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rP
	kq = Fn10003(m, b+616)
	a = m.M
	if kq == 0 {
		goto g
	}
	goto dh
di:
	ay = base.I32_trunc_sat_f64_u(uM)
	goto dj
aw:
	rS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rT
	Fn9162(m, b+6864, b+600, 245536, 3154776)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto dl
dm:
	aA = base.I32_trunc_sat_f64_u(uP)
	goto dn
ax:
	r1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r2
	Fn9162(m, b+6864, b+552, 278872, 3154920)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto dp
dr:
	if base.B2i32(fX == 0) != 0 {
		bo = 1
		goto ay
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sa
	kz = Fn10003(m, b+536)
	a = m.M
	bo = base.B2i32(kz == 0)
	goto ay
s:
	b4 = fZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto az
ds:
	if base.F64_ge(q, float64(0)) == 0 {
		goto dY
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto s
	}
dY:
	sb = Fn9997(m, q)
	a = m.M
	b4 = sb
	goto az
dt:
	f2 = 9221120237041090560
	goto du
t:
	b5 = f3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto aA
dv:
	if base.F64_ge(r, float64(0)) == 0 {
		goto dZ
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto t
	}
dZ:
	sc = Fn9997(m, r)
	a = m.M
	b5 = sc
	goto aA
dw:
	f6 = 9221120237041090560
	goto dx
u:
	b6 = f7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto aB
dy:
	if base.F64_ge(s, float64(0)) == 0 {
		goto d0
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto u
	}
d0:
	sd = Fn9997(m, s)
	a = m.M
	b6 = sd
	goto aB
dz:
	ga = 9221120237041090560
	goto dA
v:
	b7 = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto aC
dB:
	if base.F64_ge(k, float64(0)) == 0 {
		goto d1
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto v
	}
d1:
	se = Fn9997(m, k)
	a = m.M
	b7 = se
	goto aC
dC:
	gd = 9221120237041090560
	goto dD
w:
	b8 = ge<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aD
dE:
	if base.F64_ge(t, float64(0)) == 0 {
		goto d2
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto w
	}
d2:
	sf = Fn9997(m, t)
	a = m.M
	b8 = sf
	goto aD
dF:
	gh = 9221120237041090560
	goto dG
x:
	b9 = aT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto aE
dH:
	if base.F64_ge(l, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto x
	}
d3:
	sg = Fn9997(m, l)
	a = m.M
	b9 = sg
	goto aE
dI:
	gk = 9221120237041090560
	goto dJ
aF:
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = su
	Fn10157(m, b+6864, b+472, 130624, 3155136)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = gn
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = sv
	if base.I32_wrap_i64(gn) != 72 {
		goto d4
	}
	uU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	kH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(uU))+12))
	if kH == 0 {
		goto d5
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gp
	Fn10157(m, b+6864, b+392, 111680, 3155208)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sz
	Fn9870(m, b+4432, b+376, b+360, b+344)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
d6:
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = sI
	goto e
dK:
	aC = base.I32_trunc_sat_f64_u(uS)
	goto dL
aG:
	sp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sq
	Fn9162(m, b+6864, b+280, 245536, 3154992)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto dN
d4:
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sK
	Fn10157(m, b+6864, b+456, 111680, 6201600)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gs
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sO
	Fn9870(m, b+6864, b+440, b+424, b+408)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = sQ
	goto e
d5:
	aE = Fn10049(m, E, 72)
	a = m.M
	aF = c + aE
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE + 16
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sB
	Fn10109(m, aE, ea, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3752)) = base.F64_convert_i32_u(aE)
	gr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gr
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sE
	Fn9301(m, b+6864, b+312, b+296)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = sG
	goto d6
ca:
	aG = base.I32_trunc_sat_f64_u(uV)
	goto cb
aa:
	sT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sU
	Fn9162(m, b+6864, b+248, 278904, 3155280)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto cd
ce:
	if gw == 0 {
		f = g
		e = h
		goto d
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sY
	kR = Fn10003(m, b+200)
	a = m.M
	if kR == 0 {
		f = g
		e = h
		goto d
	}
	goto cf
cg:
	if gz == 0 {
		goto ab
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s2
	kT = Fn10003(m, b+152)
	a = m.M
	if kT != 0 {
		f = g
		e = h
		goto d
	}
	goto ab
ch:
	if gC == 0 {
		goto ac
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s6
	kV = Fn10003(m, b+104)
	a = m.M
	if kV != 0 {
		f = g
		e = h
		goto d
	}
	goto ac
ci:
	aI = base.I32_trunc_sat_f64_u(uX)
	goto cj
ad:
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = tc
	Fn9162(m, b+6864, b+88, 245448, 3155352)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto cl
ba:
	aK = base.I32_trunc_sat_f64_u(u0)
	goto bb
F:
	to = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = tp
	Fn9162(m, b+6864, b+3048, 268080, 3155496)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto bd
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	Fn10017(m, 42, 96824)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	if k7 == 0 {
		goto d7
	}
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = tz
	Fn9166(m, b+6864, b+2968, 159928, b+2952, 3155568, 1)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto i
be:
	if gJ == 0 {
		goto i
	}
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = tv
	k6 = Fn10003(m, b+2984)
	a = m.M
	if k6 == 0 {
		goto i
	}
	goto G
bf:
	aM = base.I32_trunc_sat_f64_u(u2)
	goto bg
H:
	tE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = tF
	Fn9162(m, b+6864, b+2936, 245008, 3155640)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto bi
bj:
	aO = base.I32_trunc_sat_f64_u(u4)
	goto bk
I:
	tM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = tN
	Fn9162(m, b+6864, b+2856, 245536, 3155712)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn9244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, l, n, f, J, K, L, o, p, q, j, r, N, O int32
	var c, s, t, g, P, Q, R, u, v, w, k, x, y, z, A int32
	var S, B, C, T, D, E, F, U, V, d, G, W, X, e float64
	var h, Y, Z, i, aa, ab int64
	_, _ = H, N
	H = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	S = *(*float64)(unsafe.Add(a, _consts[290]))
	n = l1
e:
	B = float64(0)
	f = l + base.I32_trunc_sat_f64_u(S) + n*24
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch J + -4 {
	case 0:
		goto f
	default:
		e = B
	case 2, 5:
		goto g
	case 4:
		goto h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 64
	return
c:
	e = float64(1)
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		n = A
		goto e
	}
	e = B
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == -1 {
		goto c
	}
	j = q
i:
	r = b + 48
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	T = *(*float64)(unsafe.Add(a, _consts[290]))
	t = j
j:
	D = float64(0)
	g = s + base.I32_trunc_sat_f64_u(T) + t*24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch P + -4 {
	case 0:
		goto k
	default:
		d = D
	case 2, 5:
		goto l
	case 4:
		goto m
	}
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(r))) = d
	m.G0 = c + 64
	G = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(W, G) != 0 {
		e = G
		goto a
	}
	X = *(*float64)(unsafe.Add(a, _consts[290]))
	z = *(*int32)(unsafe.Add(a, uint32(l+j*24+base.I32_trunc_sat_f64_u(X))+16))
	if z == -1 {
		goto c
	}
	j = z
	goto i
f:
	K = *(*int32)(unsafe.Add(a, _consts[291]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(L)
	if K&4 != 0 {
		goto n
	}
	C = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	o = Fn10151(m, b+16, b)
	a = m.M
	if o == 2 {
		goto p
	}
	p = o
q:
	e = base.F64_convert_i32_s(p)
	goto a
n:
	C = float64(16)
	goto o
p:
	p = 0
	goto q
d:
	d = float64(1)
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != -1 {
		t = y
		goto j
	}
	d = D
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto d
	}
	k = w
r:
	Fn9244(m, c+48, k)
	a = m.M
	F = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(U, F) != 0 {
		d = F
		goto b
	}
	V = *(*float64)(unsafe.Add(a, _consts[290]))
	x = *(*int32)(unsafe.Add(a, uint32(s+k*24+base.I32_trunc_sat_f64_u(V))+16))
	if x == -1 {
		goto d
	}
	k = x
	goto r
k:
	Q = *(*int32)(unsafe.Add(a, _consts[291]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(R)
	if Q&4 != 0 {
		goto s
	}
	E = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = E
	i = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	u = Fn10151(m, c+16, c)
	a = m.M
	if u == 2 {
		goto u
	}
	v = u
v:
	d = base.F64_convert_i32_s(v)
	goto b
s:
	E = float64(16)
	goto t
u:
	v = 0
	goto v
}
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e0, a, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, aT, fm, fn, p, U, fo, aU, fp, fq int32
	var fr, fs, aV, q, aW, ap, ft, fu, fv, fw, fx, fy, fz, fA, fB, aX int32
	var r, aY, aq, fC, fD, fE, fF, fG, fH, fI, fJ, fK, aZ, s, a0, ar int32
	var fL, fM, fN, fO, fP, a1, as, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, a2, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var a3, at, d, V, a4, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, ab, ac, a5, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, a6, a7, t, a8, au, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, a9, ba, u, bb, av, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, ad, bc, bd, be, bf, h, g7, bg int32
	var g8, g9, ha, hb, hc, hd, bh, bi, v, aw, he, bj, hf, hg, W, hh int32
	var bk, w, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, bl, bm, x int32
	var bn, ax, ht, hu, hv, hw, hx, hy, hz, bo, bp, ay, hA, hB, hC, hD int32
	var hE, hF, bq, az, hG, hH, hI, br, bs, y, bt, aA, hJ, hK, hL, hM int32
	var hN, hO, hP, K, X, hQ, aB, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, bu, bv, aC, h8, h9, Y, bw, bx int32
	var ia, ib, ic, by, bz, bA, bB, bC, id, bD, bE, ie, ig, ih, bF, bG int32
	var aD, ae, ii, ij, ik, il, L, bH, im, af, in, io, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, bI, iD, iE, iF, iG, iH int32
	var bJ, bK, aE, aF, bL, aG, Z, ag, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT int32
	var c, iU, iV, iW, bM, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, bN, bO, bP, bQ, bR int64
	var bS, jj, jk, bT, bU, bV, bW, jl, jm, bX, bY, bZ, b0, jn, jo, i int64
	var ah, b1, b2, jp, jq, b3, jr, js, jt, ju, b4, jv, jw, b5, b6, jx int64
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, z, jH, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, b7, b8, jX, b9, jY, jZ int64
	var j0, j1, j2, ca, j3, j4, A, j5, j6, j7, j8, j9, ka, kb, kc, kd int64
	var ke, cb, cc, cd, kf, kg, kh, ki, kj, kk, kl, km, kn, ce, cf, cg int64
	var ko, kp, kq, kr, ks, ch, ci, kt, cj, ku, kv, kw, kx, ky, kz, kA int64
	var B, kB, kC, kD, kE, ck, cl, kF, cm, kG, kH, kI, cn, co, kJ, kK int64
	var kL, kM, kN, kO, kP, kQ, cp, N, cq, cr, cs, ct, kR, kS, cu, O int64
	var cv, cw, cx, cy, kT, kU, cz, P, cA, cB, cC, cD, kV, kW, cE, Q int64
	var cF, cG, cH, cI, kX, kY, cJ, R, cK, cL, cM, cN, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li int64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, cO, lt, lu, lv, lw, lx int64
	var cP, cQ, cR, cS, ly, lz, lA, lB, lC, lD, cT, cU, cV, cW, lE, lF int64
	var lG, lH, lI, lJ, j, cX, ai, cY, lK, lL, lM, lN, cZ, c0, c1, lO int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, c2, c3, aj, c4, ak, lY, lZ int64
	var l5, c5, c6, l6, l7, l8, l9, ma, mb, c7, c8, al, c9, am, mc, md int64
	var me, da, db, mf, mg, k, dc, an, dd, mh, mi, mj, mk, l, de, ml int64
	var mm, mn, mo, mp, mq, mr, ms, mt, df, dg, dh, di, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, mD, mE, mF, dj, mG, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, mP, mQ, dk, mR, C, mS, mT, mU, mV, mW, mX, mY, mZ, m0 int64
	var m1, m2, m3, m4, m5, m6, m7, dl, dm, m8, dn, m9, na, nb, nc, nd int64
	var ne, nf, do, dp, ng, nh, dq, ni, D, nj, aH, dr, nk, nl, aI, nm int64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC int64
	var nD, ds, nE, nF, dt, du, nG, nH, nI, nJ, nK, nL, nM, dv, nN, dw int64
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, dx, nY, nZ, n0, n1, n2 int64
	var E, n3, n4, n5, n6, n7, n8, dy, dz, n9, dA, oa, ob, oc, od, oe int64
	var of, og, aJ, oh, oi, dB, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, ou, ov, dC, ow, F, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, oK, oL, oM, oN, oO, dD, dE, oP, dF, oQ, oR, oS, oT int64
	var oU, G, dG, dH, oV, oW, oX, oY, dI, dJ, oZ, o0, o1, o2, dK, dL int64
	var o3, dM, o4, o5, o6, dN, dO, o7, o8, o9, pa, pb, pc, pd, pe, pf int64
	var pg, dP, ph, H, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int64
	var pu, dQ, aK, pv, dR, pw, px, dS, aL, dT, py, pz, I, dU, dV, pA int64
	var pB, pC, pD, dW, dX, pE, pF, pG, pH, dY, dZ, pI, d0, pJ, pK, pL int64
	var pM, pN, pO, pP, pQ, pR, aM, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int64
	var p1, p2, p3, p4, p5, d1, d2, p6, p7, d3, p8, p9, qa, qb, d4, d5 int64
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, d6, d7, qn, qo, qp int64
	var qq, qr, qs, qt, qu, d8, d9, qv, qw, qx, qy, ea, qz, qA, qB, qC int64
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS int64
	var qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, eb, q3, q4, q5, aN, q6 int64
	var q7, q8, ec, q9, ra, rb, aO, rc, rd, re, aa, ed, rf, rg, ee, ef int64
	var rh, ri, eg, eh, ei, rj, rk, rl, rm, rn, ro, rp, rq, rr, ej, rs int64
	var rt, ru, rv, ao, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH int64
	var ek, el, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV int64
	var em, en, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, eo, ep, S, eq int64
	var er, es, et, r6, r7, eu, T, ev, ew, ex, ey, r8, r9 int64
	var sa, ez, eA, sb, sc, sd, se, e, sf, sg, sh, si, eB, eC, n, sj float64
	var sk, eD, eE, eF, sl, sm, sn, so, sp, sq, eG, eH, sr, f, ss, st float64
	var su, sv, sw, sx, eI, sy, aP, sz, eJ, eK, sA, sB, eL, sC, o, g float64
	var sD, sE, sF, sG, sH, eM, eN, sI, sJ, sK, aQ, eO, eP, sL, eQ, eR float64
	var sM, sN, J, sO, eS, aR, eT, sP, aS, sQ, eU, eV, eW, sR, eX, eY float64
	var eZ, sS, sT float64
	_, _ = fo, hY
	e0 = m.G0
	a = e0 - 8512
	m.G0 = a
	if 33030144 <= uint32(a+6432) {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e1-(a+6432)) < 131073 {
		goto K
	}
	Fn8678(m, a+6432)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
K:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	e3 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e3 != 0 {
		goto az
	}
	sa = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(sa) == 0 {
		goto aA
	}
az:
	iU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iU&4294967167 == 67 {
		goto i
	}
	iV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = iW
	Fn9670(m, a+8496, a+4576)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	if 1 < uint64(bM+-1) {
		goto aB
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	eA = float64(0)
	if base.F64_gt(ez, eA)|base.F64_lt(ez, eA) == 1 {
		goto i
	}
L:
	eu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = eu
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = T
	ev = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = ev
	ew = 4697650888368455680
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ew
	ex = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = T
	ey = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = T
	Fn9125(m, a+5872, a+4544, a+4528, a+4512, a+4496)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = r8
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = r9
	Fn10015(m, a+4480)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
M:
	f2 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	if f2 != 0 {
		goto aC
	}
	sl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	if base.I32_trunc_sat_f64_u(sl) == 0 {
		goto aD
	}
aC:
	f3 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	if f3 == 0 {
		goto aE
	}
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = k4
	Fn9166(m, a+8496, a+3328, 1110288, a+3312, 6340416, 1)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = k6
aD:
	f5 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	if f5 != 0 {
		goto aF
	}
	sm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	if base.I32_trunc_sat_f64_u(sm) == 0 {
		goto aG
	}
aF:
	f6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	if f6 == 0 {
		goto aH
	}
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = la
	Fn9166(m, a+8496, a+3296, 1110392, a+3280, 6340488, 1)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = lc
aG:
	f8 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	if f8 != 0 {
		goto aI
	}
	sn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	if base.I32_trunc_sat_f64_u(sn) == 0 {
		goto aJ
	}
aI:
	f9 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	if f9 == 0 {
		goto aK
	}
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = lg
	Fn9166(m, a+8496, a+3264, 1110312, a+3248, 6340560, 1)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = li
aJ:
	if a2 == 0 {
		goto aL
	}
	so = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	if base.I32_trunc_sat_f64_u(so) == 0 {
		goto aM
	}
aL:
	gb = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	if gb == 0 {
		goto aN
	}
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = lm
	Fn9166(m, a+8496, a+3232, 1110528, a+3216, 6340632, 1)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = lo
aM:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = lq
	Fn9770(m, l3, a+3200)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	a3 = 7
	Fn9120(m, a+8496, a3)
	b = m.M
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = ls
	at = 0
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	sp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	V = d + base.I32_trunc_sat_f64_u(sp)
	*(*int32)(unsafe.Add(b, uint32(V)+19)) = at
	*(*int32)(unsafe.Add(b, uint32(V)+16)) = at
	base.MemoryFill(m, V+24, at, int32(56))
	*(*uint16)(unsafe.Add(b, uint32(V))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[318])))
	if a4 != 0 {
		goto aO
	}
	ge = Fn10115(m, 1141464)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = base.F64_convert_i32_u(ge)
	cO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cO
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = lv
	Fn9394(m, a+8496, a+3184, 6329904, a+3168)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
aP:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = lx
	cP = 4697653705867001856
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = cP
	cQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = cQ
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = cR
	cS = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = cS
	ly = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = lz
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ly
	Fn9684(m, a+6384, a+3152, a+3136, a+3120)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = lD
	Fn9166(m, a+8496, a+3104, 1141408, a+3088, 6329976, 1)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cT = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = cT
	cU = 4697653774586478592
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = cU
	cV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = cV
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = cW
	lE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = lF
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = lE
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cW
	Fn9684(m, a+6384, a+3072, a+3056, a+3040)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = lJ
	Fn9166(m, a+8496, a+3024, 1141416, a+3008, 6330048, 1)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = j
	cX = 4697653843305955328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = cX
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = ai
	cY = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = j
	lK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	lL = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = lL
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = lK
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = j
	Fn9646(m, a+6144, a+2992, a+2976, a+2960, a+2944, a+2928)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if gl != 0 {
		goto aQ
	}
	sq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	if base.I32_trunc_sat_f64_u(sq) == 0 {
		goto j
	}
aQ:
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = lN
	Fn9695(m, a+8496, a+2912)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cZ
	Fn9683(m, a+8496, a+2896)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	if 1 < uint64(c1+-1) {
		goto aR
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto j
	}
N:
	ep = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = ep
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = S
	eq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = eq
	er = 4697654564860461056
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = er
	es = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = es
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = S
	et = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = et
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = S
	Fn9122(m, a+5152, a+2864, a+2848, a+2832, a+2816)
	b = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = r6
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = r7
	Fn10015(m, a+2800)
	b = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a2 = base.B2i32(b6&4294967295 == 0)
	goto M
k:
	cJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cJ
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = R
	cK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cK
	cL = 4697652915593019392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = cL
	cM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = R
	cN = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = R
	Fn9122(m, a+5488, a+3488, a+3472, a+3456, a+3440)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = k0
	Fn10015(m, a+3424)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = cE
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = Q
	cF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = cF
	cG = 4697653018672234496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = Q
	cI = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = Q
	Fn9122(m, a+5376, a+3568, a+3552, a+3536, a+3520)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kY
	Fn10015(m, a+3504)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = cz
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = P
	cA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cA
	cB = 4697650682210025472
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cB
	cC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = P
	cD = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = P
	Fn9125(m, a+5952, a+64, a+48, a+32, a+16)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a))) = kW
	Fn10015(m, a)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = i0
	i1 = *(*int64)(unsafe.Add(b, _consts[319]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = i1
	i2 = *(*int64)(unsafe.Add(b, _consts[320]))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = i2
	Fn9645(m, a+6416, a+4464, a+4448)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	if e7 != 0 {
		goto aS
	}
	sb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	if base.I32_trunc_sat_f64_u(sb) == 0 {
		goto aT
	}
aS:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = i4
	Fn10157(m, a+6384, a+4432, 1140976, 6340200)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = i6
aU:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(l3))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = jc
	Fn9678(m, a+8496, a+4400)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(l4))) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = jg
	Fn9691(m, a+6368, a+4384)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	if fc != 7 {
		goto aV
	}
	sc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	if base.I32_trunc_sat_f64_u(sc) == 0 {
		goto aW
	}
aV:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = ji
	Fn9770(m, a+8496, a+4368)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = bN
	Fn9691(m, a+6368, a+4352)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = bQ
	bR = 4698056505079889920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = bR
	bS = 4697652846873542656
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = bS
	jj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jk = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = bR
	Fn9696(m, a+6352, a+4336, a+4320, a+4304)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = bU
	bV = 4698056539439628288
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = bV
	bW = 4697519909045796864
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = bW
	jl = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = jl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = bV
	Fn9696(m, a+6336, a+4288, a+4272, a+4256)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = bY
	bZ = 4698056573799366656
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = bZ
	b0 = 4697519565448413184
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = b0
	jn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jo = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = bZ
	Fn9696(m, a+6320, a+4240, a+4224, a+4208)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = i
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = ah
	b1 = 4697520493161349120
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = b1
	b2 = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = i
	jp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	jq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = i
	Fn9646(m, a+6304, a+4192, a+4176, a+4160, a+4144, a+4128)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	b3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = b3
	fj = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	if fj != 0 {
		goto P
	}
	sd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	if base.I32_trunc_sat_f64_u(sd) != 0 {
		goto P
	}
	a2 = 1
	goto M
aB:
	if bM == 0 {
		goto L
	}
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = iY
	e5 = Fn10003(m, a+4560)
	b = m.M
	if e5 == 0 {
		goto L
	}
	goto i
aT:
	i7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = i8
	Fn9672(m, a+6400, a+4416)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aU
aW:
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = cu
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = O
	cv = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = cv
	cw = 4697521970630098944
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = cw
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = O
	cy = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	Fn9122(m, a+5792, a+144, a+128, a+112, a+96)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = kU
	Fn10015(m, a+80)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = js
	Fn9768(m, a+6272, a+4112)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	if fl != 7 {
		goto aX
	}
	se = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	if base.I32_trunc_sat_f64_u(se) == 0 {
		goto Q
	}
aX:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = ju
	aT = 0
	fm = Fn10129(m, a+4096, aT, aT)
	b = m.M
	if fm != 0 {
		goto Q
	}
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = b4
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = jw
	b5 = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = b4
	Fn9644(m, a+6288, a+4080, a+4064)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	U = base.I32_wrap_i64(b6)
	fo = base.B2i32(U != 72)
	aU = U & -129
	e = float64(0)
aY:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = e
	if U != 72 {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = 1
	sf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	fp = *(*int32)(unsafe.Add(b, uint32(p+base.I32_trunc_sat_f64_u(sf))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = base.F64_convert_i32_u(fp)
a0:
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	if jB != 1 {
		goto R
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if jC != 1 {
		goto R
	}
	sg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	sh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	if base.F64_lt(sg, sh) != 0 {
		goto S
	}
	goto O
Q:
	cp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = cp
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = N
	cq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = cq
	cr = 4697652915593019392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = N
	ct = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = N
	Fn9122(m, a+5600, a+3408, a+3392, a+3376, a+3360)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = kS
	Fn10015(m, a+3344)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = jy
	Fn9872(m, a+8496, a+4048)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = jA
	goto a0
S:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = e
	if U != 72 {
		goto a1
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto T
	}
	q = base.I32_trunc_sat_f64_u(e)
a2:
	if 2147483646 < uint32(q) {
		goto U
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto U
	}
	si = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	aW = base.I32_trunc_sat_f64_u(si)
	ap = p + aW
	ft = *(*int32)(unsafe.Add(b, uint32(ap)))
	if uint32(ft) <= uint32(q) {
		goto l
	}
	fu = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if uint32(fu) <= uint32(q) {
		goto l
	}
	fv = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	z = *(*int64)(unsafe.Add(b, uint32(p+fv+q<<3)))
	if z == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(z) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = z
m:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = b8
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = jX
	if base.I32_wrap_i64(b8) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = base.F64_convert_i32_u(aW)
	b9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = b9
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = jY
	Fn9424(m, a+6224, a+3904, q)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
a4:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = j0
n:
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = j2
	Fn9690(m, a+8496, a+3888)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	if 1 < uint64(ca+-1) {
		goto a5
	}
	eB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto V
	}
	goto k
R:
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = jG
	fr = Fn10149(m, a+4032, a+4016)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != -1 {
		goto O
	}
	goto S
l:
	b7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = b7
	goto m
a1:
	if aU != 67 {
		goto a6
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jO
	Fn9060(m, a+8496, a+3968, a+3952)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = jQ
	goto n
T:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a7
	}
	aV = 0
a8:
	q = aV
	goto a2
a7:
	aV = -1
	goto a8
U:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = jK
	Fn9878(m, a+6240, a+3936, a+3920)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto n
a3:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto m
a6:
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = jU
	Fn9878(m, a+8496, a+4000, a+3984)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = jW
	goto n
V:
	if base.F64_gt(e, float64(0)) == 0 {
		goto a9
	}
	n = float64(0)
ba:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = n
	if U != 72 {
		goto bb
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto W
	}
	r = base.I32_trunc_sat_f64_u(n)
bc:
	if 2147483646 < uint32(r) {
		goto X
	}
	if base.F64_ne(n, base.F64_convert_i32_u(r)) != 0 {
		goto X
	}
	sj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	aY = base.I32_trunc_sat_f64_u(sj)
	aq = p + aY
	fC = *(*int32)(unsafe.Add(b, uint32(aq)))
	if uint32(fC) <= uint32(r) {
		goto o
	}
	fD = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(fD) <= uint32(r) {
		goto o
	}
	fE = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	A = *(*int64)(unsafe.Add(b, uint32(p+fE+r<<3)))
	if A == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(A) {
		goto bd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = A
p:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ci
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = kt
	if base.I32_wrap_i64(ci) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = base.F64_convert_i32_u(aY)
	cj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cj
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ku
	Fn9424(m, a+8496, a+3696, r)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = kw
be:
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = ky
bf:
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = e
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		s = base.I32_trunc_sat_f64_u(e)
		goto bg
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto bh
	}
	aZ = 0
bi:
	s = aZ
bg:
	if 2147483646 < uint32(s) {
		goto Y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(s)) != 0 {
		goto Y
	}
	sk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	a0 = base.I32_trunc_sat_f64_u(sk)
	ar = p + a0
	fL = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(fL) <= uint32(s) {
		goto q
	}
	fM = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(fM) <= uint32(s) {
		goto q
	}
	fN = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	B = *(*int64)(unsafe.Add(b, uint32(p+fN+s<<3)))
	if B == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(B) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = B
r:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cl
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = kF
	if base.I32_wrap_i64(cl) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(a0)
	cm = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = cm
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = kG
	Fn9424(m, a+6176, a+3648, s)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
bk:
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = kI
s:
	eD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	eE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if co != 1 {
		goto bl
	}
	if cn != 1 {
		goto c
	}
	if base.F64_eq(eD, eE) != 0 {
		goto e
	}
c:
	eF = base.F64_add(n, float64(1))
	if base.F64_lt(eF, e) != 0 {
		n = eF
		goto ba
	}
a9:
	e = base.F64_add(e, float64(1))
	goto aY
a5:
	if ca == 0 {
		goto k
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = j4
	fB = Fn10003(m, a+3872)
	b = m.M
	if fB == 0 {
		goto k
	}
	goto V
o:
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = ch
	goto p
bb:
	if aU == 67 {
		goto bm
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ke
	Fn9878(m, a+8496, a+3856, a+3840)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = e
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = cc
	cd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cd
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = kh
	Fn9878(m, a+8496, a+3824, a+3808)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = kj
	goto s
W:
	if base.F64_gt(n, float64(0)) != 0 {
		goto bn
	}
	aX = 0
bo:
	r = aX
	goto bc
bn:
	aX = -1
	goto bo
X:
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = j8
	Fn9878(m, a+8496, a+3728, a+3712)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = ka
	goto bf
bd:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto p
bm:
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = kn
	Fn9060(m, a+8496, a+3792, a+3776)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = e
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = cf
	cg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cg
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = kq
	Fn9060(m, a+8496, a+3760, a+3744)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = ks
	goto s
bh:
	aZ = -1
	goto bi
q:
	ck = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = ck
	goto r
Y:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = kE
	Fn9878(m, a+6192, a+3680, a+3664)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto s
bj:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto r
bl:
	a1 = base.I32_wrap_i64(cn)
	as = base.I32_wrap_i64(co)
	if as&-129 != 67 {
		goto bp
	}
	if a1&-129 == 67 {
		goto bq
	}
bp:
	if as != a1 {
		goto c
	}
	if as != 4 {
		goto br
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = kM
	fQ = Fn10146(m, a+3632, a+3616)
	b = m.M
	if fQ == 0 {
		goto e
	}
	goto c
br:
	if base.I32_trunc_sat_f64_u(eD) == base.I32_trunc_sat_f64_u(eE) {
		goto e
	}
	goto c
bq:
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = kQ
	fR = Fn10130(m, a+3600, a+3584)
	b = m.M
	if fR == 0 {
		goto c
	}
	goto e
Z:
	g6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if g6 != 7 {
		goto aa
	}
	sz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(sz) != 0 {
		goto aa
	}
	ad = 0
	bc = 2
	bd = Fn10106(m, ad, bc)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bd))) = ad
	ds = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = ds
	eJ = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = eJ
	be = Fn10106(m, ad, bc)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+be))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = ds
	eK = base.F64_convert_i32_u(be)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = eK
	bf = 5
	Fn9120(m, a+8496, bf)
	b = m.M
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = nF
	sA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	h = d + base.I32_trunc_sat_f64_u(sA)
	g7 = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(g7)
	*(*int32)(unsafe.Add(b, uint32(h)+17)) = -1022932920
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4697520905478209536
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = eJ
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = eK
	dt = 0
	*(*int64)(unsafe.Add(b, uint32(h)+48)) = dt
	*(*int64)(unsafe.Add(b, uint32(h)+56)) = dt
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[321])))
	if bg != 0 {
		goto bs
	}
	g8 = Fn10115(m, 1141984)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = base.F64_convert_i32_u(g8)
	du = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = du
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = nI
	Fn9394(m, a+8496, a+2176, 6330480, a+2160)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
bt:
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = nL
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = nM
	Fn10157(m, a+8496, a+2144, 1110856, 6340992)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = dv
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = nN
	sB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	dw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dw
	if base.I32_wrap_i64(dv) != 72 {
		goto bu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	hb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(hb)
bv:
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = nR
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = nV
	Fn9873(m, a+8480, a+2112, a+2096, a+2080)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
aa:
	bh = Fn10115(m, 1142040)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 72
	eL = base.F64_convert_i32_u(bh)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eL
	bi = 8
	Fn9120(m, a+8496, bi)
	b = m.M
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = nX
	sC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	v = d + base.I32_trunc_sat_f64_u(sC)
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(v)+17)) = aw
	he = 195
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(he)
	*(*int64)(unsafe.Add(b, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(v)+20)) = aw
	base.MemoryFill(m, v+32, aw, int32(56))
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[322])))
	if bj != 0 {
		goto bw
	}
	hf = Fn10115(m, 1142112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = base.F64_convert_i32_u(hf)
	dx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dx
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = n0
	Fn9394(m, a+8496, a+2064, 6330552, a+2048)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
bx:
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = n2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = 0
	W = d + bh
	hh = *(*int32)(unsafe.Add(b, uint32(W)))
	if hh == 0 {
		goto by
	}
	o = float64(0)
bz:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = o
	if base.F64_gt(o, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	w = base.I32_trunc_sat_f64_u(o)
bA:
	if 2147483646 < uint32(w) {
		goto ac
	}
	if base.F64_ne(o, base.F64_convert_i32_u(w)) != 0 {
		goto ac
	}
	hi = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(hi) <= uint32(w) {
		goto t
	}
	hj = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(hj) <= uint32(w) {
		goto t
	}
	hk = *(*int32)(unsafe.Add(b, uint32(W)+4))
	E = *(*int64)(unsafe.Add(b, uint32(d+hk+w<<3)))
	if E == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(E) {
		goto bB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = E
u:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = dz
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = n9
	if base.I32_wrap_i64(dz) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = eL
	dA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dA
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = oa
	Fn9424(m, a+8496, a+2000, w)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = oc
bC:
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = od
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = oe
bD:
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = of
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = og
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aJ
	g = float64(0)
bE:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = g
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = oi
	Fn10157(m, a+8496, a+1984, 1110656, 6341064)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = dB
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = oj
	if base.I32_wrap_i64(dB) != 72 {
		goto bF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = 1
	sD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	ho = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sD))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = base.F64_convert_i32_u(ho)
bG:
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if oo != 1 {
		goto ad
	}
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	if op != 1 {
		goto ad
	}
	sE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	sF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	if base.F64_lt(sE, sF) != 0 {
		goto ae
	}
bH:
	K = 7
	X = 0
bI:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if 1 < uint64(dT+-1) {
		goto bJ
	}
	eO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) == 1 {
		goto af
	}
v:
	aM = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))))
	hY = base.B2i32(aM != 1)
	if aM != 1 {
		goto bK
	}
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = pT
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = pV
	Fn9290(m, a+8496, a+1360, a+1344)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = pX
bL:
	h1 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	if h1 != 0 {
		goto bM
	}
	sL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	if base.I32_trunc_sat_f64_u(sL) == 0 {
		goto f
	}
bM:
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = p5
	Fn9768(m, a+8496, a+1328)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = d2
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = p7
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d1
	Fn9693(m, a+6016, a+1312, a+1296)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if 1 < uint64(d3+-1) {
		goto bN
	}
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) == 1 {
		goto ag
	}
ah:
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = qu
	Fn10157(m, a+8496, a+1168, 1110656, 6341280)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = d8
	ih = 2
	bF = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	bG = int32(*(*uint16)(unsafe.Add(b, uint32(bF<<1)+uint32(_consts[323]))))
	aD = bF * 12
	ae = *(*int32)(unsafe.Add(b, uint32(aD)+uint32(_consts[324])))
	ii = *(*int32)(unsafe.Add(b, uint32(aD)+uint32(_consts[325])))
	if uint32(ii) <= uint32(ae) {
		goto bO
	}
	*(*int32)(unsafe.Add(b, uint32(aD)+uint32(_consts[324]))) = ae + bG
	ij = *(*int32)(unsafe.Add(b, _consts[326]))
	ik = 72
	*(*uint8)(unsafe.Add(b, uint32(ij+int32(uint32(ae)>>4)))) = uint8(ik)
	L = ae
bP:
	bH = 0
	im = *(*int32)(unsafe.Add(b, _consts[107]))
	af = im + L
	*(*int32)(unsafe.Add(b, uint32(af)+12)) = bH
	*(*int32)(unsafe.Add(b, uint32(af)+8)) = ih
	*(*int32)(unsafe.Add(b, uint32(af)+4)) = L + 16
	*(*int32)(unsafe.Add(b, uint32(af))) = bH
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = qw
	Fn10109(m, L, 0, a+1152)
	b = m.M
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = qy
	Fn10109(m, L, 1, a+1136)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = base.F64_convert_i32_u(L)
	sP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	in = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	ea = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = ea
	if in != 72 {
		goto bQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	io = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sP))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(io)
bR:
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = qB
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = qC
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = qD
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = qE
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = qF
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = qG
	Fn9873(m, a+8480, a+1104, a+1088, a+1072)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
f:
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = qH
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = qI
	ir = Fn10129(m, a+1056, 560, 4)
	b = m.M
	if ir == 0 {
		goto ai
	}
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = qK
	is = Fn10129(m, a+1040, 1141448, 2)
	b = m.M
	if is != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 0
ai:
	if aM != 1 {
		goto bS
	}
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = qM
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = qQ
	Fn9292(m, a+8496, a+976, a+960, a+944)
	b = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = qS
bT:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 1
	aS = base.F64_add(o, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = aS
	iv = *(*int32)(unsafe.Add(b, uint32(W)))
	if base.F64_lt(aS, base.F64_convert_i32_u(iv)) != 0 {
		o = aS
		goto bz
	}
by:
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = q2
	Fn10157(m, a+8496, a+928, 1110640, 6341352)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = eb
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = q3
	if base.I32_wrap_i64(eb) != 72 {
		goto bU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = 1
	sQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	ix = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sQ))))
	eU = base.F64_convert_i32_u(ix)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = eU
	eW = eU
bV:
	if base.F64_eq(eW, float64(0)) != 0 {
		goto aj
	}
b:
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = rS
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = rU
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = rV
	Fn9770(m, a+8496, a+528)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = en
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = rX
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = em
	Fn9166(m, a+8496, a+512, 1140976, a+496, 6330624, 1)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = rZ
	r0 = *(*int64)(unsafe.Add(b, _consts[319]))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r0
	r1 = *(*int64)(unsafe.Add(b, _consts[320]))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = r1
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r3
	Fn9676(m, a+8496, a+480, a+464, a+448)
	b = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if iO == 0 {
		goto bW
	}
	r4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r4
	r5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = r5
bX:
	m.G0 = a + 8512
	return
aE:
	Fn10017(m, 42, 1103048)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 1103048)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn10017(m, 42, 1103048)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 1103048)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*uint16)(unsafe.Add(b, uint32(V)+6)) = uint16(a4)
	goto aP
j:
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = lT
	Fn9166(m, a+8496, a+2784, 1141424, a+2768, 6330120, 1)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = lX
	gr = Fn10115(m, 1141824)
	b = m.M
	c2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = c2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = base.F64_convert_i32_u(gr)
	c3 = 4697654702299414528
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = c3
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = aj
	c4 = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = aj
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = ak
	lY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = lZ
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c2
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ak
	Fn9646(m, a+8496, a+2752, a+2736, a+2720, a+2704, a+2688)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = c6
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = l7
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c5
	Fn9166(m, a+8496, a+2672, 1141432, a+2656, 6330192, 1)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = mb
	gu = Fn10115(m, 1141904)
	b = m.M
	c7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = c7
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = base.F64_convert_i32_u(gu)
	c8 = 4697655114616274944
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = c8
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = al
	c9 = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = al
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = am
	mc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = md
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c7
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = me
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = am
	Fn9646(m, a+8496, a+2640, a+2624, a+2608, a+2592, a+2576)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = db
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = mg
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = da
	Fn9166(m, a+8496, a+2560, 1141440, a+2544, 6330264, 1)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = k
	dc = 4697655423853920256
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = dc
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = an
	dd = 4697652503276158976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = k
	mh = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	mi = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = mi
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = mh
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = k
	Fn9646(m, a+6128, a+2528, a+2512, a+2496, a+2480, a+2464)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if gy != 0 {
		goto bY
	}
	sr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(sr) == 0 {
		goto bZ
	}
bY:
	gz = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	ab = Fn10049(m, gz, 72)
	b = m.M
	ac = d + ab
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ac)+4)) = ab + 16
	a5 = 0
	*(*int32)(unsafe.Add(b, uint32(ac))) = a5
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = mk
	Fn10109(m, ab, a5, a+2448)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ac))) = 1
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[183]))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = l
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = base.F64_convert_i32_u(ab)
	de = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = de
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = l
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = mm
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = de
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = mn
	Fn9185(m, a+8496, a+2432, a+2416, a+2400, a+2384)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = mp
bZ:
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = mt
	Fn9166(m, a+8496, a+2368, 1141448, a+2352, 6330336, 1)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	df = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = df
	dg = 4697655492573396992
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = dg
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = dh
	di = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = di
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	mx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = mx
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = mw
	Fn9684(m, a+6384, a+2336, a+2320, a+2304)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = mB
	Fn9166(m, a+8496, a+2288, 1141456, a+2272, 6330408, 1)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = mD
	Fn9691(m, a+6368, a+2256)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 0
	f = float64(0)
b0:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = f
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = mF
	Fn10157(m, a+8496, a+2240, 1110856, 6340704)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = dj
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = mG
	if base.I32_wrap_i64(dj) != 72 {
		goto b1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = 1
	ss = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	gG = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ss))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = base.F64_convert_i32_u(gG)
b2:
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	if mJ != 1 {
		goto ak
	}
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	if mK != 1 {
		goto ak
	}
	st = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	su = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	if base.F64_lt(st, su) != 0 {
		goto al
	}
	goto Z
aR:
	if c1 == 0 {
		goto N
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = lP
	gp = Fn10003(m, a+2880)
	b = m.M
	if gp == 0 {
		goto N
	}
	goto j
b1:
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = mI
	Fn9872(m, a+6256, a+2224)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto b2
al:
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = mQ
	Fn10157(m, a+8496, a+432, 1110856, 6340776)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = dk
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = mR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = f
	a6 = base.I32_wrap_i64(dk)
	if a6 != 72 {
		goto b3
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto am
	}
	t = base.I32_trunc_sat_f64_u(f)
b4:
	if 2147483646 < uint32(t) {
		goto an
	}
	if base.F64_ne(f, base.F64_convert_i32_u(t)) != 0 {
		goto an
	}
	sv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	a8 = base.I32_trunc_sat_f64_u(sv)
	au = d + a8
	gL = *(*int32)(unsafe.Add(b, uint32(au)))
	if uint32(gL) <= uint32(t) {
		goto w
	}
	gM = *(*int32)(unsafe.Add(b, uint32(au)+8))
	if uint32(gM) <= uint32(t) {
		goto w
	}
	gN = *(*int32)(unsafe.Add(b, uint32(au)+4))
	C = *(*int64)(unsafe.Add(b, uint32(d+gN+t<<3)))
	if C == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(C) {
		goto b5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = C
x:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = dm
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = m8
	if base.I32_wrap_i64(dm) != 0 {
		goto b6
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = base.F64_convert_i32_u(a8)
	dn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dn
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = m9
	Fn9424(m, a+8496, a+320, t)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = na
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = nb
b6:
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = nd
y:
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = nf
	Fn10157(m, a+8496, a+304, 1110632, 6340848)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = do
	gT = Fn10129(m, a+288, 1110624, 1)
	b = m.M
	if gT == 0 {
		goto b7
	}
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = nh
	Fn10157(m, a+8496, a+272, 1110856, 6340920)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = dq
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = ni
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = f
	a9 = base.I32_wrap_i64(dq)
	if a9 != 72 {
		goto b8
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	u = base.I32_trunc_sat_f64_u(f)
b9:
	if 2147483646 < uint32(u) {
		goto ap
	}
	if base.F64_ne(f, base.F64_convert_i32_u(u)) != 0 {
		goto ap
	}
	sw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	bb = base.I32_trunc_sat_f64_u(sw)
	av = d + bb
	gV = *(*int32)(unsafe.Add(b, uint32(av)))
	if uint32(gV) <= uint32(u) {
		goto g
	}
	gW = *(*int32)(unsafe.Add(b, uint32(av)+8))
	if uint32(gW) <= uint32(u) {
		goto g
	}
	gX = *(*int32)(unsafe.Add(b, uint32(av)+4))
	D = *(*int64)(unsafe.Add(b, uint32(d+gX+u<<3)))
	if D == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(D) {
		goto ca
	}
	aI = 1
	aP = base.F64_reinterpret_i64(D)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aI
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = aP
z:
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = nD
b7:
	f = base.F64_add(f, float64(1))
	goto b0
ak:
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = mO
	gI = Fn10149(m, a+2208, a+2192)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI != -1 {
		goto Z
	}
	goto al
w:
	dl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dl
	goto x
b3:
	if a6&-129 != 67 {
		goto cb
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = mZ
	Fn9060(m, a+8496, a+384, a+368)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = m1
	goto y
am:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cc
	}
	a7 = 0
cd:
	t = a7
	goto b4
cc:
	a7 = -1
	goto cd
an:
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = mV
	Fn9878(m, a+6208, a+352, a+336)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto y
b5:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto x
cb:
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = m5
	Fn9878(m, a+8496, a+416, a+400)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = m7
	goto y
b8:
	if a9&-129 != 67 {
		goto ce
	}
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = nt
	Fn9060(m, a+8496, a+224, a+208)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = nv
	goto z
ao:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cf
	}
	ba = 0
cg:
	u = ba
	goto b9
cf:
	ba = -1
	goto cg
ap:
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = np
	Fn9878(m, a+6080, a+192, a+176)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto z
g:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = base.F64_convert_i32_u(bb)
	dr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dr
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = nk
	Fn9424(m, a+8496, a+160, u)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	sy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	aI = nl
	aP = sy
	goto aq
ca:
	if D&4398046511104 == 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	sx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	aH = nj
	eI = sx
ci:
	if base.I32_wrap_i64(aH) != 0 {
		aI = aH
		aP = eI
		goto aq
	}
	goto g
ch:
	aH = int64(uint64(D)>>43) & 255
	eI = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto ci
ce:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = nw
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = nz
	Fn9878(m, a+8496, a+256, a+240)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = nB
	goto z
bs:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(bg)
	goto bt
bu:
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = nP
	Fn9872(m, a+8496, a+2128)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto bv
bw:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(bj)
	goto bx
ab:
	if base.F64_gt(o, float64(0)) != 0 {
		goto cj
	}
	bk = 0
ck:
	w = bk
	goto bA
cj:
	bk = -1
	goto ck
t:
	dy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dy
	goto u
ac:
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = n3
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = n5
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = n6
	Fn9290(m, a+8496, a+2032, a+2016)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = n7
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = n8
	goto bD
bB:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto u
cl:
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = pg
	Fn10157(m, a+8496, a+1648, 1110656, 6341208)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dP
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ph
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = g
	br = base.I32_wrap_i64(dP)
	if br != 72 {
		goto cm
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	y = base.I32_trunc_sat_f64_u(g)
cn:
	if 2147483646 < uint32(y) {
		goto as
	}
	if base.F64_ne(g, base.F64_convert_i32_u(y)) != 0 {
		goto as
	}
	sI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	bt = base.I32_trunc_sat_f64_u(sI)
	aA = d + bt
	hJ = *(*int32)(unsafe.Add(b, uint32(aA)))
	if uint32(hJ) <= uint32(y) {
		goto A
	}
	hK = *(*int32)(unsafe.Add(b, uint32(aA)+8))
	if uint32(hK) <= uint32(y) {
		goto A
	}
	hL = *(*int32)(unsafe.Add(b, uint32(aA)+4))
	H = *(*int64)(unsafe.Add(b, uint32(d+hL+y<<3)))
	if H == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(H) {
		goto co
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = H
B:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aK
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = pv
	if base.I32_wrap_i64(aK) != 0 {
		dS = aK
		goto cp
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = base.F64_convert_i32_u(bt)
	dR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dR
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = pw
	Fn9424(m, a+5984, a+1536, y)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	dS = px
cp:
	sK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	aL = dS
	aQ = sK
cq:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aL
	K = base.I32_wrap_i64(aL)
	X = base.I32_trunc_sat_f64_u(aQ)
	goto bI
bF:
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ol
	Fn9872(m, a+8496, a+1968)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = om
	on = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = on
	goto bG
ae:
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ov
	Fn10157(m, a+8496, a+1920, 1110656, 6341136)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = dC
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ow
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = g
	bl = base.I32_wrap_i64(dC)
	if bl != 72 {
		goto cr
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto at
	}
	x = base.I32_trunc_sat_f64_u(g)
cs:
	if 2147483646 < uint32(x) {
		goto au
	}
	if base.F64_ne(g, base.F64_convert_i32_u(x)) != 0 {
		goto au
	}
	sG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	bn = base.I32_trunc_sat_f64_u(sG)
	ax = d + bn
	ht = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(ht) <= uint32(x) {
		goto C
	}
	hu = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if uint32(hu) <= uint32(x) {
		goto C
	}
	hv = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	F = *(*int64)(unsafe.Add(b, uint32(d+hv+x<<3)))
	if F == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(F) {
		goto ct
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = F
D:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = dE
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = oP
	if base.I32_wrap_i64(dE) != 0 {
		goto cu
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = base.F64_convert_i32_u(bn)
	dF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dF
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = oQ
	Fn9424(m, a+8496, a+1808, x)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = oS
cu:
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = oU
E:
	bo = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if bo != 72 {
		goto cv
	}
	sH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	bp = base.I32_trunc_sat_f64_u(sH)
	ay = d + bp
	hA = *(*int32)(unsafe.Add(b, uint32(ay)))
	if hA == 0 {
		goto F
	}
	hB = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if hB == 0 {
		goto F
	}
	hC = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	G = *(*int64)(unsafe.Add(b, uint32(d+hC)))
	if G == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(G) {
		goto cw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = G
G:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dL
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = o3
	if base.I32_wrap_i64(dL) != 0 {
		goto cx
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = base.F64_convert_i32_u(bp)
	dM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dM
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = o4
	Fn9424(m, a+6096, a+1728, 0)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
cx:
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = o6
av:
	eM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	eN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	if dO != 1 {
		goto cy
	}
	if dN != 1 {
		goto d
	}
	if base.F64_eq(eM, eN) != 0 {
		goto h
	}
d:
	g = base.F64_add(g, float64(1))
	goto bE
ad:
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = or
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ot
	hq = Fn10149(m, a+1952, a+1936)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq != -1 {
		goto bH
	}
	goto ae
C:
	dD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dD
	goto D
cr:
	if bl&-129 != 67 {
		goto cz
	}
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = oG
	Fn9060(m, a+8496, a+1872, a+1856)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = oI
	goto E
at:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cA
	}
	bm = 0
cB:
	x = bm
	goto cs
cA:
	bm = -1
	goto cB
au:
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ox
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = oz
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = oA
	Fn9878(m, a+8496, a+1840, a+1824)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = oC
	goto E
ct:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto D
cz:
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = oJ
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = oM
	Fn9878(m, a+8496, a+1904, a+1888)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = oO
	goto E
F:
	dK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dK
	goto G
cv:
	if bo&-129 != 67 {
		goto cC
	}
	dG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = dG
	dH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = dH
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = oV
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = oW
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dH
	Fn9060(m, a+8496, a+1760, a+1744)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = oX
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = oY
	goto av
cw:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto G
cC:
	dI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = dI
	dJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = dJ
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = o0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dJ
	Fn9878(m, a+8496, a+1792, a+1776)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = o1
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = o2
	goto av
h:
	goto cl
cy:
	bq = base.I32_wrap_i64(dN)
	az = base.I32_wrap_i64(dO)
	if az&-129 != 67 {
		goto cD
	}
	if bq&-129 == 67 {
		goto cE
	}
cD:
	if az != bq {
		goto d
	}
	if az != 4 {
		goto cF
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = pa
	hG = Fn10146(m, a+1712, a+1696)
	b = m.M
	if hG == 0 {
		goto h
	}
	goto d
cF:
	if base.I32_trunc_sat_f64_u(eM) == base.I32_trunc_sat_f64_u(eN) {
		goto h
	}
	goto d
cE:
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = pb
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = pe
	hH = Fn10130(m, a+1680, a+1664)
	b = m.M
	if hH == 0 {
		goto d
	}
	goto h
A:
	dQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dQ
	goto B
H:
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	sJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	aL = pu
	aQ = sJ
	goto cq
cm:
	if br&-129 != 67 {
		goto cG
	}
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = pn
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = pp
	Fn9060(m, a+8496, a+1600, a+1584)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto H
ar:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cH
	}
	bs = 0
cI:
	y = bs
	goto cn
cH:
	bs = -1
	goto cI
as:
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = pl
	Fn9878(m, a+8496, a+1568, a+1552)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto H
co:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto B
cG:
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = pr
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = pt
	Fn9878(m, a+8496, a+1632, a+1616)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto H
af:
	if K != 72 {
		goto cJ
	}
	aB = d + X
	hR = *(*int32)(unsafe.Add(b, uint32(aB)))
	if uint32(hR) < 2 {
		goto I
	}
	hS = *(*int32)(unsafe.Add(b, uint32(aB)+8))
	if uint32(hS) <= 1 {
		goto I
	}
	hT = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	I = *(*int64)(unsafe.Add(b, uint32(d+hT)+8))
	if I == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(I) {
		goto cK
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = I
J:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = dZ
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = pI
	if base.I32_wrap_i64(dZ) != 0 {
		goto cL
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = base.F64_convert_i32_u(X)
	d0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d0
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = pJ
	Fn9424(m, a+8496, a+1440, 1)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = pL
cL:
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = pN
aw:
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = pR
	Fn9693(m, a+6016, a+1424, a+1408)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto v
bJ:
	if dT == 0 {
		goto v
	}
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = pz
	hQ = Fn10003(m, a+1520)
	b = m.M
	if hQ == 0 {
		goto v
	}
	goto af
I:
	dY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = dY
	goto J
cJ:
	if K&-129 != 67 {
		goto cM
	}
	dU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = dU
	dV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = dV
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = pB
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dV
	Fn9060(m, a+8496, a+1472, a+1456)
	b = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = pD
	goto aw
cK:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto J
cM:
	dW = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = dW
	dX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = dX
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = pF
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dX
	Fn9878(m, a+8496, a+1504, a+1488)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = pH
	goto aw
bK:
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = p1
	Fn9290(m, a+8496, a+1392, a+1376)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = p3
	goto bL
ag:
	if K == 72 {
		goto cN
	}
	if K == 81 {
		goto cO
	}
	if K != 0 {
		goto cP
	}
	Fn10017(m, 42, 1103048)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if d3 == 0 {
		goto ah
	}
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = p9
	h4 = Fn10003(m, a+1280)
	b = m.M
	if h4 == 0 {
		goto ah
	}
	goto ag
cP:
	d6 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = d6
	d7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = d7
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = qo
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d7
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = qq
	Fn9292(m, a+8496, a+1216, a+1200, a+1184)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = qs
	goto f
cO:
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if qc != 1 {
		goto cQ
	}
	sM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	J = sM
cR:
	bu = d + X
	bv = *(*int32)(unsafe.Add(b, uint32(bu)))
	if bv != -1 {
		bC = bv
		goto cS
	}
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = qh
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = qi
	aC = a + 1248
	h8 = 0
	h9 = m.G0
	Y = h9 - 16
	m.G0 = Y
	bw = *(*int32)(unsafe.Add(b, _consts[107]))
	sO = *(*float64)(unsafe.Add(b, uint32(aC)))
	bx = bw + base.I32_trunc_sat_f64_u(sO)
	ia = *(*int32)(unsafe.Add(b, uint32(bx)+4))
	ib = *(*int32)(unsafe.Add(b, uint32(bx)+8))
	ic = *(*int32)(unsafe.Add(b, uint32(ia-ib+bw)))
	if ic&2147483647 == 2147483646 {
		bB = h8
		goto cT
	}
	qj = *(*int64)(unsafe.Add(b, uint32(aC)+8))
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = qj
	qk = *(*int64)(unsafe.Add(b, uint32(aC)))
	*(*int64)(unsafe.Add(b, uint32(Y))) = qk
	by = Fn9061(m, Y)
	b = m.M
	bz = 0
	if bz < by {
		goto cU
	}
	bA = bz
cV:
	bB = bA
cT:
	m.G0 = Y + 16
	bC = bB
cS:
	if uint32(bC) < 2 {
		goto cW
	}
	id = *(*int32)(unsafe.Add(b, uint32(bu)+4))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto cX
	}
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
cY:
	*(*uint8)(unsafe.Add(b, uint32(d+id+5))) = uint8(bE)
cW:
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = ql
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = qm
	goto f
cN:
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = qb
	Fn10112(m, X, 1, a+1232)
	b = m.M
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = d4
	goto f
cQ:
	h6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if h6 != 1 {
		goto cZ
	}
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = qd
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = qe
c0:
	sN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	J = sN
	goto cR
cZ:
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = qf
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = qg
	Fn9062(m, a+8496, a+1264)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto c0
cU:
	bA = by
	goto cV
cX:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		bD = 0
		goto c1
	}
	eS = float64(4.294967296e+09)
	aR = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), eS)), J)
	if base.F64_lt(aR, float64(0)) != 0 {
		goto c2
	}
	eT = aR
c3:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eT))
c1:
	bE = bD
	goto cY
c2:
	eT = base.F64_add(aR, eS)
	goto c3
bO:
	il = Fn10019(m, bG, 72)
	b = m.M
	L = il
	goto bP
bQ:
	qz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = qA
	Fn9872(m, a+8496, a+1120)
	b = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto bR
bS:
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = qU
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = qW
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = qY
	Fn9292(m, a+8496, a+1024, a+1008, a+992)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = q0
	goto bT
ax:
	Fn10017(m, 42, 1110968)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q8
	Fn10157(m, a+8496, a+896, 1110656, 6341424)
	b = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = ec
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = q9
	if base.I32_wrap_i64(ec) != 72 {
		goto c4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = 1
	sR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	iA = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(sR))))
	eX = base.F64_convert_i32_u(iA)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = eX
	eZ = eX
c5:
	if base.F64_eq(eZ, float64(0)) != 0 {
		goto ay
	}
	goto b
c6:
	if base.I32_wrap_i64(aN) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(eV) != 0 {
		goto b
	}
	goto aj
bU:
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = q4
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q5
	Fn9872(m, a+8496, a+912)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = aN
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = q6
	eV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[297])))
	if aN != 1 {
		goto c6
	}
	eW = eV
	goto bV
ay:
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = re
	Fn10157(m, a+8496, a+864, 1110856, 6341496)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = aa
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = ed
	if aa == 0 {
		goto ax
	}
	sS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	bI = base.I32_trunc_sat_f64_u(sS)
	if aa != 7 {
		goto c7
	}
	if bI == 0 {
		goto ax
	}
c7:
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = rg
	Fn10157(m, a+8496, a+848, 1110856, 6341568)
	b = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ee
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = rh
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ri
	Fn9674(m, a+6208, a+832, a+816)
	b = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = 4607182418800017408
	if base.I32_wrap_i64(aa) != 72 {
		goto c8
	}
	iF = *(*int32)(unsafe.Add(b, uint32(d+bI)+12))
	if iF == 0 {
		goto c9
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eg
	Fn10157(m, a+8496, a+720, 1110920, 6341640)
	b = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	sT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = sT
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ei
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = rm
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ro
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = rp
	Fn9876(m, a+8496, a+704, a+688, a+672, a+656)
	b = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = rr
da:
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = rG
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = rH
	goto b
db:
	if base.I32_wrap_i64(aO) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(eY) != 0 {
		goto b
	}
	goto ay
c4:
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ra
	rb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = rb
	Fn9872(m, a+8496, a+880)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = aO
	rc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = rc
	eY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[315])))
	if aO != 1 {
		goto db
	}
	eZ = eY
	goto c5
c8:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = el
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ek
	Fn10157(m, a+5968, a+800, 1110920, 6351296)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = rI
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = rK
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = rM
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = rP
	Fn9876(m, a+8496, a+784, a+768, a+752, a+736)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = rQ
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = rR
	goto b
c9:
	bJ = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	bK = 72
	aE = Fn10049(m, bJ, bK)
	b = m.M
	aF = d + aE
	ej = 2
	*(*int64)(unsafe.Add(b, uint32(aF)+8)) = ej
	bL = 16
	*(*int32)(unsafe.Add(b, uint32(aF)+4)) = aE + bL
	aG = 0
	*(*int32)(unsafe.Add(b, uint32(aF))) = aG
	Z = Fn10049(m, bJ, bK)
	b = m.M
	ag = d + Z
	*(*int64)(unsafe.Add(b, uint32(ag)+8)) = ej
	*(*int32)(unsafe.Add(b, uint32(ag)+4)) = Z + bL
	*(*int32)(unsafe.Add(b, uint32(ag))) = aG
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = rs
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = rt
	Fn10109(m, Z, aG, a+640)
	b = m.M
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ru
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = rv
	Fn10109(m, Z, 1, a+624)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(ag))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = base.F64_convert_i32_u(aE)
	ao = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ao
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = rw
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ry
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = rA
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = rC
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ao
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = rD
	Fn8740(m, a+8496, a+608, a+592, a+576, a+560, a+544)
	b = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = rE
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = rF
	goto da
bW:
	eo = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eo
	*(*int64)(unsafe.Add(b, uint32(l0))) = eo
	goto bX
}
