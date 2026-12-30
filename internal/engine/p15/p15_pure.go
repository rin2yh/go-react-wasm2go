package p15

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p14"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var ei, b, ej, ek, bb, el, em, d, bc, an, en, eo, ep, bd, eq, er int32
	var ao, be, bf, ap, es, et, eu, bg, ev, ew, ex, ey, F, T, bh, ez int32
	var N, G, eA, l, bi, bj, eB, U, O, H, eC, n, bk, bl, eD, V int32
	var eE, o, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, bm, e1, e2, aq, ar, as, e3, at int32
	var e4, au, e5, e6, W, bn, e7, e8, X, e9, fa, Y, fb, bo, fc, fd int32
	var fe, ff, bp, z, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var bq, fs, ft, p, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, av, fL, fM, fN, fO, I, fP, fQ, e, br, aw int32
	var fR, fS, fT, bs, bt, fU, fV, bu, J, fW, fX, f, bv, ax, fY, fZ int32
	var f0, bw, f1, f2, f3, f4, f5, f6, bx, f7, f8, ay, az, aA, by, bz int32
	var bA, aB, Z, f9, ga, gb, P, aa, bB, gc, bC, gd, aC, bD, bE, ge int32
	var gf, bF, gg, gh, gi, gj, aD, gk, gl, aE, gm, gn, aF, gp, gq, aG int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, aH, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, bG, gJ, gK, bH, q, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, r, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, aI, aJ, aK, hi, aL, hj int32
	var hk, aM, hl, hm, aN, s, hn, ho, bI, g, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, aO, hW, hX, bJ, bK int32
	var bL, hY, bM, hZ, h0, h1, bN, h2, bO, h3, h4, h5, h6, h7, h8, bP int32
	var bQ, h9, ia, aP, ib, ic, id, aQ, ie, ig, ih, t, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, bR, bS, bT, aR, ab, iE, iF, iG, Q, ac, bU, iH, bV, iI int32
	var aS, bW, bX, iJ, iK, bY, iL, iM, iN, iO, aT, aU, aV int32
	var c, bZ, iP, iQ, b0, A, b1, b2, iR, iS, iT, b3, b4, iU, iV, b5 int64
	var b6, iW, iX, b7, b8, iY, iZ, b9, ca, i0, i1, cb, i2, i3, aW, i4 int64
	var i5, i6, i7, i8, cc, i9, ja, jb, cd, jc, jd, je, jf, jg, ce, jh int64
	var ji, jj, cf, jk, jl, jm, jn, jo, jp, jq, jr, aX, js, jt, ad, ju int64
	var jv, jw, jx, u, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, cg, jS, jT, ch, jU, jV, ci, cj int64
	var jW, jX, jY, jZ, j0, j1, ck, cl, j2, j3, j4, j5, j6, j7, cm, ae int64
	var j8, j9, ka, cn, kb, kc, R, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var B, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int64
	var kB, co, cp, kC, cq, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, v, kW, kX, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, cr, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var aY, li, lj, lk, ll, lm, ln, lo, cs, lp, lq, ct, cu, cv, cw, lr int64
	var ls, lt, lu, lv, lw, lx, ly, cx, C, cy, cz, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, cA, lI, lJ, lK, cB, D, cC, cD, lL, lM, lN, lO int64
	var lP, lQ, lR, w, lS, lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc, md int64
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, cE, cF, cG, cH, cI, af int64
	var cJ, x, cK, mo, mp, mq, mr, ms, mt, mu, cL, cM, cN, cO, cP, mv int64
	var cQ, mw, mx, cR, my, mz, cS, cT, mA, mB, cU, mC, cV, cW, mD, mE int64
	var mF, mG, mH, mI, cX, cY, mJ, mK, mL, mM, mN, mO, cZ, c0, mP, mQ int64
	var mR, mS, mT, mU, c1, c2, mV, mW, c3, mX, c4, c5, mY, mZ, m0, m1 int64
	var m2, m3, c6, c7, m4, m5, c8, c9, h, m6, m7, m8, m9, da, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, db int64
	var K, nr, ns, nt, nu, aZ, nv, nw, nx, ny, nz, a0, a1, dc, nA, nB int64
	var dd, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, y, nO, nP int64
	var nQ, nR, nS, nT, nU, nV, nW, nX, de, nY, nZ, n0, n1, n2, n3, n4 int64
	var n5, n6, n7, ag, n8, L, a2, n9, oa, ob, oc, od, oe, of, og, oh int64
	var oi, ah, oj, ok, ol, om, on, oo, op, oq, df, dg, or, os, dh, ot int64
	var ou, di, ov, ow, dj, dk, ox, oy, oz, oA, dl, oB, oC, ai, oD, oE int64
	var oF, dm, oG, oH, S, dn, do, dp, oI, oJ, dq, oK, oL, dr, oM, oN int64
	var ds, oO, oP, dt, oQ, oR, oS, oT, oU, oV, i, du, oW, oX, oY, oZ int64
	var o0, o1, o2, o3, o4, o5, dv, dw, aj, o6, o7, o8, dx, o9, pa, pb int64
	var pc, pd, pe, pf, pg, dy, dz, ph, pi, pj, pk, pl, pm, pn, po, dA int64
	var dB, pp, pq, pr, ps, pt, pu, dC, dD, pv, pw, px, py, pz, pA, dE int64
	var dF, pB, pC, dG, dH, dI, pD, pE, pF, dJ, pG, pH, dK, pI, pJ, dL int64
	var dM, pK, pL, dN, pM, pN, pO, pP, pQ, pR, pS, pT, ak, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, a3, a4 int64
	var qb, qc, qd, qe, qf, qg, dO, dP, dQ, dR, dS, al, dT, dU, qh, qi int64
	var qj, qk, ql, qm, qn, qo, qp, dV, qq, qr, qs, qt, qu, qv, qw, qx int64
	var qy, dW, dX, qz, qA, qB, qC int64
	var qD, qE, qF, qG, a5, a6, dY, qH, qI, qJ, qK, qL, qM, qN, qO, qP float64
	var qQ, dZ, qR, qS, qT, d0, d1, E, qU, qV, qW, qX, qY, qZ, q0, d2 float64
	var d3, d4, d5, q1, q2, q3, q4, q5, d6, a7, q6, j, q7, q8, q9, ra float64
	var rb, d7, d8, rc, rd, re, rf, rg, rh, a8, a9, ri, rj, rk, d9, ea float64
	var eb, ba, rl, rm, rn, ro, ec, ed, rp, ee, ef, eg, eh, rq, rr, rs float64
	var rt, ru, am, rv, rw, k, rx, ry float64
	_ = fb
	ei = m.G0
	b = ei - 6912
	m.G0 = b
	if 33030144 <= uint32(b+4848) {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ej-(b+4848)) < 131073 {
		goto I
	}
	Fn935(m, b+4848)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
I:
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
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bb = base.I32_wrap_i64(bZ)
	switch bb {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 33:
		goto aB
	case 67:
		goto J
	default:
	}
	if bb == 195 {
		goto J
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4665051914793123840
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = b3
	eq = Fn2624(m, b+3488, 2584, 9)
	a = m.M
	if eq != 0 {
		goto aC
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iV
	er = Fn2624(m, b+3472, 67960, 7)
	a = m.M
	if er == 0 {
		goto aD
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4607182418800017408
K:
	oh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = oi
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ah
	oj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	ol = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = om
	Fn1713(m, b+6896, b+1104, b+1088, b+1072)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l9))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oq
	aL = 0
	hj = Fn2624(m, b+1056, aL, aL)
	a = m.M
	if hj == aL {
		goto aF
	}
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = df
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = dg
	or = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	Fn356(m, b+4768, b, b+1040, b+1024)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if aM < 6 {
		goto m
	}
	rj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rj) == 0) != 0 {
		goto m
	}
	if aM|128 == 195 {
		goto m
	}
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = dh
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ou
	di = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
	Fn1158(m, b+4752, b+1008, b+992)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
aG:
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = dj
	dk = 4679429128837922816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dj
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oy
	Fn1199(m, b+4784, b+976, b+960)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
aH:
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	s = aN + l2
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(s)+144)))
	rk = *(*float64)(unsafe.Add(a, uint32(s)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = rk
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ai
	d9 = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dl
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = oF
	Fn1713(m, b+4240, b+944, b+928, b+912)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if 1 < uint64(dm+-1) {
		goto aI
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto L
	}
M:
	dv = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if dv != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
N:
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qy
aK:
	iO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iO == 0 {
		goto aL
	}
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dW
	dX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	qz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qA
	aT = b + 16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU < 6 {
		goto O
	}
	if aU&2147483519 == 67 {
		goto O
	}
	ry = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.B2i32(aU != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ry) != 0) != 0 {
		aV = aT
		goto aM
	}
O:
	aV = b
aM:
	qB = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qC
c:
	m.G0 = b + 6912
	return
a:
	return
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4642648265865560064
	goto b
aB:
	iP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iQ
	el = 0
	em = m.G0
	d = em - 48
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, _consts[59]))
	qD = *(*float64)(unsafe.Add(a, uint32(b+3504)))
	an = bc + base.I32_trunc_sat_f64_u(qD)
	en = *(*int32)(unsafe.Add(a, uint32(an)))
	if en == el {
		goto aN
	}
	eo = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if eo != 0 {
		goto aO
	}
aN:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = b0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b0
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b2
	iR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iR
	bd = base.I32_wrap_i64(b2)
	if bd == 33 {
		goto aP
	}
	if bd != 6 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4665034322607079424
P:
	m.G0 = d + 48
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4679407688361181184
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4665034322607079424
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4657900691166068736
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4679406588849553408
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4658340495817179136
	goto b
aO:
	ep = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bc+ep)))
	if A == 0 {
		b1 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = b1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = b1
		goto g
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
		goto g
	}
	if A&4398046511104 != 0 {
		Fn2513(m, d+32, A)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto g
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4665051914793123840
	goto P
aP:
	iS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iT
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	qE = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(qE))
	goto P
Q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if be|128 != 195 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, _consts[59]))
	qG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	ap = bf + base.I32_trunc_sat_f64_u(qG)
	es = *(*int32)(unsafe.Add(a, uint32(ap)))
	if es != 6 {
		goto d
	}
	if be != 195 {
		goto aR
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	bg = et
aS:
	switch bg&65535 + -98 {
	case 0:
		goto aT
	default:
	case 12:
		goto aU
	case 13:
		goto aV
	case 17:
		goto aW
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	jU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jV
	at = 0
	e4 = Fn2624(m, b+2976, at, at)
	a = m.M
	if e4 == at {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4679429128837922816
aY:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l2)
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	bn = W + l2
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+144)))
	qT = *(*float64)(unsafe.Add(a, uint32(bn)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j7
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cm
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ka
	Fn1713(m, b+3952, b+2896, b+2880, b+2864)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(cn+-1) {
		goto aZ
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) == 1 {
		goto R
	}
S:
	ll = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lm
	Fn352(m, b+4464, l2, b+2416)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if av == 33 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	fL = base.B2i32(av == 6)
	if av == 6 {
		goto a1
	}
	d3 = float64(0)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d3
	if fL == 0 {
		goto T
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = lo
	Fn1538(m, b+3856, b+2400)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if 1 < uint64(cs+-1) {
		goto a3
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto U
	}
V:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = nk
	Fn1724(m, b+6896, b+2304, b+2288)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nm
a4:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = no
a5:
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = nq
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[64]))
	aH = gy
	K = db
W:
	nr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ns
	Fn1722(m, l8, b+2176)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nu
	Fn2643(m, b+6896, b+2160, 4384, 1078208)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aZ
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nv
	if 1 < uint64(aZ+-1) {
		goto a6
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		L = K
		goto h
	}
X:
	ny = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nz
	Fn2643(m, b+6896, b+2128, 4392, 1078280)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a1
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l8))) = a1
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dc
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a0
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dd
	rc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_add(rc, float64(1))
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dc
	Fn356(m, b+4656, b, b+2112, b+2096)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if nE != 1 {
		goto Y
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if nF != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	rd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	re = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(rd, re)
a7:
	if aH&1 == 0 {
		gG = 0
		gH = Fn2512(m, gG, 6)
		a = m.M
		gI = *(*int32)(unsafe.Add(a, _consts[59]))
		bG = gH + gI
		*(*int32)(unsafe.Add(a, uint32(bG)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(bG))) = gz + 28
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nN
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = y
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = y
	nQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nX
	Fn359(m, b+4640, b+2048, l2, b+2032, b+2016, b+2000, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if K&4294967167 != 67 {
		goto a8
	}
	if de&4294967167 != 67 {
		goto n
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = n1
	Fn2618(m, b+4624, b+1888, b+1872)
	a = m.M
Z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ag
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n8
	bH = 1
	if ag&-129 != 67 {
		aH = bH
		K = ag
		goto W
	}
	rh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	q = base.I32_trunc_sat_f64_u(rh)
	gL = *(*int32)(unsafe.Add(a, _consts[65]))
	if gL != q {
		goto a9
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = gM
a9:
	gN = *(*int32)(unsafe.Add(a, _consts[67]))
	if gN != q {
		goto ba
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = gO
ba:
	gP = *(*int32)(unsafe.Add(a, _consts[69]))
	if gP != q {
		goto bb
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = gQ
bb:
	gR = *(*int32)(unsafe.Add(a, _consts[71]))
	if gR != q {
		goto bc
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = gS
bc:
	gT = *(*int32)(unsafe.Add(a, _consts[73]))
	if gT != q {
		goto bd
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = gU
bd:
	gV = *(*int32)(unsafe.Add(a, _consts[75]))
	if gV != q {
		goto be
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = gW
be:
	gX = *(*int32)(unsafe.Add(a, _consts[77]))
	if gX != q {
		goto bf
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = gY
bf:
	gZ = *(*int32)(unsafe.Add(a, _consts[79]))
	if gZ != q {
		goto bg
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = g0
bg:
	aH = bH
	K = ag
	goto W
aD:
	qF = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = base.I32_trunc_sat_f64_u(qF)
	b5 = bZ & 4294967295
	if b5 != 7 {
		goto Q
	}
	if ao != 0 {
		goto Q
	}
	goto aE
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4607182418800017408
	goto K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4607182418800017408
	goto K
aR:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	bg = eu
	goto aS
aT:
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = cg
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jT
	ch = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cg
	e3 = Fn2625(m, b+3008, b+2992)
	a = m.M
	if e3 != 0 {
		goto o
	}
	goto d
aV:
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ca
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = i1
	cb = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ca
	ex = Fn2625(m, b+3456, b+3440)
	a = m.M
	if ex == 0 {
		goto d
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = i3
	Fn2643(m, b+6896, b+3424, 68240, 1077056)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aW
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i4
	a5 = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	F = bf + l2
	a6 = *(*float64)(unsafe.Add(a, uint32(F)+56))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = a6
	dY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if aW != 1 {
		goto bh
	}
	if T != 1 {
		goto j
	}
	if base.F64_eq(dY, a6) != 0 {
		goto i
	}
j:
	qH = *(*float64)(unsafe.Add(a, uint32(F)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a5
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = cc
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jb
	N = b + 3376
	G = b + 3360
	eA = m.G0
	l = eA - 32
	m.G0 = l
	cd = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if cd != 1 {
		goto bi
	}
	jc = *(*int64)(unsafe.Add(a, uint32(G)+8))
	qI = *(*float64)(unsafe.Add(a, uint32(N)))
	qJ = *(*float64)(unsafe.Add(a, uint32(G)))
	U = base.B2i32(jc == 1) & base.F64_eq(qI, qJ)
p:
	m.G0 = l + 32
	if U != 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	qM = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = qM
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ce
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ce
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jj
	O = b + 3344
	H = b + 3328
	eC = m.G0
	n = eC - 32
	m.G0 = n
	cf = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if cf != 1 {
		goto bj
	}
	jk = *(*int64)(unsafe.Add(a, uint32(H)+8))
	qN = *(*float64)(unsafe.Add(a, uint32(O)))
	qO = *(*float64)(unsafe.Add(a, uint32(H)))
	V = base.B2i32(jk == 1) & base.F64_eq(qN, qO)
q:
	m.G0 = n + 32
	if V == 0 {
		goto d
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jq
	Fn2643(m, b+4784, b+3312, 68256, 1077128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jr
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aX
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aX&-129 != 67 {
		goto aa
	}
	o = base.I32_trunc_sat_f64_u(dZ)
	eF = *(*int32)(unsafe.Add(a, _consts[65]))
	if eF != o {
		goto bk
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = eG
bk:
	eH = *(*int32)(unsafe.Add(a, _consts[67]))
	if eH != o {
		goto bl
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = eI
bl:
	eJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if eJ != o {
		goto bm
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = eK
bm:
	eL = *(*int32)(unsafe.Add(a, _consts[71]))
	if eL != o {
		goto bn
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = eM
bn:
	eN = *(*int32)(unsafe.Add(a, _consts[73]))
	if eN != o {
		goto bo
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = eO
bo:
	eP = *(*int32)(unsafe.Add(a, _consts[75]))
	if eP != o {
		goto bp
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = eQ
bp:
	eR = *(*int32)(unsafe.Add(a, _consts[77]))
	if eR != o {
		goto bq
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = eS
bq:
	eT = *(*int32)(unsafe.Add(a, _consts[79]))
	if eT != o {
		goto aa
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = eU
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dZ
	js = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jt
	Fn2643(m, b+4752, b+3296, 68272, 1077200)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jx
	Fn1713(m, b+4736, b+3280, b+3264, b+3248)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[64]))
	eZ = Fn2512(m, eX, 6)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[59]))
	bm = eZ + e0
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY + 28
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = u
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jJ
	Fn359(m, b+4704, b+3232, l2, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 0 {
		goto br
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jN
	aq = b + 3104
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar < 6 {
		goto ab
	}
	if ar&2147483519 == 67 {
		goto ab
	}
	qR = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.B2i32(ar != 7)|base.B2i32(base.I32_trunc_sat_f64_u(qR) != 0) != 0 {
		as = aq
		goto bs
	}
ab:
	as = b + 3088
bs:
	jO = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jP
	goto c
aW:
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = b8
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iZ
	b9 = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b8
	ew = Fn2625(m, b+3040, b+3024)
	a = m.M
	if ew == 0 {
		goto d
	}
	goto o
aU:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = b6
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iX
	b7 = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b6
	ev = Fn2625(m, b+3072, b+3056)
	a = m.M
	if ev != 0 {
		goto o
	}
	goto d
bh:
	bh = base.I32_wrap_i64(aW)
	if bh&-129 != 67 {
		goto bt
	}
	if T&127 == 67 {
		goto bu
	}
bt:
	if bh != T {
		goto j
	}
	if base.I32_trunc_sat_f64_u(dY) != base.I32_trunc_sat_f64_u(a6) {
		goto j
	}
	goto i
bu:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = i8
	ez = Fn2625(m, b+3408, b+3392)
	a = m.M
	if ez != 0 {
		goto i
	}
	goto j
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bj = base.I32_wrap_i64(cd)
	if bj&-129 != 67 {
		goto bv
	}
	if bi&-129 == 67 {
		jd = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = jd
		je = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l))) = jf
		jg = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = jg
		eB = Fn2625(m, l+16, l)
		a = m.M
		U = eB
		goto p
	}
bv:
	if bj != bi {
		U = 0
		goto p
	}
	qK = *(*float64)(unsafe.Add(a, uint32(N)))
	qL = *(*float64)(unsafe.Add(a, uint32(G)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(qK) == base.I32_trunc_sat_f64_u(qL))
	goto p
bj:
	bk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bl = base.I32_wrap_i64(cf)
	if bl&-129 != 67 {
		goto bw
	}
	if bk&-129 == 67 {
		jl = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(n))) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = jo
		eD = Fn2625(m, n+16, n)
		a = m.M
		V = eD
		goto q
	}
bw:
	if bl != bk {
		V = 0
		goto q
	}
	qP = *(*float64)(unsafe.Add(a, uint32(O)))
	qQ = *(*float64)(unsafe.Add(a, uint32(H)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(qP) == base.I32_trunc_sat_f64_u(qQ))
	goto q
br:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jR
	goto c
aX:
	au = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if au < 6 {
		goto r
	}
	qS = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(au == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qS) == 0) != 0 {
		goto r
	}
	if au|128 == 195 {
		goto r
	}
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ci
	cj = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = cj
	jW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jW
	Fn1158(m, b+6896, b+2960, b+2944)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jZ
bx:
	ck = 4679431877616992256
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cl
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cl
	Fn1199(m, b+6896, b+2928, b+2912)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = j5
	goto aY
r:
	j0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j1
	goto bx
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a9
	hh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hh == 0 {
		goto by
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oc
	aI = b + 1136
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ < 6 {
		goto ac
	}
	if aJ&2147483519 == 67 {
		goto ac
	}
	ri = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(aJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ri) != 0) != 0 {
		aK = aI
		goto bz
	}
ac:
	aK = b + 1120
bz:
	od = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oe
	goto c
h:
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if L&-129 != 67 {
		a2 = L
		a9 = a8
		goto s
	}
	r = base.I32_trunc_sat_f64_u(a8)
	g1 = *(*int32)(unsafe.Add(a, _consts[65]))
	if g1 != r {
		goto bA
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = g2
bA:
	g3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if g3 != r {
		goto bB
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = g4
bB:
	g5 = *(*int32)(unsafe.Add(a, _consts[69]))
	if g5 != r {
		goto bC
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = g6
bC:
	g7 = *(*int32)(unsafe.Add(a, _consts[71]))
	if g7 != r {
		goto bD
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = g8
bD:
	g9 = *(*int32)(unsafe.Add(a, _consts[73]))
	if g9 != r {
		goto bE
	}
	ha = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ha
bE:
	hb = *(*int32)(unsafe.Add(a, _consts[75]))
	if hb != r {
		goto bF
	}
	hc = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = hc
bF:
	hd = *(*int32)(unsafe.Add(a, _consts[77]))
	if hd != r {
		goto bG
	}
	he = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = he
bG:
	hf = *(*int32)(unsafe.Add(a, _consts[79]))
	if hf != r {
		goto bH
	}
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = hg
bH:
	a2 = L
	a9 = a8
	goto s
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
	X = W + ao
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = base.I32_wrap_i64(b5)
	fb = base.B2i32(Y != 72)
	R = 1
	bo = e9
	E = float64(0)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1
	if Y != 72 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(fc)
bK:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if kh != 1 {
		goto bL
	}
	qU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.F64_lt(E, qU) != 0 {
		goto ad
	}
	L = R
	goto h
aZ:
	if cn == 0 {
		goto S
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kc
	e8 = Fn2518(m, b+2848)
	a = m.M
	if e8 == 0 {
		goto S
	}
	goto R
bJ:
	kd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ke
	Fn1721(m, b+6896, b+2832)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kg
	goto bK
ad:
	if Y != 72 {
		goto bM
	}
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	z = base.I32_trunc_sat_f64_u(E)
bN:
	if 2147483646 < uint32(z) {
		goto af
	}
	if base.F64_ne(E, base.F64_convert_i32_u(z)) != 0 {
		goto af
	}
	fg = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fg) <= uint32(z) {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(fh) <= uint32(z) {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = *(*int64)(unsafe.Add(a, uint32(W+fi+z<<3)))
	if B == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(B) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = B
u:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cp
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kC
	if base.I32_wrap_i64(cp) != 0 {
		goto bP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(ao)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cq
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kD
	Fn1614(m, b+4704, b+2688, z)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bP:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kF
v:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kN
	Fn356(m, b+4688, b, b+2672, b+2656)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if kO != 1 {
		goto ag
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if kP != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	qV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	qW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(qV, qW)
bQ:
	if bo&1 == 0 {
		fp = 0
		fq = Fn2512(m, fp, 6)
		a = m.M
		fr = *(*int32)(unsafe.Add(a, _consts[59]))
		bq = fq + fr
		*(*int32)(unsafe.Add(a, uint32(bq)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(bq))) = fa + 28
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kV
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = v
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = v
	kY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k5
	Fn359(m, b+4672, b+2608, l2, b+2592, b+2576, b+2560, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if R&4294967167 != 67 {
		goto bR
	}
	if cr&4294967167 != 67 {
		goto w
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k9
	Fn2618(m, b+6896, b+2448, b+2432)
	a = m.M
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lb
ah:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aY
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = li
	if aY&-129 != 67 {
		goto ai
	}
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	p = base.I32_trunc_sat_f64_u(qZ)
	fu = *(*int32)(unsafe.Add(a, _consts[65]))
	if fu != p {
		goto bS
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = fv
bS:
	fw = *(*int32)(unsafe.Add(a, _consts[67]))
	if fw != p {
		goto bT
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = fx
bT:
	fy = *(*int32)(unsafe.Add(a, _consts[69]))
	if fy != p {
		goto bU
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = fz
bU:
	fA = *(*int32)(unsafe.Add(a, _consts[71]))
	if fA != p {
		goto bV
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = fB
bV:
	fC = *(*int32)(unsafe.Add(a, _consts[73]))
	if fC != p {
		goto bW
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = fD
bW:
	fE = *(*int32)(unsafe.Add(a, _consts[75]))
	if fE != p {
		goto bX
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = fF
bX:
	fG = *(*int32)(unsafe.Add(a, _consts[77]))
	if fG != p {
		goto bY
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = fH
bY:
	fI = *(*int32)(unsafe.Add(a, _consts[79]))
	if fI != p {
		goto ai
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = fJ
ai:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lk
	q0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	d2 = base.F64_add(q0, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d2
	R = aY
	bo = 1
	E = d2
	goto bI
bL:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kl
	fe = Fn2637(m, b+2816, b+2800)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != -1 {
		L = R
		goto h
	}
	goto ad
t:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = co
	goto u
bM:
	if Y&-129 != 67 {
		goto bZ
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kt
	Fn1117(m, b+6896, b+2752, b+2736)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kv
	goto v
ae:
	if base.F64_gt(E, float64(0)) != 0 {
		goto b0
	}
	bp = 0
b1:
	z = bp
	goto bN
b0:
	bp = -1
	goto b1
af:
	km = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kp
	Fn1714(m, b+4736, b+2720, b+2704)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto v
bO:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto u
bZ:
	kw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kz
	Fn1714(m, b+6896, b+2784, b+2768)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kB
	goto v
ag:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kT
	Fn1532(m, b+4832, b+2640, b+2624)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bQ
w:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lf
	Fn1035(m, b+6896, b+2480, b+2464)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lh
	goto ah
bR:
	if R != 1 {
		goto w
	}
	if cr != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	qX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	qY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(qX, qY)
	goto ah
b2:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = m9
	Fn2643(m, b+6896, b+2240, 67040, 1466720)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	rb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rb
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = da
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ne
	Fn1713(m, b+6896, b+2224, b+2208, b+2192)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ng
	goto a5
T:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lF
	fU = Fn2624(m, b+1856, 7576, 6)
	a = m.M
	if fU != 0 {
		goto b3
	}
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	a2 = 1
	a9 = q3
	goto s
a0:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ly
	I = b + 3872
	fP = 0
	fQ = m.G0
	e = fQ - 48
	m.G0 = e
	br = *(*int32)(unsafe.Add(a, _consts[59]))
	q1 = *(*float64)(unsafe.Add(a, uint32(b+2272)))
	aw = br + base.I32_trunc_sat_f64_u(q1)
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if fR == fP {
		goto b4
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if fS != 0 {
		goto b5
	}
b4:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cx
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cx
k:
	cz = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cz
	lz = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lz
	bs = base.I32_wrap_i64(cz)
	if bs == 33 {
		goto b6
	}
	if bs != 6 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665034322607079424
aj:
	m.G0 = e + 48
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lD
	bt = Fn2624(m, b+2256, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_s(bt)
	if bt != 0 {
		goto b2
	}
	goto T
a1:
	d3 = float64(1)
	goto a2
U:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ct
	Fn2643(m, b+4688, b+2368, 67040, 1078136)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cv
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lu
	Fn1713(m, b+6896, b+2352, b+2336, b+2320)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lw
	goto a4
a3:
	if cs == 0 {
		goto V
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lq
	fM = Fn2518(m, b+2384)
	a = m.M
	if fM == 0 {
		goto V
	}
	goto U
b5:
	fT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	C = *(*int64)(unsafe.Add(a, uint32(br+fT)))
	if C == 0 {
		cy = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cy
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cy
		goto k
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = C
		goto k
	}
	if C&4398046511104 != 0 {
		Fn2513(m, e+32, C)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto k
b7:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665051914793123840
	goto aj
b6:
	lA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = lB
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	q2 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q2))
	goto aj
b3:
	lG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lH
	Fn2643(m, b+6896, b+1840, 31232, 1078352)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cA
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lI
	bu = base.I32_wrap_i64(cA)
	if bu != 33 {
		goto b8
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lK
	J = b + 3808
	fW = 0
	fX = m.G0
	f = fX - 48
	m.G0 = f
	bv = *(*int32)(unsafe.Add(a, _consts[59]))
	q4 = *(*float64)(unsafe.Add(a, uint32(b+1824)))
	ax = bv + base.I32_trunc_sat_f64_u(q4)
	fY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fY == fW {
		goto b9
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if fZ != 0 {
		goto ca
	}
b9:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cB
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cB
l:
	cD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cD
	lL = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lL
	bw = base.I32_wrap_i64(cD)
	if bw == 33 {
		goto cb
	}
	if bw != 6 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
ak:
	m.G0 = f + 48
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lP
	f1 = Fn2624(m, b+1808, 7560, 8)
	a = m.M
	a7 = base.F64_convert_i32_s(f1)
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a7
	if base.F64_eq(a7, float64(0)) != 0 {
		goto ce
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lR
	Fn357(m, b+4704, l2, b+1312)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[64]))
	f5 = Fn2512(m, f3, 6)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, _consts[59]))
	bx = f5 + f6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4 + 28
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = w
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = md
	Fn359(m, b+4688, b+1296, l2, b+1280, b+1264, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f8 == 0 {
		goto cf
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mh
	ay = b + 1168
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto al
	}
	if az&2147483519 == 67 {
		goto al
	}
	q6 = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q6) != 0) != 0 {
		aA = ay
		goto cg
	}
al:
	aA = b + 1152
cg:
	mi = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	goto c
b8:
	if bu == 6 {
		goto ch
	}
	d6 = float64(0)
ci:
	a7 = d6
	goto cd
ca:
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	D = *(*int64)(unsafe.Add(a, uint32(bv+f0)))
	if D == 0 {
		cC = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cC
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cC
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
		goto l
	}
	if D&4398046511104 != 0 {
		Fn2513(m, f+32, D)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
cc:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto ak
cb:
	lM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lN
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	q5 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q5))
	goto ak
ch:
	d6 = float64(1)
	goto ci
ce:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	bz = 72
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[100]))))
	aB = by * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[102])))
	if uint32(f9) <= uint32(Z) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101]))) = Z + bA
	ga = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(Z)>>4)))) = uint8(bz)
	P = Z
ck:
	aa = W + P
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	mm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mn
	bB = b + 1792
	j = *(*float64)(unsafe.Add(a, uint32(bB)))
	cE = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto x
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cl
	}
	cG = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cG) {
		goto cm
	}
	cH = cG
cn:
	af = cH
am:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[59]))
	bF = gf + P
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if af == 0 {
		goto co
	}
	cJ = af
cp:
	*(*int64)(unsafe.Add(a, uint32(bF+ge)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(P)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = x
	mo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cK
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mo
	Fn1097(m, l6, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ms
	gh = Fn2624(m, b+1712, 68672, 15)
	a = m.M
	if gh == 0 {
		goto cq
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mu
	Fn1517(m, b+6896, b+1696)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cM
	cN = 4679458815651872768
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cN
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cL
	Fn1100(m, b+6896, b+1680, b+1664)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cP
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mv
	aD = base.I32_wrap_i64(cP)
	if aD < 6 {
		goto y
	}
	q7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q7) == 0) != 0 {
		goto y
	}
	if aD|128 == 195 {
		goto y
	}
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cQ
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mx
	cR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cQ
	Fn1158(m, b+4688, b+1648, b+1632)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
cr:
	cS = 4679457166384431104
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cT
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mB
	Fn1199(m, b+6896, b+1616, b+1600)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cU
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mC
	aE = base.I32_wrap_i64(cU)
	if aE < 6 {
		goto z
	}
	q8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q8) == 0) != 0 {
		goto z
	}
	if aE|128 == 195 {
		goto z
	}
	cV = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cW
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cW
	Fn1158(m, b+6896, b+1584, b+1568)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mG
cs:
	cX = 4679459365407686656
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cX
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cY
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cY
	Fn1199(m, b+6896, b+1552, b+1536)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mM
ct:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if aF < 6 {
		goto A
	}
	q9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q9) == 0) != 0 {
		goto A
	}
	if aF|128 == 195 {
		goto A
	}
	cZ = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c0
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c0
	Fn1158(m, b+6896, b+1520, b+1504)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mS
cu:
	c1 = 4679451668826292224
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c2
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mW
	Fn1199(m, b+6896, b+1488, b+1472)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c3
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mX
	aG = base.I32_wrap_i64(c3)
	if aG < 6 {
		goto B
	}
	ra = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ra) == 0) != 0 {
		goto B
	}
	if aG|128 == 195 {
		goto B
	}
	c4 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c4
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c5
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c5
	Fn1158(m, b+6896, b+1456, b+1440)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m1
cv:
	c6 = 4679459915163500544
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c6
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c7
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c7
	Fn1199(m, b+6896, b+1424, b+1408)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c9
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
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	Fn1015(m, b+3568, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = m7
	Fn2530(m, b+1328)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ml
	goto c
cj:
	gb = Fn2534(m, bA, bz)
	a = m.M
	P = gb
	goto ck
x:
	af = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto am
cl:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto x
	}
cw:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cx:
	af = base.I64_extend_i32_u(bE) | -2212217395085312
	goto am
cm:
	cH = 9221120237041090560
	goto cn
an:
	gc = 0
	bC = Fn2512(m, gc, 4)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = bC + gd
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(j, float64(0))
	if uint64(cI) < 4294967296 {
		goto cy
	}
	bD = 2
cz:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bD
	bE = bC
	goto cx
cy:
	bD = 1
	goto cz
co:
	cJ = -2243003720663040
	goto cp
cq:
	mN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mO
	goto ct
y:
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mz
	goto cr
z:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mI
	goto cs
A:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mU
	goto cu
B:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m3
	goto cv
a6:
	if aZ == 0 {
		goto X
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nx
	gC = Fn2518(m, b+2144)
	a = m.M
	if gC != 0 {
		L = K
		goto h
	}
	goto X
Y:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nJ
	Fn1532(m, b+6896, b+2080, b+2064)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nL
	goto a7
n:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n5
	Fn1035(m, b+6896, b+1920, b+1904)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = n7
	goto Z
a8:
	if K != 1 {
		goto n
	}
	if de != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	rf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	rg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_add(rf, rg)
	goto Z
by:
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = og
	goto c
aF:
	oz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = oA
	goto aH
m:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ow
	goto aG
L:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if S&-129 == 67 {
		goto cA
	}
	if S != 0 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 0
ao:
	oS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oV
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[64]))
	bL = Fn2512(m, bJ, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[59]))
	bM = bL + hY
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM))) = bK + 29
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(bL)
	hZ = 0
	h0 = Fn2512(m, hZ, 6)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, _consts[59]))
	bN = h0 + h1
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK + 28
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = i
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o5
	Fn359(m, b+4736, b+768, l2, b+752, b+736, b+720, b+704, b+688, b+672, b+656)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto aK
aI:
	if dm == 0 {
		goto M
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oH
	ho = Fn2518(m, b+896)
	a = m.M
	if ho == 0 {
		goto M
	}
	goto L
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ba
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	rl = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = rl
	do = 4679439024442572800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = dn
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dp
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oJ
	Fn1725(m, b+4640, b+880, b+864, b+848)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if aO < 6 {
		goto C
	}
	rm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if base.B2i32(aO == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rm) == 0) != 0 {
		goto C
	}
	if aO|128 == 195 {
		goto C
	}
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dq
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oL
	dr = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dq
	Fn1158(m, b+4624, b+832, b+816)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
cC:
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ds
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oP
	dt = 4674743010280341504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ds
	Fn1199(m, l7, b+800, b+784)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = oR
	goto ao
cA:
	g = base.I32_trunc_sat_f64_u(ba)
	hp = *(*int32)(unsafe.Add(a, _consts[65]))
	if hp != g {
		goto cD
	}
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = hq
cD:
	hr = *(*int32)(unsafe.Add(a, _consts[67]))
	if hr != g {
		goto cE
	}
	hs = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = hs
cE:
	ht = *(*int32)(unsafe.Add(a, _consts[69]))
	if ht != g {
		goto cF
	}
	hu = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = hu
cF:
	hv = *(*int32)(unsafe.Add(a, _consts[71]))
	if hv != g {
		goto cG
	}
	hw = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = hw
cG:
	hx = *(*int32)(unsafe.Add(a, _consts[73]))
	if hx != g {
		goto cH
	}
	hy = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = hy
cH:
	hz = *(*int32)(unsafe.Add(a, _consts[75]))
	if hz != g {
		goto cI
	}
	hA = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = hA
cI:
	hB = *(*int32)(unsafe.Add(a, _consts[77]))
	if hB != g {
		goto cJ
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = hC
cJ:
	hD = *(*int32)(unsafe.Add(a, _consts[79]))
	if hD != g {
		goto cK
	}
	hE = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = hE
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4607182418800017408
	hF = *(*int32)(unsafe.Add(a, _consts[65]))
	if hF != g {
		goto cL
	}
	hG = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = hG
cL:
	hH = *(*int32)(unsafe.Add(a, _consts[67]))
	if hH != g {
		goto cM
	}
	hI = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = hI
cM:
	hJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if hJ != g {
		goto cN
	}
	hK = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = hK
cN:
	hL = *(*int32)(unsafe.Add(a, _consts[71]))
	if hL != g {
		goto cO
	}
	hM = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = hM
cO:
	hN = *(*int32)(unsafe.Add(a, _consts[73]))
	if hN != g {
		goto cP
	}
	hO = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = hO
cP:
	hP = *(*int32)(unsafe.Add(a, _consts[75]))
	if hP != g {
		goto cQ
	}
	hQ = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = hQ
cQ:
	hR = *(*int32)(unsafe.Add(a, _consts[77]))
	if hR != g {
		goto cR
	}
	hS = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = hS
cR:
	hT = *(*int32)(unsafe.Add(a, _consts[79]))
	if hT != g {
		goto cS
	}
	hU = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = hU
cS:
	goto ap
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	bI = base.B2i32(S != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(bI)
	if bI != 0 {
		goto ap
	}
	goto ao
C:
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = oN
	goto cC
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 2
	rn = *(*float64)(unsafe.Add(a, uint32(l9)))
	bO = base.B2i32(dv != 7) | base.B2i32(base.I32_trunc_sat_f64_u(rn) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(bO)
	if bO != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d9
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	ro = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ro
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o8
	Fn1713(m, b+4656, b+640, b+624, b+608)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if 1 < uint64(dx+-1) {
		goto cT
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto aq
	}
D:
	iA = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if iA != 72 {
		goto cU
	}
	rw = *(*float64)(unsafe.Add(a, uint32(l6)))
	iB = *(*int32)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(rw))+12))
	if iB == 0 {
		goto cV
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qa
	Fn2643(m, b+6896, b+128, 68512, 1077992)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	qb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qe
	Fn1713(m, b+4624, b+112, b+96, b+80)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
cW:
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ql
cX:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qw
	goto N
aq:
	pb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pg
	Fn2643(m, b+4608, b+576, 68296, 1077704)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if dy == 0 {
		goto f
	}
	if dy != 7 {
		goto cY
	}
	rp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(rp) == 0 {
		goto f
	}
cY:
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(dz+-1) {
		goto cZ
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l5)))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) == 1 {
		goto ar
	}
e:
	pt = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pu
	Fn2643(m, b+4576, b+480, 68296, 1077920)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if aP < 6 {
		goto E
	}
	rq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if base.B2i32(aP == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rq) == 0) != 0 {
		goto E
	}
	if aP|128 == 195 {
		goto E
	}
	dC = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dD
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	Fn1158(m, b+6896, b+464, b+448)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = py
c0:
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = dE
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dE
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pC
	Fn1199(m, b+4544, b+432, b+416)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	rr = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rr
	dG = 4679439024442572800
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = dH
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dI
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pF
	Fn1725(m, b+4512, b+400, b+384, b+368)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if aQ < 6 {
		goto F
	}
	rs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.B2i32(aQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(rs) == 0) != 0 {
		goto F
	}
	if aQ|128 == 195 {
		goto F
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dJ
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pH
	dK = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dJ
	Fn1158(m, b+4496, b+352, b+336)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
c1:
	dL = 4674743010280341504
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dL
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dM
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	Fn1199(m, b+6896, b+320, b+304)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dN
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if pN != 1 {
		goto G
	}
	if dN != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.F64_add(rt, ru)
c2:
	am = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if ak&-129 != 67 {
		goto c3
	}
	t = base.I32_trunc_sat_f64_u(am)
	ii = *(*int32)(unsafe.Add(a, _consts[65]))
	if ii != t {
		goto c4
	}
	ij = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = ij
c4:
	ik = *(*int32)(unsafe.Add(a, _consts[67]))
	if ik != t {
		goto c5
	}
	il = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = il
c5:
	im = *(*int32)(unsafe.Add(a, _consts[69]))
	if im != t {
		goto c6
	}
	in = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = in
c6:
	io = *(*int32)(unsafe.Add(a, _consts[71]))
	if io != t {
		goto c7
	}
	ip = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = ip
c7:
	iq = *(*int32)(unsafe.Add(a, _consts[73]))
	if iq != t {
		goto c8
	}
	ir = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ir
c8:
	is = *(*int32)(unsafe.Add(a, _consts[75]))
	if is != t {
		goto c9
	}
	it = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = it
c9:
	iu = *(*int32)(unsafe.Add(a, _consts[77]))
	if iu != t {
		goto da
	}
	iv = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = iv
da:
	iw = *(*int32)(unsafe.Add(a, _consts[79]))
	if iw != t {
		goto db
	}
	ix = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = ix
db:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = am
as:
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pY
	Fn1532(m, b+6896, b+256, b+240)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = p0
dc:
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p4
	Fn354(m, l9, l2, b+224, b+208)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = p6
	goto D
cT:
	if dx == 0 {
		goto D
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pa
	h4 = Fn2518(m, b+592)
	a = m.M
	if h4 == 0 {
		goto D
	}
	goto aq
G:
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pR
	Fn1532(m, b+6896, b+288, b+272)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pT
	goto c2
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 0
	goto G
ar:
	pj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pk
	Fn2643(m, b+4592, b+544, 68296, 1077776)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = po
	Fn2643(m, b+4560, b+528, 68296, 1077848)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if dB != 1 {
		goto dd
	}
	if dA != 1 {
		goto e
	}
	if base.F64_ne(eg, eh) != 0 {
		goto e
	}
	goto f
cZ:
	if dz == 0 {
		goto e
	}
	ph = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pi
	h6 = Fn2518(m, b+560)
	a = m.M
	if h6 == 0 {
		goto e
	}
	goto ar
dd:
	bP = base.I32_wrap_i64(dA)
	bQ = base.I32_wrap_i64(dB)
	if bQ&-129 != 67 {
		goto de
	}
	if bP&-129 == 67 {
		goto df
	}
de:
	if bQ != bP {
		goto e
	}
	if base.I32_trunc_sat_f64_u(eg) != base.I32_trunc_sat_f64_u(eh) {
		goto e
	}
	goto f
df:
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ps
	h9 = Fn2625(m, b+512, b+496)
	a = m.M
	if h9 == 0 {
		goto e
	}
	goto f
E:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = pA
	goto c0
F:
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pJ
	goto c1
c3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ak
	if ak != 1 {
		goto as
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if pU != 1 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 1
	rv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_add(am, rv)
	goto dc
cU:
	qm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qp
	Fn2643(m, b+6896, b+192, 68512, 1466648)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	rx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rx
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dV
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qu
	Fn1713(m, b+4640, b+176, b+160, b+144)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto cX
cV:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	bS = 72
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[100]))))
	aR = bR * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101])))
	iE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[102])))
	if uint32(iE) <= uint32(ab) {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101]))) = ab + bT
	iF = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(iF+int32(uint32(ab)>>4)))) = uint8(bS)
	Q = ab
dh:
	ac = aN + Q
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	qf = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qg
	bU = b + 64
	k = *(*float64)(unsafe.Add(a, uint32(bU)))
	dO = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	dP = dO + -1
	if 3 < uint64(dP) {
		goto H
	}
	switch base.I32_wrap_i64(dP) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto di
	}
	dQ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dQ) {
		goto dj
	}
	dR = dQ
dk:
	al = dR
at:
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[59]))
	bY = iK + Q
	*(*int32)(unsafe.Add(a, uint32(bY))) = 1
	if al == 0 {
		goto dl
	}
	dT = al
dm:
	*(*int64)(unsafe.Add(a, uint32(bY+iJ)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	dU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(Q)
	qh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	qi = *(*int64)(unsafe.Add(a, uint32(l6)))
	qj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qh
	Fn1167(m, b+4624, b+48, b+32)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto cW
dg:
	iG = Fn2534(m, bT, bS)
	a = m.M
	Q = iG
	goto dh
H:
	al = dO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto at
di:
	if base.F64_ge(k, float64(0)) == 0 {
		goto dn
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto H
	}
dn:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	bX = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
do:
	al = base.I64_extend_i32_u(bX) | -2212217395085312
	goto at
dj:
	dR = 9221120237041090560
	goto dk
au:
	iH = 0
	bV = Fn2512(m, iH, 4)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, _consts[59]))
	aS = bV + iI
	dS = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(k, float64(0))
	if uint64(dS) < 4294967296 {
		goto dp
	}
	bW = 2
dq:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bW
	bX = bV
	goto do
dp:
	bW = 1
	goto dq
dl:
	dT = -2243003720663040
	goto dm
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var er, b, es, et, eu, ev, j, d, aT, ew, ex, A, ey, ez, eA, eB int32
	var S, aU, aV, k, T, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, aW, aX, aY, eR, aZ, a0, a1, eS, eT, eU, eV, eW int32
	var a2, eX, a3, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, a4, a5 int32
	var a6, a7, a8, e9, fa, fb, fc, fd, fe, a9, ba, ff, B, fg, fh, bb int32
	var bc, fi, C, fj, fk, fl, bd, be, fm, D, fn, fo, fp, bf, bg, fq int32
	var E, fr, fs, ft, bh, bi, bj, fu, fv, fw, fx, fy, U, fz, fA, fB int32
	var fC, fD, bk, bl, fE, F, fF, fG, bm, bn, fH, G, V, fI, fJ, fK int32
	var bo, bp, bq, fL, fM, fN, fO, br, bs, bt, fP, fQ, fR, fS, fT, bu int32
	var bv, bw, bx, fU, W, fV, fW, by, fX, fY, fZ, f0, f1, f2, bz, bA int32
	var bB, f3, bC, bD, bE, bF, X, H, f4, f5, f6, f7, z, f8, bG, I int32
	var bH, bI, f9, bJ, ga, bK, bL, gb, gc, gd, J, ge, gf, gg, Y, gh int32
	var gi, bM, gj, gk, gl, gm, Z, gn, gp, bN, gq, gr, bO, bP, aa, K int32
	var gs, gt, gu, l, L, bQ, gv, bR, gw, ab, bS, bT, gx, gy, bU, bV int32
	var gz, bW, gA, ac, bX, bY, gB, bZ, b0, gC, b1, gD, ad, b2, b3, gE int32
	var b4, gF, gG, gH, ae, gI, gJ, b5, gK, gL, gM, gN, gO, gP, gQ, af int32
	var ag, ah, gR int32
	var c, b6, ai, gS, gT, gU, gV, gW, gX, gY, aj, gZ, g0, g1, g2, ak int64
	var g3, g4, g5, g6, g7, n, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, b7, hn, ho, hp, b8, hq, hr, hs, b9, ht, ca int64
	var hu, hv, cb, cc, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, cd, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, i, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ce, ig, ih, cf, cg, ch, al, ii, ci, ij, ik, cj, ck int64
	var il, im, in, io, am, ip, iq, ir, is, it, cl, iu, iv, o, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, an, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, cm, cn, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, co, cp, i7, i8, i9, ja, ao, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, ap, cq, jk, jl, jm, jn, aq, jo, jp, jq int64
	var jr, js, N, jt, ju, jv, cr, jw, jx, jy, jz, jA, jB, ar, jC, jD int64
	var jE, cs, ct, jF, jG, jH, jI, jJ, cu, jK, jL, jM, jN, jO, jP, jQ int64
	var as, jR, jS, jT, jU, jV, at, jW, jX, jY, jZ, j0, j1, j2, cv, cw int64
	var j3, j4, cx, cy, j5, j6, au, j7, cz, j8, j9, ka, kb, kc, kd, O int64
	var ke, kf, kg, av, kh, ki, kj, kk, kl, km, kn, ko, aw, kp, kq, kr int64
	var ks, cA, cB, kt, ku, cC, kv, kw, kx, cD, ky, kz, kA, kB, kC, cE int64
	var cF, cG, kD, kE, cH, kF, kG, kH, cI, kI, kJ, kK, kL, kM, p, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, cJ, cK, k0, k1 int64
	var k2, k3, k4, k5, cL, cM, k6, k7, cN, k8, k9, la, lb, lc, ld, le int64
	var lf, lg, lh, li, lj, lk, ax, ll, lm, ln, lo, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, ay, lz, lA, lB, lC, lD, lE, lF, cO, cP, lG int64
	var lH, lI, cQ, cR, lJ, lK, lL, lM, cS, cT, lN, lO, lP, lQ, lR, lS int64
	var lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, cU, cV, ml, mm, mn, mo, mp, mq, cW, cX, mr, ms, cY, mt int64
	var mu, mv, mw, mx, my, az, mz, mA, mB, mC, cZ, mD, mE, c0, c1, c2 int64
	var c3, c4, P, c5, mF, mG, c6, c7, c8, c9, da, Q, db, mH, mI, dc int64
	var dd, de, df, dg, R, dh, di, mJ, mK, mL, mM, mN, mO, mP, dj, dk int64
	var mQ, dl, dm, mR, mS, mT, mU, dn, do, mV, mW, mX, mY, mZ, m0, m1 int64
	var m2, aA, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng int64
	var dp, nh, ni, nj, nk, nl, nm, dq, aB, nn, no, np, nq, nr, ns, nt int64
	var nu int64
	var nv, e, nw, nx, ny, nz, aC, nA, q, nB, nC, nD, nE, dr, ds, r float64
	var dt, aD, du, s, dv, aE, dw, dx, dy, nF, dz, dA, dB, dC, dD, t float64
	var dE, aF, dF, dG, dH, nG, nH, nI, dI, dJ, aG, dK, dL, dM, dN, dO float64
	var aH, dP, dQ, dR, aI, dS, dT, dU, u, dV, aJ, dW, dX, dY, aK, dZ float64
	var nJ, d0, d1, aL, d2, aM, d3, d4, d5, v, d6, aN, d7, w, d8, aO float64
	var d9, x, ea, aP, eb, nK, nL, ec, nM, ed, ee, y, ef, aQ, eg, eh float64
	var ei, nN, ej, ek, el, nO, nP, nQ, em, nR, nS, nT, nU, en, nV, nW float64
	var aR, f, g, h, nX, nY, nZ, eo, n0, n1, aS, n2, n3, ep, eq, n4 float64
	_, _ = eu, fQ
	er = m.G0
	b = er - 5328
	m.G0 = b
	if 33030144 <= uint32(b+3264) {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(es-(b+3264)) < 131073 {
		goto E
	}
	Fn935(m, b+3264)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if b6 != 7 {
		goto aw
	}
	nv = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(nv) == 0 {
		goto ax
	}
aw:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[64]))
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	d = j + l2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	e = base.F64_convert_i32_u(l2)
	ai = b6
F:
	gS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gT
	Fn2643(m, b+5312, b+2480, 87784, 1353752)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if gU != 1 {
		goto G
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if base.F64_ne(nw, float64(5)) != 0 {
		goto G
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gW
	Fn2643(m, b+3216, b+2464, 87856, 1353824)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gY
	nx = *(*float64)(unsafe.Add(a, uint32(l10)))
	A = base.I32_trunc_sat_f64_u(nx)
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(l10)+8)))
	if aj != 7 {
		goto ay
	}
	if A == 0 {
		goto H
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = gZ
	ny = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = ny
	if aj != 72 {
		goto az
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j+A)))
	aC = base.F64_convert_i32_u(ey)
	ak = 1
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aC
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if g3 != 1 {
		goto I
	}
	if ak != 1 {
		goto I
	}
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_lt(nA, aC) != 0 {
		goto J
	}
H:
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if cE == 0 {
		goto aB
	}
	cF = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cG
	kD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cG
	Fn1170(m, b+5312, b+1392, b+1376, -1554927784)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cH
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kF
	if cH == 1 {
		br = b + 3008
		goto aC
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kH
	Fn1032(m, b+2784, b+1360)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	br = b + 2784
aC:
	w = *(*float64)(unsafe.Add(a, uint32(br)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
aE:
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_s(bt | 32)
	kI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cI
	Fn1562(m, b+5312, b+1344, 32800, b+1328, 1355624, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kM
	p = cE
c:
	fQ = base.B2i32(p != 9)
	if p != 9 {
		goto aF
	}
	kN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kO
	Fn1130(m, b+5312, b+1296)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kQ
aG:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if kV == 1 {
		bu = b + 3216
		goto aH
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kX
	Fn1032(m, b+5312, b+1280)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bu = b + 5312
aH:
	x = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	bx = int32(uint32(bw)>>2) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(bx)
	if bx == 0 {
		goto aK
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if fU != 1 {
		goto K
	}
	nK = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nK, float64(0)) != 0 {
		goto K
	}
	kY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kZ
L:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lk
	Fn478(m, b+5312, b+1168, b+1152, b+1136)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
aK:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ax
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ll
	if 1 < uint64(ax+-1) {
		goto aL
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) == 1 {
		goto M
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ay
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lz
	if 1 < uint64(ay+-1) {
		goto aM
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		goto g
	}
h:
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dp
	n2 = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = n2
	if dp != 1 {
		goto aN
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ni
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	ep = base.F64_add(n3, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = ep
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(gO)
	*(*float64)(unsafe.Add(a, uint32(d)+3656)) = ep
b:
	nl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nm
	Fn2643(m, b+5312, b+32, 87808, 1356416)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dq
	*(*float64)(unsafe.Add(a, uint32(l6))) = eq
	aB = dq & 4294967295
	if aB != 7 {
		ai = aB
		goto F
	}
	if base.I32_trunc_sat_f64_u(eq) != 0 {
		ai = aB
		goto F
	}
ax:
	gQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gQ == 0 {
		goto aP
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nq
	af = b + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag < 6 {
		goto N
	}
	if ag&2147483519 == 67 {
		goto N
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n4) != 0) != 0 {
		ah = af
		goto aQ
	}
N:
	ah = b
aQ:
	nr = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ns
aR:
	m.G0 = b + 5328
	return
a:
	return
aB:
	Fn2532(m, 42, 67560)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = dz
	il = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = im
	Fn477(m, b+3152, b, b+2288)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = io
	Fn2643(m, b+5312, b+2272, 82616, 1353896)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = am
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ip
	if 1 < uint64(am+-1) {
		goto aS
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 4607182418800017408
k:
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if o != 9 {
		goto aT
	}
	iw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ix
	Fn1130(m, b+5312, b+2192)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iz
aU:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if iE == 1 {
		a4 = b + 3216
		goto aV
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iG
	Fn1032(m, b+5312, b+2176)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	a4 = b + 5312
aV:
	t = *(*float64)(unsafe.Add(a, uint32(a4)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	a7 = int32(uint32(a6) >> 2)
	a8 = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u((a7 ^ -1) & a8)
	if a7&a8 != 0 {
		goto P
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iI
	Fn2643(m, b+5312, b+2160, 107744, 1354112)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = an
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iJ
	if 1 < uint64(an+-1) {
		goto aY
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto Q
	}
R:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iN
	Fn2643(m, b+5312, b+2128, 107736, 1354184)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iO
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = nG
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iQ
	Fn2643(m, b+5312, b+2112, 107736, 1354256)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iR
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = nH
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iT
	Fn2643(m, b+5312, b+2096, 108584, 1354328)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iU
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = nI
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iW
	Fn2643(m, b+3104, b+2080, 108584, 1354400)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if cn != 1 {
		goto aZ
	}
	B = base.B2i32(cm != 1) | base.F64_ne(dI, dJ)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	aG = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = aG
	dK = float64(0)
	if base.F64_gt(aG, dK)|base.F64_lt(aG, dK) != 0 {
		goto a0
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i2
	Fn2643(m, b+3072, b+2032, 108576, 1354472)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i6
	Fn2643(m, b+3040, b+2016, 108576, 1354544)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	co = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if cp != 1 {
		goto a1
	}
	C = base.B2i32(co != 1) | base.F64_ne(dL, dM)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(C)
a0:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ao
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jb
	if 1 < uint64(ao+-1) {
		goto a2
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto n
	}
S:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aq
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jo
	if 1 < uint64(aq+-1) {
		goto a3
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		goto o
	}
T:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jB
P:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ar
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jC
	if 1 < uint64(ar+-1) {
		goto a4
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto U
	}
p:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jQ
	Fn2643(m, b+5312, b+1712, 30064, 1354976)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = as
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jR
	if 1 < uint64(as+-1) {
		goto a5
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto V
	}
W:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jZ
	Fn2643(m, b+5312, b+1648, 107736, 1355120)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j0
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = nJ
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j2
	Fn2643(m, b+5312, b+1632, 107736, 1355192)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cv
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j4
	Fn2643(m, b+5312, b+1616, 85048, 1355264)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cx
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j6
	Fn2643(m, b+5312, b+1600, 85048, 1355336)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j7
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if cz != 1 {
		goto a6
	}
	F = base.B2i32(au != 1) | base.F64_ne(d0, d1)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	aL = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aL
	d2 = float64(0)
	if base.F64_gt(aL, d2)|base.F64_lt(aL, d2) != 0 {
		goto a7
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kd
	Fn2643(m, b+5312, b+1552, 85032, 1355408)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = O
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	aM = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	Fn2643(m, b+5312, b+1536, 85032, 1355480)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = av
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aM
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if O != 1 {
		goto a8
	}
	G = base.B2i32(av != 1) | base.F64_ne(aM, d3)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(G)
a7:
	km = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kn
	V = b + 3056
a9:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ko
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aw
	kp = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kq
	if 1 < uint64(aw+-1) {
		goto ba
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto X
	}
	p = o
	goto c
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = al
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ii
	if base.I32_wrap_i64(al) != 0 {
		cj = al
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(A)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ci
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ij
	Fn1614(m, b+3168, b+2304, k)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	cj = ik
bb:
	nF = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ck = cj
	dz = nF
	goto O
s:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ch
	goto d
G:
	hl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hm
	Fn2643(m, b+5312, b+416, 87784, 1356056)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b7
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hn
	if b7 != 1 {
		goto Y
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_ne(nC, float64(22)) != 0 {
		goto Y
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hp
	Fn2643(m, b+5312, b+400, 87936, 1356128)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b8
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hq
	if base.I32_wrap_i64(b8) != 7 {
		goto b
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(nD) != 0 {
		goto b
	}
Y:
	hr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hs
	Fn2643(m, b+5312, b+384, 87784, 1356200)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b9
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ht
	if b9 != 1 {
		goto e
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_ne(nE, float64(30)) != 0 {
		goto e
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(ca+-1) {
		goto bc
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l11)))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto Z
	}
e:
	hT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hW
	Fn2643(m, b+5312, b+224, 87840, 1356344)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hY
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if eV == 6 {
		goto bd
	}
	eW = 0
	a2 = Fn2512(m, eW, 6)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, _consts[59]))
	a3 = a2 + eX
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(a3))) = ev + 589
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(a2)
bd:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	h1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ie
	Fn480(m, b+3088, b+208, l2, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(ce+-1) {
		goto be
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto aa
	}
	goto b
az:
	g0 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g1
	Fn1721(m, b+5312, b+2448)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	aC = nz
	ak = g2
	goto aA
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	q = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(S) & 255
	aU = base.I32_wrap_i64(aj)
	if aU != 72 {
		goto bf
	}
	if S&255 != 1 {
		goto t
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	k = base.I32_trunc_sat_f64_u(q)
bg:
	if 2147483646 < uint32(k) {
		goto ac
	}
	if base.F64_ne(q, base.F64_convert_i32_u(k)) != 0 {
		goto ac
	}
	T = j + A
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(eC) <= uint32(k) {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(eD) <= uint32(k) {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n = *(*int64)(unsafe.Add(a, uint32(j+eE+k<<3)))
	if n == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(n) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = n
	goto d
I:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g7
	eA = Fn2637(m, b+2432, b+2416)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != -1 {
		goto H
	}
	goto J
u:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	ck = hk
	dz = nB
	goto O
t:
	hg = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hj
	Fn1714(m, b+5312, b+2368, b+2352)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto u
bf:
	if aU&-129 != 67 {
		goto t
	}
	if S&255 != 1 {
		goto t
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hf
	Fn1117(m, b+5312, b+2400, b+2384)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto u
ab:
	if base.F64_gt(q, float64(0)) != 0 {
		goto bi
	}
	aV = 0
bj:
	k = aV
	goto bg
bi:
	aV = -1
	goto bj
ac:
	g8 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hb
	Fn1714(m, b+5312, b+2336, b+2320)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto u
bh:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eM == 0 {
		goto bk
	}
	cb = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cc
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	Fn1170(m, b+5312, b+352, b+336, -1554927784)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hz
	if ai != 9 {
		goto bl
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hB
	Fn1130(m, b+5312, b+304)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hD
bm:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if hI == 1 {
		aW = b + 2944
		goto bn
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hK
	Fn1032(m, b+2784, b+288)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aW = b + 2784
bn:
	r = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bp:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if hL == 1 {
		aZ = b + 2928
		goto bq
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hN
	Fn1032(m, b+2528, b+272)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aZ = b + 2528
bq:
	s = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto br
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bs:
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(a1&32 | aY)
	hO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	Fn1562(m, b+5312, b+256, 32800, b+240, 1356272, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hS
	goto b
bc:
	if ca == 0 {
		goto e
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hv
	eL = Fn2518(m, b+368)
	a = m.M
	if eL == 0 {
		goto e
	}
	goto Z
bk:
	Fn2532(m, 42, 67560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	hE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hF
	Fn2643(m, b+5312, b+320, 32800, 1479896)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hH
	goto bm
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aX = 0
		goto bt
	}
	dt = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dt)), r)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bu
	}
	du = aD
bv:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(du))
bt:
	aY = aX
	goto bp
bu:
	du = base.F64_add(aD, dt)
	goto bv
br:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		a0 = 0
		goto bw
	}
	dv = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dv)), s)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bx
	}
	dw = aE
by:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dw))
bw:
	a1 = a0
	goto bs
bx:
	dw = base.F64_add(aE, dv)
	goto by
aa:
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cf
	cg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cf
	goto b
be:
	if ce == 0 {
		goto b
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ih
	eZ = Fn2518(m, b+48)
	a = m.M
	if eZ == 0 {
		goto b
	}
	goto aa
i:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = it
	Fn2643(m, b+3200, b+2240, 82616, 1353968)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(cl+-1) {
		goto bz
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) == 1 {
		goto j
	}
	goto k
aS:
	if am == 0 {
		goto i
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ir
	e3 = Fn2518(m, b+2256)
	a = m.M
	if e3 != 0 {
		goto j
	}
	goto i
bz:
	if cl == 0 {
		goto k
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iv
	e5 = Fn2518(m, b+2224)
	a = m.M
	if e5 == 0 {
		goto k
	}
	goto j
aT:
	iA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iB
	Fn2643(m, b+5312, b+2208, 32800, 1354040)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iD
	goto aU
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a5 = 0
		goto bA
	}
	dE = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dE)), t)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bB
	}
	dF = aF
bC:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dF))
bA:
	a6 = a5
	goto aX
bB:
	dF = base.F64_add(aF, dE)
	goto bC
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4607182418800017408
	goto P
aY:
	if an == 0 {
		goto R
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iL
	fa = Fn2518(m, b+2144)
	a = m.M
	if fa == 0 {
		goto R
	}
	goto Q
aZ:
	a9 = base.I32_wrap_i64(cm)
	ba = base.I32_wrap_i64(cn)
	if ba&-129 != 67 {
		goto bD
	}
	if a9&-129 == 67 {
		iX = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iX
		iY = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iY
		iZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i0
		ff = Fn2625(m, b+2064, b+2048)
		a = m.M
		B = base.B2i32(ff == 0)
		goto l
	}
bD:
	if ba != a9 {
		B = 1
		goto l
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(dI) != base.I32_trunc_sat_f64_u(dJ))
	goto l
a1:
	bb = base.I32_wrap_i64(co)
	bc = base.I32_wrap_i64(cp)
	if bc&-129 != 67 {
		goto bE
	}
	if bb&-129 == 67 {
		i7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
		*(*int64)(unsafe.Add(a, uint32(b)+1984)) = i9
		ja = *(*int64)(unsafe.Add(a, uint32(b)+3048))
		*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ja
		fi = Fn2625(m, b+2000, b+1984)
		a = m.M
		C = base.B2i32(fi == 0)
		goto m
	}
bE:
	if bc != bb {
		C = 1
		goto m
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(dL) != base.I32_trunc_sat_f64_u(dM))
	goto m
n:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jf
	Fn2643(m, b+3056, b+1952, 85048, 1354616)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jj
	Fn2643(m, b+5312, b+1936, 85048, 1354688)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aH
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if cq != 1 {
		goto bF
	}
	D = base.B2i32(ap != 1) | base.F64_ne(dP, aH)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(D)
	goto S
a2:
	if ao == 0 {
		goto n
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jd
	fj = Fn2518(m, b+1968)
	a = m.M
	if fj != 0 {
		goto S
	}
	goto n
bF:
	bd = base.I32_wrap_i64(ap)
	be = base.I32_wrap_i64(cq)
	if be&-129 != 67 {
		goto bG
	}
	if bd&-129 == 67 {
		jk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
		*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jk
		jl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
		*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jn
		fm = Fn2625(m, b+1920, b+1904)
		a = m.M
		D = base.B2i32(fm == 0)
		goto v
	}
bG:
	if be != bd {
		D = 1
		goto v
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(dP) != base.I32_trunc_sat_f64_u(aH))
	goto v
o:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = js
	Fn2643(m, b+5312, b+1872, 85032, 1354760)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = N
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jv
	aI = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	Fn2643(m, b+3024, b+1856, 85032, 1354832)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aI
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if N != 1 {
		goto bH
	}
	E = base.B2i32(cr != 1) | base.F64_ne(aI, dS)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(E)
	goto T
a3:
	if aq == 0 {
		goto o
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jq
	fn = Fn2518(m, b+1888)
	a = m.M
	if fn != 0 {
		goto T
	}
	goto o
bH:
	bf = base.I32_wrap_i64(cr)
	bg = base.I32_wrap_i64(N)
	if bg&-129 != 67 {
		goto bI
	}
	if bf&-129 == 67 {
		jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
		*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
		*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jx
		jy = *(*int64)(unsafe.Add(a, uint32(b)+3024))
		*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jy
		jz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
		*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jz
		fq = Fn2625(m, b+1840, b+1824)
		a = m.M
		E = base.B2i32(fq == 0)
		goto w
	}
bI:
	if bg != bf {
		E = 1
		goto w
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aI) != base.I32_trunc_sat_f64_u(dS))
	goto w
bJ:
	Fn2532(m, 42, 67560)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if o == 0 {
		goto bJ
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cs
	ct = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ct
	jF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cs
	Fn1170(m, b+3008, b+1792, b+1776, -1554927784)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if jH == 1 {
		bh = b + 3008
		goto bK
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jJ
	Fn1032(m, b+2784, b+1760)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bh = b + 2784
bK:
	u = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bM:
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_s(bj | 4)
	jK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cu
	Fn1562(m, b+5312, b+1744, 32800, b+1728, 1354904, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jO
	goto p
a4:
	if ar == 0 {
		goto p
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jE
	fr = Fn2518(m, b+1808)
	a = m.M
	if fr == 0 {
		goto p
	}
	goto U
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bi = 0
		goto bN
	}
	dV = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dV)), u)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto bO
	}
	dW = aJ
bP:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dW))
bN:
	bj = bi
	goto bM
bO:
	dW = base.F64_add(aJ, dV)
	goto bP
V:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jV
	Fn2643(m, b+5312, b+1680, 30064, 1355048)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aK
	if 1 < uint64(at+-1) {
		goto bQ
	}
	dZ = float64(0)
	U = base.F64_gt(aK, dZ) | base.F64_lt(aK, dZ) ^ 1
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(U)
	V = b + 3152
	goto a9
a5:
	if as == 0 {
		goto W
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jT
	fw = Fn2518(m, b+1696)
	a = m.M
	if fw == 0 {
		goto W
	}
	goto V
bQ:
	if base.B2i32(at == 0) != 0 {
		U = 1
		goto ad
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jX
	fy = Fn2518(m, b+1664)
	a = m.M
	U = base.B2i32(fy == 0)
	goto ad
a6:
	bk = base.I32_wrap_i64(au)
	bl = base.I32_wrap_i64(cz)
	if bl&-129 != 67 {
		goto bR
	}
	if bk&-129 == 67 {
		j8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
		*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j8
		j9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
		*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j9
		ka = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kb
		fE = Fn2625(m, b+1584, b+1568)
		a = m.M
		F = base.B2i32(fE == 0)
		goto q
	}
bR:
	if bl != bk {
		F = 1
		goto q
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(d0) != base.I32_trunc_sat_f64_u(d1))
	goto q
a8:
	bm = base.I32_wrap_i64(av)
	bn = base.I32_wrap_i64(O)
	if bn&-129 != 67 {
		goto bS
	}
	if bm&-129 == 67 {
		ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ki
		kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
		*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kj
		kk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
		*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kk
		kl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
		*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kl
		fH = Fn2625(m, b+1520, b+1504)
		a = m.M
		G = base.B2i32(fH == 0)
		goto r
	}
bS:
	if bn != bm {
		G = 1
		goto r
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aM) != base.I32_trunc_sat_f64_u(d3))
	goto r
X:
	if o == 0 {
		goto bT
	}
	cA = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cB
	kt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cB
	Fn1170(m, b+5312, b+1472, b+1456, -1554927784)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cC
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kv
	if cC == 1 {
		bo = b + 3008
		goto bU
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kx
	Fn1032(m, b+2784, b+1440)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bo = b + 2784
bU:
	v = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bV
	}
	bq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bW:
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_s(bq | 32)
	ky = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cD
	Fn1562(m, b+5312, b+1424, 32800, b+1408, 1355552, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kC
	p = o
	goto c
ba:
	if aw == 0 {
		p = o
		goto c
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ks
	fI = Fn2518(m, b+1488)
	a = m.M
	if fI == 0 {
		p = o
		goto c
	}
	goto X
bT:
	Fn2532(m, 42, 67560)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bp = 0
		goto bX
	}
	d6 = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), d6)), v)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto bY
	}
	d7 = aN
bZ:
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d7))
bX:
	bq = bp
	goto bW
bY:
	d7 = base.F64_add(aN, d6)
	goto bZ
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bs = 0
		goto b0
	}
	d8 = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), d8)), w)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto b1
	}
	d9 = aO
b2:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d9))
b0:
	bt = bs
	goto aE
b1:
	d9 = base.F64_add(aO, d8)
	goto b2
aF:
	kR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kS
	Fn2643(m, b+5312, b+1312, 32800, 1355696)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kU
	goto aG
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bv = 0
		goto b3
	}
	ea = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), ea)), x)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto b4
	}
	eb = aP
b5:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eb))
b3:
	bw = bv
	goto aJ
b4:
	eb = base.F64_add(aP, ea)
	goto b5
K:
	W = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if W < 6 {
		goto x
	}
	nL = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nL) == 0) != 0 {
		goto x
	}
	if W|128 == 195 {
		goto x
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cJ
	cK = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cK
	k0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	k1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k0
	Fn1158(m, b+5312, b+1264, b+1248)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = k3
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = e
	cL = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cM
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cM
	Fn1199(m, b+5312, b+1232, b+1216)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cN
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = k8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	ec = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = base.I64_extend_i32_u(by) & 255
	if cN != 1 {
		goto ae
	}
	if by&255 != 1 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_add(ec, nM)
	goto L
x:
	k4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = k5
	goto b6
ae:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lc
	Fn1532(m, b+5312, b+1200, b+1184)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = le
	goto L
M:
	if p != 9 {
		goto b7
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lp
	Fn1130(m, b+5312, b+1088)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lr
b8:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if lw == 1 {
		bz = b + 3200
		goto b9
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ly
	Fn1032(m, b+5312, b+1072)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	bz = b + 5312
b9:
	y = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ca
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(int32(uint32(bB)>>2) & 1)
	goto f
aL:
	if ax == 0 {
		goto f
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ln
	fZ = Fn2518(m, b+1120)
	a = m.M
	if fZ == 0 {
		goto f
	}
	goto M
b7:
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lt
	Fn2643(m, b+5312, b+1104, 32800, 1355768)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lv
	goto b8
ca:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bA = 0
		goto cc
	}
	ef = float64(4.294967296e+09)
	aQ = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), ef)), y)
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto cd
	}
	eg = aQ
ce:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eg))
cc:
	bB = bA
	goto cb
cd:
	eg = base.F64_add(aQ, ef)
	goto ce
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	if bC == 7 {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
	J = bC
af:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	el = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(J) & 255
	if J&255 != 72 {
		goto cg
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(el))+12))
	if ge == 0 {
		goto ch
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	Fn2643(m, b+5312, b+832, 68512, 1355840)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lG
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = nO
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if gg != 1 {
		goto ag
	}
	nP = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nP, float64(0)) != 0 {
		goto ag
	}
	lH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = lI
ah:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lX
	Fn2643(m, b+2960, b+720, 87976, 1355912)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mh
	Fn2470(m, b+5312, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mj
ci:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mP
	goto h
aM:
	if ay == 0 {
		goto g
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lB
	f3 = Fn2518(m, b+1056)
	a = m.M
	if f3 != 0 {
		goto h
	}
	goto g
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	nN = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	bD = base.I32_trunc_sat_f64_u(nN)
	if bD != 0 {
		goto cj
	}
	ej = float64(1)
ck:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ej
	if bD != 0 {
		J = 7
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[100]))))
	X = bE * 12
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	f4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	if uint32(f4) <= uint32(H) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101]))) = H + bF
	f5 = *(*int32)(unsafe.Add(a, _consts[103]))
	f6 = 72
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(H)>>4)))) = uint8(f6)
	z = H
cm:
	f8 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[59]))
	I = bG + z
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 4
	bH = z + 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	base.MemoryFill(m, bG+bH, int32(0), int32(32))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(j+z))) = bI
	ek = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ek
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 72
	f9 = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(f9)
	bJ = *(*int32)(unsafe.Add(a, _consts[124]))
	if bJ == bI {
		goto ai
	}
	if uint32(l2) < uint32(bJ) {
		goto cn
	}
	ga = *(*int32)(unsafe.Add(a, _consts[125]))
	bK = int32(uint32(l2) >> 5)
	bL = ga + bK&134217472 + bK&224
	lC = *(*int64)(unsafe.Add(a, uint32(bL)))
	lD = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	if lC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(lD^-1) == 0 {
		goto ai
	}
cn:
	gb = *(*int32)(unsafe.Add(a, _consts[126]))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(l2)>>9)))) = uint8(gc)
ai:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lF
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	J = gd
	goto af
cj:
	ej = float64(0)
	goto ck
cl:
	f7 = Fn2534(m, bF, 72)
	a = m.M
	z = f7
	goto cm
cg:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	Fn2643(m, b+2928, b+1040, 68512, 1479752)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if gH != 1 {
		goto aj
	}
	nX = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nX, float64(0)) != 0 {
		goto aj
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	nY = *(*float64)(unsafe.Add(a, uint32(l8)))
	aA = mQ
	aS = nY
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aS
	m3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = m4
	Fn2643(m, b+2880, b+928, 87976, 1479824)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ne
	Fn2470(m, b+5312, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ng
	goto h
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	if gm != 1 {
		goto al
	}
	nS = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	if base.F64_ne(nS, float64(0)) != 0 {
		goto al
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	nT = *(*float64)(unsafe.Add(a, uint32(l8)))
	az = mk
	aR = nT
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = aR
	mz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mA
	Fn2643(m, b+5312, b+528, 87976, 1355984)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mC
	bO = 72
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[100]))))
	aa = aT * 12
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	if uint32(gs) <= uint32(K) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101]))) = K + bP
	gt = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(K)>>4)))) = uint8(bO)
	l = K
cp:
	L = j + l
	cZ = 3
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mE
	bQ = b + 512
	f = *(*float64)(unsafe.Add(a, uint32(bQ)))
	c0 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	c1 = c0 + -1
	if uint64(cZ) < uint64(c1) {
		goto y
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cq
	}
	c2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(c2) {
		goto cr
	}
	c3 = c2
cs:
	P = c3
an:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[59]))
	bU = gy + l
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	if P == 0 {
		goto ct
	}
	c5 = P
cu:
	*(*int64)(unsafe.Add(a, uint32(bU+gx)+16)) = c5
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mG
	bV = b + 496
	g = *(*float64)(unsafe.Add(a, uint32(bV)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto z
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cv
	}
	c8 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(c8) {
		goto cw
	}
	c9 = c8
cx:
	Q = c9
ao:
	gB = *(*int32)(unsafe.Add(a, _consts[59]))
	bZ = gB + l
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	if Q == 0 {
		goto cy
	}
	db = Q
cz:
	*(*int64)(unsafe.Add(a, uint32(bZ+8)+16)) = db
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mI
	b0 = b + 480
	h = *(*float64)(unsafe.Add(a, uint32(b0)))
	dc = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto A
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cA
	}
	de = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(de) {
		goto cB
	}
	df = de
cC:
	R = df
ap:
	gE = *(*int32)(unsafe.Add(a, _consts[59]))
	b4 = gE + l
	*(*int32)(unsafe.Add(a, uint32(b4))) = 3
	if R == 0 {
		goto cD
	}
	dh = R
cE:
	*(*int64)(unsafe.Add(a, uint32(b4+16)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(l)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = di
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mL
	Fn1167(m, b+5312, b+464, b+448)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mN
	goto ci
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if Y < 6 {
		goto B
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nQ) == 0) != 0 {
		goto B
	}
	if Y|128 == 195 {
		goto B
	}
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cQ
	cR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cR
	lJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	Fn1158(m, b+2976, b+816, b+800)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	cS = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cT
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cT
	Fn1199(m, b+2944, b+784, b+768)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	em = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(bM) & 255
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if lP != 1 {
		goto aq
	}
	if bM&255 != 1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	nR = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(em, nR)
	goto ah
B:
	lL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = lM
	goto cF
aq:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lT
	Fn1532(m, b+2992, b+752, b+736)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto ah
al:
	Z = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if Z < 6 {
		goto C
	}
	nU = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nU) == 0) != 0 {
		goto C
	}
	if Z|128 == 195 {
		goto C
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cU
	cV = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cV
	ml = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	mm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ml
	Fn1158(m, b+5312, b+624, b+608)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = mo
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	cW = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cX
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	Fn1199(m, b+5312, b+592, b+576)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cY
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = mt
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	en = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(bN) & 255
	if cY != 1 {
		goto ar
	}
	if bN&255 != 1 {
		goto ar
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	az = 1
	aR = base.F64_add(en, nV)
	goto am
C:
	mp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = mq
	goto cG
ar:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mx
	Fn1532(m, b+5312, b+560, b+544)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	az = my
	aR = nW
	goto am
co:
	gu = Fn2534(m, bP, bO)
	a = m.M
	l = gu
	goto cp
y:
	P = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto an
cq:
	if base.F64_ge(f, float64(0)) == 0 {
		goto cH
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto y
	}
cH:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	bT = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
cI:
	P = base.I64_extend_i32_u(bT) | -2212217395085312
	goto an
cr:
	c3 = 9221120237041090560
	goto cs
as:
	gv = 0
	bR = Fn2512(m, gv, 4)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = bR + gw
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(f, float64(0))
	if uint64(c4) < 4294967296 {
		goto cJ
	}
	bS = 2
cK:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bS
	bT = bR
	goto cI
cJ:
	bS = 1
	goto cK
ct:
	c5 = -2243003720663040
	goto cu
z:
	Q = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto ao
cv:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cL
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto z
	}
cL:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
cM:
	Q = base.I64_extend_i32_u(bY) | -2212217395085312
	goto ao
cw:
	c9 = 9221120237041090560
	goto cx
at:
	gz = 0
	bW = Fn2512(m, gz, 4)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, _consts[59]))
	ac = bW + gA
	da = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(g, float64(0))
	if uint64(da) < 4294967296 {
		goto cN
	}
	bX = 2
cO:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bX
	bY = bW
	goto cM
cN:
	bX = 1
	goto cO
cy:
	db = -2243003720663040
	goto cz
A:
	R = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto ap
cA:
	if base.F64_ge(h, float64(0)) == 0 {
		goto cP
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto A
	}
cP:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	b3 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
cQ:
	R = base.I64_extend_i32_u(b3) | -2212217395085312
	goto ap
cB:
	df = 9221120237041090560
	goto cC
au:
	gC = 0
	b1 = Fn2512(m, gC, 4)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, _consts[59]))
	ad = b1 + gD
	dg = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(h, float64(0))
	if uint64(dg) < 4294967296 {
		goto cR
	}
	b2 = 2
cS:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b2
	b3 = b1
	goto cQ
cR:
	b2 = 1
	goto cS
cD:
	dh = -2243003720663040
	goto cE
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if ae < 6 {
		goto D
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(ae == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nZ) == 0) != 0 {
		goto D
	}
	if ae|128 == 195 {
		goto D
	}
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dl
	dm = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dm
	mR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dl
	Fn1158(m, b+2896, b+1024, b+1008)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
cT:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	dn = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = do
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = do
	Fn1199(m, b+2864, b+992, b+976)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = eo
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(b5) & 255
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if mX != 1 {
		goto av
	}
	if b5&255 != 1 {
		goto av
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	aA = 1
	aS = base.F64_add(eo, n0)
	goto ak
D:
	mT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mU
	goto cT
av:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = m1
	Fn1532(m, b+5312, b+960, b+944)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	aA = m2
	aS = n1
	goto ak
aN:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nk
	Fn1020(m, b+5312, b+432)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto aO
aP:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nu
	goto aR
}
func Fn573(m *base.Module, l0 int32) {
	a := m.M
	var kv, b, kw, kx, ky, e, cB, cC, bn, V, kz, kA, kB, kC, c, kD int32
	var W, cD, cE, kE, cF, kF, cG, cH, kG, d, kH, kI, cI, kJ, cJ, cK int32
	var kK, kL, kM, kN, cL, kO, cM, cN, kP, kQ, kR, kS, cO, kT, cP, cQ int32
	var kU, kV, kW, kX, cR, kY, cS, cT, kZ, k0, k1, k2, cU, k3, cV, cW int32
	var k4, k5, k6, k7, k8, k9, cX, la, cY, cZ, lb, lc, ld, f, c0, le int32
	var c1, lf, lg, c2, lh, c3, c4, li, lj, c5, c6, lk, c7, c8, ll, c9 int32
	var da, bo, X, lm, ln, lo, lp, Y, lq, lr, Z, db, dc, dd, aa, ls int32
	var lt, de, lu, lv, v, lw, J, bp, df, bq, lx, ly, lz, br, bs, bt int32
	var lA, lB, dg, dh, lC, lD, lE, di, dj, bu, ab, lF, lG, lH, lI, j int32
	var lJ, ac, dk, dl, lK, dm, lL, dn, do, lM, ad, lN, dp, lO, dq, dr int32
	var lP, lQ, ds, k, dt, lR, du, lS, lT, dv, lU, dw, dx, lV, lW, lX int32
	var dy, lY, dz, lZ, dA, dB, bv, ae, l1, l2, l3, l4, af, l5, l6, ag int32
	var dC, dD, dE, ah, l7, l8, dF, l9, ma, w, mb, K, bw, dG, bx, mc int32
	var md, me, by, bz, bA, mf, mg, dH, dI, mh, mi, mj, dJ, dK, bB, ai int32
	var mk, ml, mm, mn, l, mo, aj, dL, dM, mp, dN, mq, dO, dP, mr, ak int32
	var ms, dQ, mt, dR, dS, mu, mv, dT, dU, mw, dV, mx, my, dW, mz, dX int32
	var dY, mA, mB, dZ, d0, mC, d1, mD, d2, d3, bC, al, mE, mF, mG, mH int32
	var am, mI, mJ, an, d4, d5, d6, ao, mK, mL, d7, mM, mN, x, mO, L int32
	var bD, d8, bE, mP, mQ, mR, bF, bG, bH, mS, mT, d9, ea, mU, mV, mW int32
	var eb, ec, bI, ap, mX, mY, mZ, m0, n, m1, aq, ed, ee, m2, ef, m3 int32
	var eg, eh, m4, ar, m5, ei, m6, ej, ek, m7, m8, el, em, m9, en, na int32
	var nb, eo, nc, ep, eq, nd, ne, nf, er, ng, es, nh, et, eu, bJ, as int32
	var ni, nj, nk, nl, at, nm, nn, au, ev, ew, ex, av, no, np, ey, nq int32
	var nr, y, ns, N, bK, ez, bL, nt, nu, nv, bM, bN, bO, nw, nx, eA int32
	var eB, ny, nz, nA, eC, eD, bP, aw, nB, nC, nD, nE, o, nF, ax, eE int32
	var eF, nG, eG, nH, eH, eI, nI, ay, nJ, eJ, nK, eK, eL, nL, nM, eM int32
	var eN, nN, eO, eP, eQ, nO, eR, nP, eS, eT, bQ, az, nQ, nR, nS, nT int32
	var aA, nU, nV, aB, eU, eV, eW, aC, nW, nX, eX, nY, nZ, z, n0, O int32
	var bR, eY, bS, n1, n2, n3, bT, bU, bV, n4, n5, eZ, e0, n6, n7, n8 int32
	var e1, e2, bW, aD, n9, oa, ob, oc, p, od, aE, e3, e4, oe, e5, of int32
	var e6, e7, og, aF, oh, e8, oi, e9, fa, oj, ok, fb, fc, ol, fd, om int32
	var on, fe, oo, ff, fg, op, oq, or, fh, os, fi, ot, fj, fk, bX, aG int32
	var ou, ov, ow, ox, aH, oy, oz, aI, fl, fm, fn, aJ, oA, oB, fo, oC int32
	var oD, A, oE, P, bY, fp, bZ, oF, oG, oH, b0, b1, b2, oI, oJ, fq int32
	var fr, oK, oL, oM, fs, ft, b3, aK, oN, oO, oP, oQ, q, oR, aL, fu int32
	var fv, oS, fw, oT, fx, fy, oU, aM, oV, fz, oW, fA, fB, oX, oY, fC int32
	var fD, oZ, fE, o0, o1, fF, o2, fG, fH, o3, o4, o5, fI, o6, fJ, o7 int32
	var fK, fL, b4, aN, o8, o9, pa, pb, aO, pc, pd, aP, fM, fN, fO, aQ int32
	var pe, pf, fP, pg, ph, B, pi, Q, b5, fQ, b6, pj, pk, pl, b7, b8 int32
	var b9, pm, pn, fR, fS, po, pp, pq, fT, fU, ca, aR, pr, ps, pt, pu int32
	var r, pv, aS, fV, fW, pw, fX, px, fY, fZ, py, aT, pz, f0, pA, f1 int32
	var f2, pB, pC, f3, f4, pD, f5, pE, pF, f6, pG, f7, f8, pH, pI, pJ int32
	var f9, pK, ga, pL, gb, gc, cb, aU, pM, pN, pO, pP, aV, pQ, pR, aW int32
	var gd, ge, gf, aX, pS, pT, gg, pU, pV, C, pW, R, cc, gh, cd, pX int32
	var pY, pZ, ce, cf, cg, p0, p1, gi, gj, p2, p3, p4, gk, gl, ch, aY int32
	var p5, p6, p7, p8, s, p9, aZ, gm, gn, qa, gp, qb, gq, gr, qc, a0 int32
	var qd, gs, qe, gt, gu, qf, qg, gv, gw, qh, gx, qi, qj, gy, qk, gz int32
	var gA, ql, qm, qn, gB, qo, gC, qp, gD, gE, ci, a1, qq, qr, qs, qt int32
	var a2, qu, qv, a3, gF, gG, gH, a4, qw, qx, gI, qy, qz, D, qA, S int32
	var cj, gJ, ck, qB, qC, qD, cl, cm, cn, qE, qF, gK, gL, qG, qH, qI int32
	var gM, gN, co, a5, qJ, qK, qL, qM, t, qN, a6, gO, gP, qO, gQ, qP int32
	var gR, gS, qQ, a7, qR, gT, qS, gU, gV, qT, qU, gW, gX, qV, gY, qW int32
	var qX, gZ, qY, g0, g1, qZ, q0, q1, g2, q2, g3, q3, g4, g5, cp, a8 int32
	var q4, q5, q6, q7, a9, q8, q9, ba, g6, g7, g8, bb, ra, rb, g9, rc int32
	var rd, E, re, T, cq, ha, cr, rf, rg, rh, cs, ct, cu, ri, rj, hb int32
	var hc, rk, rl, rm, hd, he, cv, bc, rn, ro, rp, rq, u, rr, bd, hf int32
	var hg, rs, hh, rt, hi, hj, ru, be, rv, hk, rw, hl, hm, rx, ry, hn int32
	var ho, rz, hp, rA, rB, rC, hq, rD, hr, hs, rE, rF, rG, rH, rI, rJ int32
	var rK, ht, rL, hu, hv, rM, rN, hw, hx, rO, hy, rP, rQ, rR, rS, U int32
	var cw, rT, i, hz, rU, hA, cx, rV, rW, rX, rY, rZ, r0, r1, r2, hB int32
	var hC, r3, r4, r5, r6, hD, hE, r7, hF, r8, hG, hH, r9, hI, sa, sb int32
	var sc, hJ, sd, hK, hL, se, sf, sg, hM, sh, hN, si, sj, hO, sk, hP int32
	var hQ, sl, sm, sn, hR, hS, cy, bf, so, sp, sq, sr, bg, ss, st, bh int32
	var hT, hU, hV, su, hW, sv, hX, hY, sw, sx, sy, sz, sA, sB, hZ, h0 int32
	var cz, bi, sC, sD, sE, sF, h, h1, sG, bj, h2, h3, sH, h4, h5, h6 int32
	var sI, h7, sJ, h8, sK, h9, sL, ia, sM, ib, sN, sO, sP, sQ, sR, sS int32
	var sT, ic, sU, id, sV, ie, sW, ig, ih, ii, sX, ij, ik, il, sY, im int32
	var in, io, sZ, ip, s0, iq, s1, ir, s2, is, s3, it, s4, iu, s5, iv int32
	var s6, s7, s8, s9, ta, tb int32
	var g, iw, tc, td, te, tf, tg, th, ti, tj, tk, tl, ix, tm, iy, tn int64
	var to, tp, tq, iz, iA, tr, iB, ts, tt, tu, iC, iD, tv, tw, tx, ty int64
	var tz, tA, iE, iF, tB, iG, tC, tD, tE, iH, iI, tF, tG, tH, tI, tJ int64
	var tK, iJ, iK, tL, iL, tM, tN, tO, iM, iN, tP, tQ, tR, tS, tT, tU int64
	var iO, iP, tV, iQ, tW, tX, tY, iR, iS, tZ, t0, t1, t2, iT, iU, t3 int64
	var iV, t4, t5, t6, iW, iX, t7, t8, t9, ua, ub, uc, iY, iZ, ud, i0 int64
	var ue, uf, ug, i1, i2, uh, ui, uj, uk, ul, um, i3, i4, un, i5, uo int64
	var up, uq, i6, i7, ur, us, ut, uu, uv, uw, i8, i9, ux, ja, uy, uz int64
	var uA, jb, jc, uB, uC, uD, uE, uF, uG, jd, je, uH, jf, uI, uJ, uK int64
	var jg, jh, uL, uM, uN, uO, uP, uQ, ji, jj, uR, jk, uS, uT, uU, jl int64
	var jm, uV, uW, bk, uX, uY, F, uZ, u0, jn, u1, u2, bl, u3, u4, jo int64
	var jp, G, bm, u5, u6, jq, jr, H, js, u7, u8, jt, u9, va, vb, vc int64
	var vd, ju, ve, jv, vf, vg, jw, jx, vh, vi, vj, vk, jy, I, jz, jA int64
	var jB, jC, vl, vm, vn, vo, vp, vq, jD, vr, vs, vt, vu, vv, vw, vx int64
	var vy, vz, vA, jE, jF, vB, vC, vD, vE, jG, jH, jI, vF, vG, vH, jJ int64
	var jK, jL, vI, vJ, vK, vL, vM, vN, vO, cA, vP, vQ, vR, vS, vT, vU int64
	var vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, jM, v6, jN, v7, jO int64
	var v8, jP, v9, wa, wb, jQ, jR, wc, wd, jS, jT, we, wf, wg, wh, wi int64
	var wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, jU, wu, jV, wv, jW int64
	var ww, jX, wx, jY, wy, jZ, wz, j0, wA, j1, wB, wC, wD, wE, wF, j2 int64
	var wG, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh float64
	var ki, kj, kk, kl, km, kn, wH, wI, ko, kp, kq, wJ, wK, kr, ks, kt float64
	var ku, wL float64
	kv = m.G0
	b = kv - 6352
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto s
	}
	kw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(kw-(b+2256)) < 131073 {
		goto s
	}
	Fn935(m, b+2256)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
s:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
	ky = 0
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<1)+uint32(_consts[100]))))
	bn = cB * 12
	V = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101])))
	kz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[102])))
	if uint32(kz) <= uint32(V) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101]))) = V + cC
	kA = *(*int32)(unsafe.Add(a, _consts[103]))
	kB = 37
	*(*uint8)(unsafe.Add(a, uint32(kA+int32(uint32(V)>>4)))) = uint8(kB)
	c = V
aa:
	kD = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(kD+c))) = ky
	W = c + 32
	cD = 0
ab:
	cE = 0
	kE = *(*int32)(unsafe.Add(a, _consts[59]))
	cF = kE + W
	*(*uint8)(unsafe.Add(a, uint32(cF+-16))) = uint8(cE)
	iw = 0
	*(*int64)(unsafe.Add(a, uint32(cF+-24))) = iw
	kF = *(*int32)(unsafe.Add(a, _consts[59]))
	cG = kF + W
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cE)
	*(*int64)(unsafe.Add(a, uint32(cG+-8))) = iw
	cH = cD + 2
	if 20 != cH {
		W = W + 32
		cD = cH
		goto ab
	}
	kG = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(kG+c)+4)) = 20
	d = e + c
	kH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(kH)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678296631861313536
	kI = 0
	cI = *(*int32)(unsafe.Add(a, _consts[124]))
	if cI == kI {
		goto t
	}
	if uint32(c) < uint32(cI) {
		goto ac
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[125]))
	cJ = int32(uint32(c) >> 5)
	cK = kJ + cJ&134217472 + cJ&224
	tc = *(*int64)(unsafe.Add(a, uint32(cK)))
	td = *(*int64)(unsafe.Add(a, uint32(cK)+16))
	if tc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(td^-1) == 0 {
		goto t
	}
ac:
	kK = *(*int32)(unsafe.Add(a, _consts[126]))
	kL = 1
	*(*uint8)(unsafe.Add(a, uint32(kK+int32(uint32(c)>>9)))) = uint8(kL)
t:
	kM = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(kM)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678298830884569088
	kN = 0
	cL = *(*int32)(unsafe.Add(a, _consts[124]))
	if cL == kN {
		goto u
	}
	if uint32(c) < uint32(cL) {
		goto ad
	}
	kO = *(*int32)(unsafe.Add(a, _consts[125]))
	cM = int32(uint32(c) >> 5)
	cN = kO + cM&134217472 + cM&224
	te = *(*int64)(unsafe.Add(a, uint32(cN)))
	tf = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if te&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tf^-1) == 0 {
		goto u
	}
ad:
	kP = *(*int32)(unsafe.Add(a, _consts[126]))
	kQ = 1
	*(*uint8)(unsafe.Add(a, uint32(kP+int32(uint32(c)>>9)))) = uint8(kQ)
u:
	kR = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(kR)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678299930396196864
	kS = 0
	cO = *(*int32)(unsafe.Add(a, _consts[124]))
	if cO == kS {
		goto v
	}
	if uint32(c) < uint32(cO) {
		goto ae
	}
	kT = *(*int32)(unsafe.Add(a, _consts[125]))
	cP = int32(uint32(c) >> 5)
	cQ = kT + cP&134217472 + cP&224
	tg = *(*int64)(unsafe.Add(a, uint32(cQ)))
	th = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if tg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(th^-1) == 0 {
		goto v
	}
ae:
	kU = *(*int32)(unsafe.Add(a, _consts[126]))
	kV = 1
	*(*uint8)(unsafe.Add(a, uint32(kU+int32(uint32(c)>>9)))) = uint8(kV)
v:
	kW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(kW)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678301029907824640
	kX = 0
	cR = *(*int32)(unsafe.Add(a, _consts[124]))
	if cR == kX {
		goto w
	}
	if uint32(c) < uint32(cR) {
		goto af
	}
	kY = *(*int32)(unsafe.Add(a, _consts[125]))
	cS = int32(uint32(c) >> 5)
	cT = kY + cS&134217472 + cS&224
	ti = *(*int64)(unsafe.Add(a, uint32(cT)))
	tj = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	if ti&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tj^-1) == 0 {
		goto w
	}
af:
	kZ = *(*int32)(unsafe.Add(a, _consts[126]))
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(kZ+int32(uint32(c)>>9)))) = uint8(k0)
w:
	k1 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(k1)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678302129419452416
	k2 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[124]))
	if cU == k2 {
		goto x
	}
	if uint32(c) < uint32(cU) {
		goto ag
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[125]))
	cV = int32(uint32(c) >> 5)
	cW = k3 + cV&134217472 + cV&224
	tk = *(*int64)(unsafe.Add(a, uint32(cW)))
	tl = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if tk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tl^-1) == 0 {
		goto x
	}
ag:
	k4 = *(*int32)(unsafe.Add(a, _consts[126]))
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k4+int32(uint32(c)>>9)))) = uint8(k5)
x:
	k6 = Fn1359(m)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(k6)
	ix = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ix
	tm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = tm
	Fn2643(m, b+4304, b+1392, 67016, 1052216)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	wG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(iy)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = wG
	if uint32(base.I32_wrap_i64(iy)) < 3 {
		goto c
	}
	k9 = 0
	cX = *(*int32)(unsafe.Add(a, _consts[124]))
	if cX == k9 {
		goto c
	}
	if uint32(c) < uint32(cX) {
		goto ah
	}
	la = *(*int32)(unsafe.Add(a, _consts[125]))
	cY = int32(uint32(c) >> 5)
	cZ = la + cY&134217472 + cY&224
	tn = *(*int64)(unsafe.Add(a, uint32(cZ)))
	to = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if tn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(to^-1) == 0 {
		goto c
	}
ah:
	lb = *(*int32)(unsafe.Add(a, _consts[126]))
	lc = 1
	*(*uint8)(unsafe.Add(a, uint32(lb+int32(uint32(c)>>9)))) = uint8(lc)
c:
	ld = 0
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	c0 = Fn2512(m, ld, 6)
	a = m.M
	le = *(*int32)(unsafe.Add(a, _consts[59]))
	c1 = c0 + le
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c1))) = f + 4
	lf = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(lf)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(c0)
	lg = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[124]))
	if c2 == lg {
		goto y
	}
	if uint32(c) < uint32(c2) {
		goto ai
	}
	lh = *(*int32)(unsafe.Add(a, _consts[125]))
	c3 = int32(uint32(c) >> 5)
	c4 = lh + c3&134217472 + c3&224
	tp = *(*int64)(unsafe.Add(a, uint32(c4)))
	tq = *(*int64)(unsafe.Add(a, uint32(c4)+16))
	if tp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tq^-1) == 0 {
		goto y
	}
ai:
	li = *(*int32)(unsafe.Add(a, _consts[126]))
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(li+int32(uint32(c)>>9)))) = uint8(lj)
y:
	c5 = 0
	c6 = Fn2512(m, c5, 6)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, _consts[59]))
	c7 = c6 + lk
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(c7))) = f + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	j3 = base.F64_convert_i32_u(c6)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = j3
	c8 = b + 2224
	ll = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c9<<1)+uint32(_consts[100]))))
	bo = c9 * 12
	X = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[101])))
	lm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[102])))
	if uint32(lm) <= uint32(X) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[101]))) = X + da
	ln = *(*int32)(unsafe.Add(a, _consts[103]))
	lo = 7
	*(*uint8)(unsafe.Add(a, uint32(ln+int32(uint32(X)>>4)))) = uint8(lo)
	Y = X
ak:
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c8))) = base.F64_convert_i32_u(Y)
	lq = 0
	lr = *(*int32)(unsafe.Add(a, _consts[59]))
	Z = lr + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(ll)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(lq)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	db = Y + 16
	dc = 2147483647
	if uint32(db) < uint32(dc) {
		goto al
	}
	dd = dc
am:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = dd
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aa = e + base.I32_trunc_sat_f64_u(j4)
	ls = 6
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(ls)
	*(*float64)(unsafe.Add(a, uint32(aa)+24)) = j3
	lt = 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(lt)
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	if de != 0 {
		goto an
	}
	lu = 0
	lv = m.G0
	v = lv - 32
	m.G0 = v
	lw = *(*int32)(unsafe.Add(a, _consts[59]))
	J = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[129])))
	bp = Fn2603(m, J, J)
	a = m.M
	df = J << 3
	if df == lu {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, _consts[59]))
	lx = *(*int32)(unsafe.Add(a, uint32(bq+bp)+4))
	base.MemoryCopy(m, bq+lx, bq+70648, df)
ao:
	if J < 1 {
		goto ap
	}
	ly = 0
	lz = *(*int32)(unsafe.Add(a, _consts[59]))
	br = 70648
	bs = ly
	bt = lz
aq:
	iz = *(*int64)(unsafe.Add(a, uint32(bt+br)))
	if iz&-8796093022208 != -1618481116086272 {
		dg = bt
		goto ar
	}
	lA = Fn2612(m, base.I32_wrap_i64(iz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(lA)
	iA = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = iA
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iA
	tr = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = tr
	Fn2609(m, bp, bs, v)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, _consts[59]))
	dg = lB
ar:
	dh = bs + 1
	if J != dh {
		br = br + 8
		bs = dh
		bt = dg
		goto aq
	}
ap:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(bp)
	iB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iB
	ts = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = tu
	Fn1487(m, b+4304, b+1376, 1054088, b+1360)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
as:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto z
	}
	lD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(lD-(b+4304)) < 131073 {
		goto z
	}
	Fn935(m, b+4304)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
z:
	di = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[100]))))
	bu = di * 12
	ab = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[101])))
	lF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[102])))
	if uint32(lF) <= uint32(ab) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[101]))) = ab + dj
	lG = *(*int32)(unsafe.Add(a, _consts[103]))
	lH = 37
	*(*uint8)(unsafe.Add(a, uint32(lG+int32(uint32(ab)>>4)))) = uint8(lH)
	j = ab
au:
	lJ = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(lJ+j))) = c
	ac = j + 32
	dk = 0
av:
	dl = 0
	lK = *(*int32)(unsafe.Add(a, _consts[59]))
	dm = lK + ac
	*(*uint8)(unsafe.Add(a, uint32(dm+-16))) = uint8(dl)
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(dm+-24))) = iD
	lL = *(*int32)(unsafe.Add(a, _consts[59]))
	dn = lL + ac
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(dl)
	*(*int64)(unsafe.Add(a, uint32(dn+-8))) = iD
	do = dk + 2
	if 2 != do {
		ac = ac + 32
		dk = do
		goto av
	}
	lM = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(lM+j)+4)) = 2
	ad = e + j
	*(*uint8)(unsafe.Add(a, uint32(ad)+32)) = uint8(iC)
	*(*float64)(unsafe.Add(a, uint32(ad)+24)) = j4
	if uint32(base.I32_wrap_i64(iC)) < 3 {
		goto d
	}
	lN = 0
	dp = *(*int32)(unsafe.Add(a, _consts[124]))
	if dp == lN {
		goto d
	}
	if uint32(j) < uint32(dp) {
		goto aw
	}
	lO = *(*int32)(unsafe.Add(a, _consts[125]))
	dq = int32(uint32(j) >> 5)
	dr = lO + dq&134217472 + dq&224
	tv = *(*int64)(unsafe.Add(a, uint32(dr)))
	tw = *(*int64)(unsafe.Add(a, uint32(dr)+16))
	if tv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(tw^-1) == 0 {
		goto d
	}
aw:
	lP = *(*int32)(unsafe.Add(a, _consts[126]))
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(lP+int32(uint32(j)>>9)))) = uint8(lQ)
d:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	k = f + 3
	dt = Fn2512(m, ds, 6)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, _consts[59]))
	du = dt + lR
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(du))) = k
	lS = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(lS)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(dt)
	lT = 0
	dv = *(*int32)(unsafe.Add(a, _consts[124]))
	if dv == lT {
		goto A
	}
	if uint32(c) < uint32(dv) {
		goto ax
	}
	lU = *(*int32)(unsafe.Add(a, _consts[125]))
	dw = int32(uint32(c) >> 5)
	dx = lU + dw&134217472 + dw&224
	tx = *(*int64)(unsafe.Add(a, uint32(dx)))
	ty = *(*int64)(unsafe.Add(a, uint32(dx)+16))
	if tx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ty^-1) == 0 {
		goto A
	}
ax:
	lV = *(*int32)(unsafe.Add(a, _consts[126]))
	lW = 1
	*(*uint8)(unsafe.Add(a, uint32(lV+int32(uint32(c)>>9)))) = uint8(lW)
A:
	lX = 0
	dy = Fn2512(m, lX, 6)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[59]))
	dz = dy + lY
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dz))) = f + 76
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	j5 = base.F64_convert_i32_u(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = j5
	lZ = 2
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[100]))))
	bv = dA * 12
	ae = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102])))
	if uint32(l1) <= uint32(ae) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101]))) = ae + dB
	l2 = *(*int32)(unsafe.Add(a, _consts[103]))
	l3 = 7
	*(*uint8)(unsafe.Add(a, uint32(l2+int32(uint32(ae)>>4)))) = uint8(l3)
	af = ae
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(af)
	l5 = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = l6 + af
	*(*uint16)(unsafe.Add(a, uint32(ag)+2)) = uint16(lZ)
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(l5)
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 65536
	dC = af + 16
	dD = 2147483647
	if uint32(dC) < uint32(dD) {
		goto aA
	}
	dE = dD
aB:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dE
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = tA
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	ah = e + base.I32_trunc_sat_f64_u(j6)
	l7 = 6
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(l7)
	*(*float64)(unsafe.Add(a, uint32(ah)+24)) = j5
	l8 = 1
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(l8)
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	if dF != 0 {
		goto aC
	}
	l9 = 0
	ma = m.G0
	w = ma - 32
	m.G0 = w
	mb = *(*int32)(unsafe.Add(a, _consts[59]))
	K = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[131])))
	bw = Fn2603(m, K, K)
	a = m.M
	dG = K << 3
	if dG == l9 {
		goto aD
	}
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	mc = *(*int32)(unsafe.Add(a, uint32(bx+bw)+4))
	base.MemoryCopy(m, bx+mc, bx+70704, dG)
aD:
	if K < 1 {
		goto aE
	}
	md = 0
	me = *(*int32)(unsafe.Add(a, _consts[59]))
	by = 70704
	bz = md
	bA = me
aF:
	iE = *(*int64)(unsafe.Add(a, uint32(bA+by)))
	if iE&-8796093022208 != -1618481116086272 {
		dH = bA
		goto aG
	}
	mf = Fn2612(m, base.I32_wrap_i64(iE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(mf)
	iF = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iF
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iF
	tB = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = tB
	Fn2609(m, bw, bz, w)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, _consts[59]))
	dH = mg
aG:
	dI = bz + 1
	if K != dI {
		by = by + 8
		bz = dI
		bA = dH
		goto aF
	}
aE:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bw)
	iG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iG
	tC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = tE
	Fn1487(m, b+4304, b+1344, 1054160, b+1328)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
aH:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto B
	}
	mi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(mi-(b+4304)) < 131073 {
		goto B
	}
	Fn935(m, b+4304)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
B:
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ<<1)+uint32(_consts[100]))))
	bB = dJ * 12
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[101])))
	mk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[102])))
	if uint32(mk) <= uint32(ai) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[101]))) = ai + dK
	ml = *(*int32)(unsafe.Add(a, _consts[103]))
	mm = 37
	*(*uint8)(unsafe.Add(a, uint32(ml+int32(uint32(ai)>>4)))) = uint8(mm)
	l = ai
aJ:
	mo = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(mo+l))) = c
	aj = l + 32
	dL = 0
aK:
	dM = 0
	mp = *(*int32)(unsafe.Add(a, _consts[59]))
	dN = mp + aj
	*(*uint8)(unsafe.Add(a, uint32(dN+-16))) = uint8(dM)
	iI = 0
	*(*int64)(unsafe.Add(a, uint32(dN+-24))) = iI
	mq = *(*int32)(unsafe.Add(a, _consts[59]))
	dO = mq + aj
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(dM)
	*(*int64)(unsafe.Add(a, uint32(dO+-8))) = iI
	dP = dL + 2
	if 2 != dP {
		aj = aj + 32
		dL = dP
		goto aK
	}
	mr = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(mr+l)+4)) = 2
	ak = e + l
	*(*uint8)(unsafe.Add(a, uint32(ak)+32)) = uint8(iH)
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = j6
	if uint32(base.I32_wrap_i64(iH)) < 3 {
		goto e
	}
	ms = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[124]))
	if dQ == ms {
		goto e
	}
	if uint32(l) < uint32(dQ) {
		goto aL
	}
	mt = *(*int32)(unsafe.Add(a, _consts[125]))
	dR = int32(uint32(l) >> 5)
	dS = mt + dR&134217472 + dR&224
	tF = *(*int64)(unsafe.Add(a, uint32(dS)))
	tG = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if tF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(tG^-1) == 0 {
		goto e
	}
aL:
	mu = *(*int32)(unsafe.Add(a, _consts[126]))
	mv = 1
	*(*uint8)(unsafe.Add(a, uint32(mu+int32(uint32(l)>>9)))) = uint8(mv)
e:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(dT)
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	dU = Fn2512(m, dT, 6)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, _consts[59]))
	dV = dU + mw
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dV))) = k
	mx = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(mx)
	j7 = base.F64_convert_i32_u(dU)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = j7
	my = 0
	dW = *(*int32)(unsafe.Add(a, _consts[124]))
	if dW == my {
		goto C
	}
	if uint32(c) < uint32(dW) {
		goto aM
	}
	mz = *(*int32)(unsafe.Add(a, _consts[125]))
	dX = int32(uint32(c) >> 5)
	dY = mz + dX&134217472 + dX&224
	tH = *(*int64)(unsafe.Add(a, uint32(dY)))
	tI = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	if tH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tI^-1) == 0 {
		goto C
	}
aM:
	mA = *(*int32)(unsafe.Add(a, _consts[126]))
	mB = 1
	*(*uint8)(unsafe.Add(a, uint32(mA+int32(uint32(c)>>9)))) = uint8(mB)
C:
	dZ = 0
	d0 = Fn2512(m, dZ, 6)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[59]))
	d1 = d0 + mC
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d1))) = f + 77
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	j8 = base.F64_convert_i32_u(d0)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = j8
	mD = 2
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2<<1)+uint32(_consts[100]))))
	bC = d2 * 12
	al = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[101])))
	mE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[102])))
	if uint32(mE) <= uint32(al) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[101]))) = al + d3
	mF = *(*int32)(unsafe.Add(a, _consts[103]))
	mG = 7
	*(*uint8)(unsafe.Add(a, uint32(mF+int32(uint32(al)>>4)))) = uint8(mG)
	am = al
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(am)
	mI = 0
	mJ = *(*int32)(unsafe.Add(a, _consts[59]))
	an = mJ + am
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(mD)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(mI)
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = 65536
	d4 = am + 16
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto aP
	}
	d6 = d5
aQ:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d6
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = tK
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	ao = e + base.I32_trunc_sat_f64_u(j9)
	mK = 6
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(mK)
	*(*float64)(unsafe.Add(a, uint32(ao)+24)) = j8
	mL = 1
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(mL)
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	if d7 != 0 {
		goto aR
	}
	mM = 0
	mN = m.G0
	x = mN - 32
	m.G0 = x
	mO = *(*int32)(unsafe.Add(a, _consts[59]))
	L = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[133])))
	bD = Fn2603(m, L, L)
	a = m.M
	d8 = L << 3
	if d8 == mM {
		goto aS
	}
	bE = *(*int32)(unsafe.Add(a, _consts[59]))
	mP = *(*int32)(unsafe.Add(a, uint32(bE+bD)+4))
	base.MemoryCopy(m, bE+mP, bE+70864, d8)
aS:
	if L < 1 {
		goto aT
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[59]))
	bF = 70864
	bG = mQ
	bH = mR
aU:
	iJ = *(*int64)(unsafe.Add(a, uint32(bH+bF)))
	if iJ&-8796093022208 != -1618481116086272 {
		d9 = bH
		goto aV
	}
	mS = Fn2612(m, base.I32_wrap_i64(iJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(mS)
	iK = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iK
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iK
	tL = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = tL
	Fn2609(m, bD, bG, x)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, _consts[59]))
	d9 = mT
aV:
	ea = bG + 1
	if L != ea {
		bF = bF + 8
		bG = ea
		bH = d9
		goto aU
	}
aT:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bD)
	iL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = tO
	Fn1487(m, b+4304, b+1312, 1054304, b+1296)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
aW:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto D
	}
	mV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(mV-(b+4304)) < 131073 {
		goto D
	}
	Fn935(m, b+4304)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
D:
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[100]))))
	bI = eb * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	mX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[102])))
	if uint32(mX) <= uint32(ap) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101]))) = ap + ec
	mY = *(*int32)(unsafe.Add(a, _consts[103]))
	mZ = 37
	*(*uint8)(unsafe.Add(a, uint32(mY+int32(uint32(ap)>>4)))) = uint8(mZ)
	n = ap
aY:
	m1 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(m1+n))) = c
	aq = n + 32
	ed = 0
aZ:
	ee = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[59]))
	ef = m2 + aq
	*(*uint8)(unsafe.Add(a, uint32(ef+-16))) = uint8(ee)
	iN = 0
	*(*int64)(unsafe.Add(a, uint32(ef+-24))) = iN
	m3 = *(*int32)(unsafe.Add(a, _consts[59]))
	eg = m3 + aq
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(eg+-8))) = iN
	eh = ed + 2
	if 2 != eh {
		aq = aq + 32
		ed = eh
		goto aZ
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(m4+n)+4)) = 2
	ar = e + n
	*(*uint8)(unsafe.Add(a, uint32(ar)+32)) = uint8(iM)
	*(*float64)(unsafe.Add(a, uint32(ar)+24)) = j9
	if uint32(base.I32_wrap_i64(iM)) < 3 {
		goto f
	}
	m5 = 0
	ei = *(*int32)(unsafe.Add(a, _consts[124]))
	if ei == m5 {
		goto f
	}
	if uint32(n) < uint32(ei) {
		goto a0
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[125]))
	ej = int32(uint32(n) >> 5)
	ek = m6 + ej&134217472 + ej&224
	tP = *(*int64)(unsafe.Add(a, uint32(ek)))
	tQ = *(*int64)(unsafe.Add(a, uint32(ek)+16))
	if tP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(tQ^-1) == 0 {
		goto f
	}
a0:
	m7 = *(*int32)(unsafe.Add(a, _consts[126]))
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(m7+int32(uint32(n)>>9)))) = uint8(m8)
f:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+16)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	em = Fn2512(m, el, 6)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, _consts[59]))
	en = em + m9
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(en))) = k
	na = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(na)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(em)
	nb = 0
	eo = *(*int32)(unsafe.Add(a, _consts[124]))
	if eo == nb {
		goto E
	}
	if uint32(c) < uint32(eo) {
		goto a1
	}
	nc = *(*int32)(unsafe.Add(a, _consts[125]))
	ep = int32(uint32(c) >> 5)
	eq = nc + ep&134217472 + ep&224
	tR = *(*int64)(unsafe.Add(a, uint32(eq)))
	tS = *(*int64)(unsafe.Add(a, uint32(eq)+16))
	if tR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(tS^-1) == 0 {
		goto E
	}
a1:
	nd = *(*int32)(unsafe.Add(a, _consts[126]))
	ne = 1
	*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(c)>>9)))) = uint8(ne)
E:
	nf = 0
	er = Fn2512(m, nf, 6)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, _consts[59]))
	es = er + ng
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(es))) = f + 79
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	ka = base.F64_convert_i32_u(er)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ka
	nh = 2
	et = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(et<<1)+uint32(_consts[100]))))
	bJ = et * 12
	as = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[101])))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[102])))
	if uint32(ni) <= uint32(as) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[101]))) = as + eu
	nj = *(*int32)(unsafe.Add(a, _consts[103]))
	nk = 7
	*(*uint8)(unsafe.Add(a, uint32(nj+int32(uint32(as)>>4)))) = uint8(nk)
	at = as
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(at)
	nm = 0
	nn = *(*int32)(unsafe.Add(a, _consts[59]))
	au = nn + at
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(nh)
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(nm)
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 65536
	ev = at + 16
	ew = 2147483647
	if uint32(ev) < uint32(ew) {
		goto a4
	}
	ex = ew
a5:
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ex
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = tU
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	av = e + base.I32_trunc_sat_f64_u(kb)
	no = 6
	*(*uint8)(unsafe.Add(a, uint32(av)+16)) = uint8(no)
	*(*float64)(unsafe.Add(a, uint32(av)+24)) = ka
	np = 1
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(np)
	ey = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	if ey != 0 {
		goto a6
	}
	nq = 0
	nr = m.G0
	y = nr - 32
	m.G0 = y
	ns = *(*int32)(unsafe.Add(a, _consts[59]))
	N = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[135])))
	bK = Fn2603(m, N, N)
	a = m.M
	ez = N << 3
	if ez == nq {
		goto a7
	}
	bL = *(*int32)(unsafe.Add(a, _consts[59]))
	nt = *(*int32)(unsafe.Add(a, uint32(bL+bK)+4))
	base.MemoryCopy(m, bL+nt, bL+70928, ez)
a7:
	if N < 1 {
		goto a8
	}
	nu = 0
	nv = *(*int32)(unsafe.Add(a, _consts[59]))
	bM = 70928
	bN = nu
	bO = nv
a9:
	iO = *(*int64)(unsafe.Add(a, uint32(bO+bM)))
	if iO&-8796093022208 != -1618481116086272 {
		eA = bO
		goto ba
	}
	nw = Fn2612(m, base.I32_wrap_i64(iO))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(nw)
	iP = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = iP
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = iP
	tV = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = tV
	Fn2609(m, bK, bN, y)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, _consts[59]))
	eA = nx
ba:
	eB = bN + 1
	if N != eB {
		bM = bM + 8
		bN = eB
		bO = eA
		goto a9
	}
a8:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(bK)
	iQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iQ
	tW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = tY
	Fn1487(m, b+4304, b+1280, 1054376, b+1264)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
bb:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(nz-(b+4304)) < 131073 {
		goto F
	}
	Fn935(m, b+4304)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
F:
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[100]))))
	bP = eC * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[101])))
	nB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[102])))
	if uint32(nB) <= uint32(aw) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[101]))) = aw + eD
	nC = *(*int32)(unsafe.Add(a, _consts[103]))
	nD = 37
	*(*uint8)(unsafe.Add(a, uint32(nC+int32(uint32(aw)>>4)))) = uint8(nD)
	o = aw
bd:
	nF = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(nF+o))) = c
	ax = o + 32
	eE = 0
be:
	eF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[59]))
	eG = nG + ax
	*(*uint8)(unsafe.Add(a, uint32(eG+-16))) = uint8(eF)
	iS = 0
	*(*int64)(unsafe.Add(a, uint32(eG+-24))) = iS
	nH = *(*int32)(unsafe.Add(a, _consts[59]))
	eH = nH + ax
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(eF)
	*(*int64)(unsafe.Add(a, uint32(eH+-8))) = iS
	eI = eE + 2
	if 2 != eI {
		ax = ax + 32
		eE = eI
		goto be
	}
	nI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(nI+o)+4)) = 2
	ay = e + o
	*(*uint8)(unsafe.Add(a, uint32(ay)+32)) = uint8(iR)
	*(*float64)(unsafe.Add(a, uint32(ay)+24)) = kb
	if uint32(base.I32_wrap_i64(iR)) < 3 {
		goto g
	}
	nJ = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[124]))
	if eJ == nJ {
		goto g
	}
	if uint32(o) < uint32(eJ) {
		goto bf
	}
	nK = *(*int32)(unsafe.Add(a, _consts[125]))
	eK = int32(uint32(o) >> 5)
	eL = nK + eK&134217472 + eK&224
	tZ = *(*int64)(unsafe.Add(a, uint32(eL)))
	t0 = *(*int64)(unsafe.Add(a, uint32(eL)+16))
	if tZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(t0^-1) == 0 {
		goto g
	}
bf:
	nL = *(*int32)(unsafe.Add(a, _consts[126]))
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(nL+int32(uint32(o)>>9)))) = uint8(nM)
g:
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+16)) = uint8(eM)
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	eN = Fn2512(m, eM, 6)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, _consts[59]))
	eO = eN + nN
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(eO))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(eN)
	eP = 0
	eQ = Fn2512(m, eP, 6)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, _consts[59]))
	eR = eQ + nO
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eR))) = f + 80
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	kc = base.F64_convert_i32_u(eQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = kc
	nP = 2
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(eS<<1)+uint32(_consts[100]))))
	bQ = eS * 12
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[102])))
	if uint32(nQ) <= uint32(az) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101]))) = az + eT
	nR = *(*int32)(unsafe.Add(a, _consts[103]))
	nS = 7
	*(*uint8)(unsafe.Add(a, uint32(nR+int32(uint32(az)>>4)))) = uint8(nS)
	aA = az
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(aA)
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = nV + aA
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(nP)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(nU)
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 65536
	eU = aA + 16
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto bi
	}
	eW = eV
bj:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = eW
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = t2
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aC = e + base.I32_trunc_sat_f64_u(kd)
	nW = 6
	*(*uint8)(unsafe.Add(a, uint32(aC)+16)) = uint8(nW)
	*(*float64)(unsafe.Add(a, uint32(aC)+24)) = kc
	nX = 1
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(nX)
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	if eX != 0 {
		goto bk
	}
	nY = 0
	nZ = m.G0
	z = nZ - 32
	m.G0 = z
	n0 = *(*int32)(unsafe.Add(a, _consts[59]))
	O = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[137])))
	bR = Fn2603(m, O, O)
	a = m.M
	eY = O << 3
	if eY == nY {
		goto bl
	}
	bS = *(*int32)(unsafe.Add(a, _consts[59]))
	n1 = *(*int32)(unsafe.Add(a, uint32(bS+bR)+4))
	base.MemoryCopy(m, bS+n1, bS+71952, eY)
bl:
	if O < 1 {
		goto bm
	}
	n2 = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[59]))
	bT = 71952
	bU = n2
	bV = n3
bn:
	iT = *(*int64)(unsafe.Add(a, uint32(bV+bT)))
	if iT&-8796093022208 != -1618481116086272 {
		eZ = bV
		goto bo
	}
	n4 = Fn2612(m, base.I32_wrap_i64(iT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_convert_i32_u(n4)
	iU = 72
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = iU
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = iU
	t3 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = t3
	Fn2609(m, bR, bU, z)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, _consts[59]))
	eZ = n5
bo:
	e0 = bU + 1
	if O != e0 {
		bT = bT + 8
		bU = e0
		bV = eZ
		goto bn
	}
bm:
	m.G0 = z + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bR)
	iV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iV
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = t6
	Fn1487(m, b+4304, b+1248, 1054664, b+1232)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
bp:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto G
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n7-(b+4304)) < 131073 {
		goto G
	}
	Fn935(m, b+4304)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
G:
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1<<1)+uint32(_consts[100]))))
	bW = e1 * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[101])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[102])))
	if uint32(n9) <= uint32(aD) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[101]))) = aD + e2
	oa = *(*int32)(unsafe.Add(a, _consts[103]))
	ob = 37
	*(*uint8)(unsafe.Add(a, uint32(oa+int32(uint32(aD)>>4)))) = uint8(ob)
	p = aD
br:
	od = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(od+p))) = c
	aE = p + 32
	e3 = 0
bs:
	e4 = 0
	oe = *(*int32)(unsafe.Add(a, _consts[59]))
	e5 = oe + aE
	*(*uint8)(unsafe.Add(a, uint32(e5+-16))) = uint8(e4)
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(e5+-24))) = iX
	of = *(*int32)(unsafe.Add(a, _consts[59]))
	e6 = of + aE
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e4)
	*(*int64)(unsafe.Add(a, uint32(e6+-8))) = iX
	e7 = e3 + 2
	if 2 != e7 {
		aE = aE + 32
		e3 = e7
		goto bs
	}
	og = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(og+p)+4)) = 2
	aF = e + p
	*(*uint8)(unsafe.Add(a, uint32(aF)+32)) = uint8(iW)
	*(*float64)(unsafe.Add(a, uint32(aF)+24)) = kd
	if uint32(base.I32_wrap_i64(iW)) < 3 {
		goto h
	}
	oh = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[124]))
	if e8 == oh {
		goto h
	}
	if uint32(p) < uint32(e8) {
		goto bt
	}
	oi = *(*int32)(unsafe.Add(a, _consts[125]))
	e9 = int32(uint32(p) >> 5)
	fa = oi + e9&134217472 + e9&224
	t7 = *(*int64)(unsafe.Add(a, uint32(fa)))
	t8 = *(*int64)(unsafe.Add(a, uint32(fa)+16))
	if t7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(t8^-1) == 0 {
		goto h
	}
bt:
	oj = *(*int32)(unsafe.Add(a, _consts[126]))
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(oj+int32(uint32(p)>>9)))) = uint8(ok)
h:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+16)) = uint8(fb)
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	fc = Fn2512(m, fb, 6)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, _consts[59]))
	fd = fc + ol
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(fd))) = k
	om = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(om)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(fc)
	on = 0
	fe = *(*int32)(unsafe.Add(a, _consts[124]))
	if fe == on {
		goto H
	}
	if uint32(c) < uint32(fe) {
		goto bu
	}
	oo = *(*int32)(unsafe.Add(a, _consts[125]))
	ff = int32(uint32(c) >> 5)
	fg = oo + ff&134217472 + ff&224
	t9 = *(*int64)(unsafe.Add(a, uint32(fg)))
	ua = *(*int64)(unsafe.Add(a, uint32(fg)+16))
	if t9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ua^-1) == 0 {
		goto H
	}
bu:
	op = *(*int32)(unsafe.Add(a, _consts[126]))
	oq = 1
	*(*uint8)(unsafe.Add(a, uint32(op+int32(uint32(c)>>9)))) = uint8(oq)
H:
	or = 0
	fh = Fn2512(m, or, 6)
	a = m.M
	os = *(*int32)(unsafe.Add(a, _consts[59]))
	fi = fh + os
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fi))) = f + 105
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	ke = base.F64_convert_i32_u(fh)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ke
	ot = 2
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[100]))))
	bX = fj * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[101])))
	ou = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	if uint32(ou) <= uint32(aG) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[101]))) = aG + fk
	ov = *(*int32)(unsafe.Add(a, _consts[103]))
	ow = 7
	*(*uint8)(unsafe.Add(a, uint32(ov+int32(uint32(aG)>>4)))) = uint8(ow)
	aH = aG
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(aH)
	oy = 0
	oz = *(*int32)(unsafe.Add(a, _consts[59]))
	aI = oz + aH
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(ot)
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(oy)
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = 65536
	fl = aH + 16
	fm = 2147483647
	if uint32(fl) < uint32(fm) {
		goto bx
	}
	fn = fm
by:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fn
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = uc
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aJ = e + base.I32_trunc_sat_f64_u(kf)
	oA = 6
	*(*uint8)(unsafe.Add(a, uint32(aJ)+16)) = uint8(oA)
	*(*float64)(unsafe.Add(a, uint32(aJ)+24)) = ke
	oB = 1
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(oB)
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	if fo != 0 {
		goto bz
	}
	oC = 0
	oD = m.G0
	A = oD - 32
	m.G0 = A
	oE = *(*int32)(unsafe.Add(a, _consts[59]))
	P = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[139])))
	bY = Fn2603(m, P, P)
	a = m.M
	fp = P << 3
	if fp == oC {
		goto bA
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[59]))
	oF = *(*int32)(unsafe.Add(a, uint32(bZ+bY)+4))
	base.MemoryCopy(m, bZ+oF, bZ+72016, fp)
bA:
	if P < 1 {
		goto bB
	}
	oG = 0
	oH = *(*int32)(unsafe.Add(a, _consts[59]))
	b0 = 72016
	b1 = oG
	b2 = oH
bC:
	iY = *(*int64)(unsafe.Add(a, uint32(b2+b0)))
	if iY&-8796093022208 != -1618481116086272 {
		fq = b2
		goto bD
	}
	oI = Fn2612(m, base.I32_wrap_i64(iY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(oI)
	iZ = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = iZ
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = iZ
	ud = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = ud
	Fn2609(m, bY, b1, A)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, _consts[59]))
	fq = oJ
bD:
	fr = b1 + 1
	if P != fr {
		b0 = b0 + 8
		b1 = fr
		b2 = fq
		goto bC
	}
bB:
	m.G0 = A + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bY)
	i0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i0
	ue = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ug
	Fn1487(m, b+4304, b+1216, 1054736, b+1200)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
bE:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto I
	}
	oL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(oL-(b+4304)) < 131073 {
		goto I
	}
	Fn935(m, b+4304)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
I:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(fs<<1)+uint32(_consts[100]))))
	b3 = fs * 12
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[101])))
	oN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102])))
	if uint32(oN) <= uint32(aK) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[101]))) = aK + ft
	oO = *(*int32)(unsafe.Add(a, _consts[103]))
	oP = 37
	*(*uint8)(unsafe.Add(a, uint32(oO+int32(uint32(aK)>>4)))) = uint8(oP)
	q = aK
bG:
	oR = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(oR+q))) = c
	aL = q + 32
	fu = 0
bH:
	fv = 0
	oS = *(*int32)(unsafe.Add(a, _consts[59]))
	fw = oS + aL
	*(*uint8)(unsafe.Add(a, uint32(fw+-16))) = uint8(fv)
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(fw+-24))) = i2
	oT = *(*int32)(unsafe.Add(a, _consts[59]))
	fx = oT + aL
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(fx+-8))) = i2
	fy = fu + 2
	if 2 != fy {
		aL = aL + 32
		fu = fy
		goto bH
	}
	oU = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(oU+q)+4)) = 2
	aM = e + q
	*(*uint8)(unsafe.Add(a, uint32(aM)+32)) = uint8(i1)
	*(*float64)(unsafe.Add(a, uint32(aM)+24)) = kf
	if uint32(base.I32_wrap_i64(i1)) < 3 {
		goto i
	}
	oV = 0
	fz = *(*int32)(unsafe.Add(a, _consts[124]))
	if fz == oV {
		goto i
	}
	if uint32(q) < uint32(fz) {
		goto bI
	}
	oW = *(*int32)(unsafe.Add(a, _consts[125]))
	fA = int32(uint32(q) >> 5)
	fB = oW + fA&134217472 + fA&224
	uh = *(*int64)(unsafe.Add(a, uint32(fB)))
	ui = *(*int64)(unsafe.Add(a, uint32(fB)+16))
	if uh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(ui^-1) == 0 {
		goto i
	}
bI:
	oX = *(*int32)(unsafe.Add(a, _consts[126]))
	oY = 1
	*(*uint8)(unsafe.Add(a, uint32(oX+int32(uint32(q)>>9)))) = uint8(oY)
i:
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+16)) = uint8(fC)
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	fD = Fn2512(m, fC, 6)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[59]))
	fE = fD + oZ
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(fE))) = k
	o0 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(o0)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(fD)
	o1 = 0
	fF = *(*int32)(unsafe.Add(a, _consts[124]))
	if fF == o1 {
		goto J
	}
	if uint32(c) < uint32(fF) {
		goto bJ
	}
	o2 = *(*int32)(unsafe.Add(a, _consts[125]))
	fG = int32(uint32(c) >> 5)
	fH = o2 + fG&134217472 + fG&224
	uj = *(*int64)(unsafe.Add(a, uint32(fH)))
	uk = *(*int64)(unsafe.Add(a, uint32(fH)+16))
	if uj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uk^-1) == 0 {
		goto J
	}
bJ:
	o3 = *(*int32)(unsafe.Add(a, _consts[126]))
	o4 = 1
	*(*uint8)(unsafe.Add(a, uint32(o3+int32(uint32(c)>>9)))) = uint8(o4)
J:
	o5 = 0
	fI = Fn2512(m, o5, 6)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, _consts[59]))
	fJ = fI + o6
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fJ))) = f + 106
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	kg = base.F64_convert_i32_u(fI)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = kg
	o7 = 2
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[100]))))
	b4 = fK * 12
	aN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[101])))
	o8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[102])))
	if uint32(o8) <= uint32(aN) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[101]))) = aN + fL
	o9 = *(*int32)(unsafe.Add(a, _consts[103]))
	pa = 7
	*(*uint8)(unsafe.Add(a, uint32(o9+int32(uint32(aN)>>4)))) = uint8(pa)
	aO = aN
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(aO)
	pc = 0
	pd = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = pd + aO
	*(*uint16)(unsafe.Add(a, uint32(aP)+2)) = uint16(o7)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(pc)
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = 65536
	fM = aO + 16
	fN = 2147483647
	if uint32(fM) < uint32(fN) {
		goto bM
	}
	fO = fN
bN:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fO
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = um
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aQ = e + base.I32_trunc_sat_f64_u(kh)
	pe = 6
	*(*uint8)(unsafe.Add(a, uint32(aQ)+16)) = uint8(pe)
	*(*float64)(unsafe.Add(a, uint32(aQ)+24)) = kg
	pf = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(pf)
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	if fP != 0 {
		goto bO
	}
	pg = 0
	ph = m.G0
	B = ph - 32
	m.G0 = B
	pi = *(*int32)(unsafe.Add(a, _consts[59]))
	Q = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[141])))
	b5 = Fn2603(m, Q, Q)
	a = m.M
	fQ = Q << 3
	if fQ == pg {
		goto bP
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[59]))
	pj = *(*int32)(unsafe.Add(a, uint32(b6+b5)+4))
	base.MemoryCopy(m, b6+pj, b6+73632, fQ)
bP:
	if Q < 1 {
		goto bQ
	}
	pk = 0
	pl = *(*int32)(unsafe.Add(a, _consts[59]))
	b7 = 73632
	b8 = pk
	b9 = pl
bR:
	i3 = *(*int64)(unsafe.Add(a, uint32(b9+b7)))
	if i3&-8796093022208 != -1618481116086272 {
		fR = b9
		goto bS
	}
	pm = Fn2612(m, base.I32_wrap_i64(i3))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = base.F64_convert_i32_u(pm)
	i4 = 72
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = i4
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = i4
	un = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = un
	Fn2609(m, b5, b8, B)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, _consts[59]))
	fR = pn
bS:
	fS = b8 + 1
	if Q != fS {
		b7 = b7 + 8
		b8 = fS
		b9 = fR
		goto bR
	}
bQ:
	m.G0 = B + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(b5)
	i5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i5
	uo = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = uq
	Fn1487(m, b+4304, b+1184, 1055456, b+1168)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
bT:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto K
	}
	pp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(pp-(b+4304)) < 131073 {
		goto K
	}
	Fn935(m, b+4304)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
K:
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT<<1)+uint32(_consts[100]))))
	ca = fT * 12
	aR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101])))
	pr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	if uint32(pr) <= uint32(aR) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[101]))) = aR + fU
	ps = *(*int32)(unsafe.Add(a, _consts[103]))
	pt = 37
	*(*uint8)(unsafe.Add(a, uint32(ps+int32(uint32(aR)>>4)))) = uint8(pt)
	r = aR
bV:
	pv = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(pv+r))) = c
	aS = r + 32
	fV = 0
bW:
	fW = 0
	pw = *(*int32)(unsafe.Add(a, _consts[59]))
	fX = pw + aS
	*(*uint8)(unsafe.Add(a, uint32(fX+-16))) = uint8(fW)
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(fX+-24))) = i7
	px = *(*int32)(unsafe.Add(a, _consts[59]))
	fY = px + aS
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(fW)
	*(*int64)(unsafe.Add(a, uint32(fY+-8))) = i7
	fZ = fV + 2
	if 2 != fZ {
		aS = aS + 32
		fV = fZ
		goto bW
	}
	py = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(py+r)+4)) = 2
	aT = e + r
	*(*uint8)(unsafe.Add(a, uint32(aT)+32)) = uint8(i6)
	*(*float64)(unsafe.Add(a, uint32(aT)+24)) = kh
	if uint32(base.I32_wrap_i64(i6)) < 3 {
		goto j
	}
	pz = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[124]))
	if f0 == pz {
		goto j
	}
	if uint32(r) < uint32(f0) {
		goto bX
	}
	pA = *(*int32)(unsafe.Add(a, _consts[125]))
	f1 = int32(uint32(r) >> 5)
	f2 = pA + f1&134217472 + f1&224
	ur = *(*int64)(unsafe.Add(a, uint32(f2)))
	us = *(*int64)(unsafe.Add(a, uint32(f2)+16))
	if ur&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(us^-1) == 0 {
		goto j
	}
bX:
	pB = *(*int32)(unsafe.Add(a, _consts[126]))
	pC = 1
	*(*uint8)(unsafe.Add(a, uint32(pB+int32(uint32(r)>>9)))) = uint8(pC)
j:
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+16)) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 0
	f4 = Fn2512(m, f3, 6)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, _consts[59]))
	f5 = f4 + pD
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f5))) = k
	pE = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(pE)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(f4)
	pF = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[124]))
	if f6 == pF {
		goto L
	}
	if uint32(c) < uint32(f6) {
		goto bY
	}
	pG = *(*int32)(unsafe.Add(a, _consts[125]))
	f7 = int32(uint32(c) >> 5)
	f8 = pG + f7&134217472 + f7&224
	ut = *(*int64)(unsafe.Add(a, uint32(f8)))
	uu = *(*int64)(unsafe.Add(a, uint32(f8)+16))
	if ut&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uu^-1) == 0 {
		goto L
	}
bY:
	pH = *(*int32)(unsafe.Add(a, _consts[126]))
	pI = 1
	*(*uint8)(unsafe.Add(a, uint32(pH+int32(uint32(c)>>9)))) = uint8(pI)
L:
	pJ = 0
	f9 = Fn2512(m, pJ, 6)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, _consts[59]))
	ga = f9 + pK
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ga))) = f + 125
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	ki = base.F64_convert_i32_u(f9)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ki
	pL = 2
	gb = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb<<1)+uint32(_consts[100]))))
	cb = gb * 12
	aU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101])))
	pM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[102])))
	if uint32(pM) <= uint32(aU) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[101]))) = aU + gc
	pN = *(*int32)(unsafe.Add(a, _consts[103]))
	pO = 7
	*(*uint8)(unsafe.Add(a, uint32(pN+int32(uint32(aU)>>4)))) = uint8(pO)
	aV = aU
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(aV)
	pQ = 0
	pR = *(*int32)(unsafe.Add(a, _consts[59]))
	aW = pR + aV
	*(*uint16)(unsafe.Add(a, uint32(aW)+2)) = uint16(pL)
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(pQ)
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = 65536
	gd = aV + 16
	ge = 2147483647
	if uint32(gd) < uint32(ge) {
		goto b1
	}
	gf = ge
b2:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = gf
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = uw
	kj = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aX = e + base.I32_trunc_sat_f64_u(kj)
	pS = 6
	*(*uint8)(unsafe.Add(a, uint32(aX)+16)) = uint8(pS)
	*(*float64)(unsafe.Add(a, uint32(aX)+24)) = ki
	pT = 1
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(pT)
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	if gg != 0 {
		goto b3
	}
	pU = 0
	pV = m.G0
	C = pV - 32
	m.G0 = C
	pW = *(*int32)(unsafe.Add(a, _consts[59]))
	R = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[143])))
	cc = Fn2603(m, R, R)
	a = m.M
	gh = R << 3
	if gh == pU {
		goto b4
	}
	cd = *(*int32)(unsafe.Add(a, _consts[59]))
	pX = *(*int32)(unsafe.Add(a, uint32(cd+cc)+4))
	base.MemoryCopy(m, cd+pX, cd+73752, gh)
b4:
	if R < 1 {
		goto b5
	}
	pY = 0
	pZ = *(*int32)(unsafe.Add(a, _consts[59]))
	ce = 73752
	cf = pY
	cg = pZ
b6:
	i8 = *(*int64)(unsafe.Add(a, uint32(cg+ce)))
	if i8&-8796093022208 != -1618481116086272 {
		gi = cg
		goto b7
	}
	p0 = Fn2612(m, base.I32_wrap_i64(i8))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = base.F64_convert_i32_u(p0)
	i9 = 72
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = i9
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = i9
	ux = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = ux
	Fn2609(m, cc, cf, C)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, _consts[59]))
	gi = p1
b7:
	gj = cf + 1
	if R != gj {
		ce = ce + 8
		cf = gj
		cg = gi
		goto b6
	}
b5:
	m.G0 = C + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(cc)
	ja = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ja
	uy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = uA
	Fn1487(m, b+4304, b+1152, 1055600, b+1136)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
b8:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto M
	}
	p3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p3-(b+4304)) < 131073 {
		goto M
	}
	Fn935(m, b+4304)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
M:
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(gk<<1)+uint32(_consts[100]))))
	ch = gk * 12
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[101])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[102])))
	if uint32(p5) <= uint32(aY) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[101]))) = aY + gl
	p6 = *(*int32)(unsafe.Add(a, _consts[103]))
	p7 = 37
	*(*uint8)(unsafe.Add(a, uint32(p6+int32(uint32(aY)>>4)))) = uint8(p7)
	s = aY
ca:
	p9 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(p9+s))) = c
	aZ = s + 32
	gm = 0
cb:
	gn = 0
	qa = *(*int32)(unsafe.Add(a, _consts[59]))
	gp = qa + aZ
	*(*uint8)(unsafe.Add(a, uint32(gp+-16))) = uint8(gn)
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(gp+-24))) = jc
	qb = *(*int32)(unsafe.Add(a, _consts[59]))
	gq = qb + aZ
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(gn)
	*(*int64)(unsafe.Add(a, uint32(gq+-8))) = jc
	gr = gm + 2
	if 2 != gr {
		aZ = aZ + 32
		gm = gr
		goto cb
	}
	qc = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(qc+s)+4)) = 2
	a0 = e + s
	*(*uint8)(unsafe.Add(a, uint32(a0)+32)) = uint8(jb)
	*(*float64)(unsafe.Add(a, uint32(a0)+24)) = kj
	if uint32(base.I32_wrap_i64(jb)) < 3 {
		goto k
	}
	qd = 0
	gs = *(*int32)(unsafe.Add(a, _consts[124]))
	if gs == qd {
		goto k
	}
	if uint32(s) < uint32(gs) {
		goto cc
	}
	qe = *(*int32)(unsafe.Add(a, _consts[125]))
	gt = int32(uint32(s) >> 5)
	gu = qe + gt&134217472 + gt&224
	uB = *(*int64)(unsafe.Add(a, uint32(gu)))
	uC = *(*int64)(unsafe.Add(a, uint32(gu)+16))
	if uB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(s)>>4)))%64))&(uC^-1) == 0 {
		goto k
	}
cc:
	qf = *(*int32)(unsafe.Add(a, _consts[126]))
	qg = 1
	*(*uint8)(unsafe.Add(a, uint32(qf+int32(uint32(s)>>9)))) = uint8(qg)
k:
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+16)) = uint8(gv)
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 0
	gw = Fn2512(m, gv, 6)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, _consts[59]))
	gx = gw + qh
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(gx))) = k
	qi = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(qi)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(gw)
	qj = 0
	gy = *(*int32)(unsafe.Add(a, _consts[124]))
	if gy == qj {
		goto N
	}
	if uint32(c) < uint32(gy) {
		goto cd
	}
	qk = *(*int32)(unsafe.Add(a, _consts[125]))
	gz = int32(uint32(c) >> 5)
	gA = qk + gz&134217472 + gz&224
	uD = *(*int64)(unsafe.Add(a, uint32(gA)))
	uE = *(*int64)(unsafe.Add(a, uint32(gA)+16))
	if uD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uE^-1) == 0 {
		goto N
	}
cd:
	ql = *(*int32)(unsafe.Add(a, _consts[126]))
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(ql+int32(uint32(c)>>9)))) = uint8(qm)
N:
	qn = 0
	gB = Fn2512(m, qn, 6)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, _consts[59]))
	gC = gB + qo
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gC))) = f + 127
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	kk = base.F64_convert_i32_u(gB)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = kk
	qp = 2
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD<<1)+uint32(_consts[100]))))
	ci = gD * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[101])))
	qq = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[102])))
	if uint32(qq) <= uint32(a1) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[101]))) = a1 + gE
	qr = *(*int32)(unsafe.Add(a, _consts[103]))
	qs = 7
	*(*uint8)(unsafe.Add(a, uint32(qr+int32(uint32(a1)>>4)))) = uint8(qs)
	a2 = a1
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(a2)
	qu = 0
	qv = *(*int32)(unsafe.Add(a, _consts[59]))
	a3 = qv + a2
	*(*uint16)(unsafe.Add(a, uint32(a3)+2)) = uint16(qp)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(qu)
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = 65536
	gF = a2 + 16
	gG = 2147483647
	if uint32(gF) < uint32(gG) {
		goto cg
	}
	gH = gG
ch:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = gH
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = uG
	kl = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	a4 = e + base.I32_trunc_sat_f64_u(kl)
	qw = 6
	*(*uint8)(unsafe.Add(a, uint32(a4)+16)) = uint8(qw)
	*(*float64)(unsafe.Add(a, uint32(a4)+24)) = kk
	qx = 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(qx)
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	if gI != 0 {
		goto ci
	}
	qy = 0
	qz = m.G0
	D = qz - 32
	m.G0 = D
	qA = *(*int32)(unsafe.Add(a, _consts[59]))
	S = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[145])))
	cj = Fn2603(m, S, S)
	a = m.M
	gJ = S << 3
	if gJ == qy {
		goto cj
	}
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	qB = *(*int32)(unsafe.Add(a, uint32(ck+cj)+4))
	base.MemoryCopy(m, ck+qB, ck+106320, gJ)
cj:
	if S < 1 {
		goto ck
	}
	qC = 0
	qD = *(*int32)(unsafe.Add(a, _consts[59]))
	cl = 106320
	cm = qC
	cn = qD
cl:
	jd = *(*int64)(unsafe.Add(a, uint32(cn+cl)))
	if jd&-8796093022208 != -1618481116086272 {
		gK = cn
		goto cm
	}
	qE = Fn2612(m, base.I32_wrap_i64(jd))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = base.F64_convert_i32_u(qE)
	je = 72
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = je
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = je
	uH = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = uH
	Fn2609(m, cj, cm, D)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, _consts[59]))
	gK = qF
cm:
	gL = cm + 1
	if S != gL {
		cl = cl + 8
		cm = gL
		cn = gK
		goto cl
	}
ck:
	m.G0 = D + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cj)
	jf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jf
	uI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = uK
	Fn1487(m, b+4304, b+1120, 1068992, b+1104)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
cn:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto O
	}
	qH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(qH-(b+4304)) < 131073 {
		goto O
	}
	Fn935(m, b+4304)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
O:
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(gM<<1)+uint32(_consts[100]))))
	co = gM * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	qJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	if uint32(qJ) <= uint32(a5) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101]))) = a5 + gN
	qK = *(*int32)(unsafe.Add(a, _consts[103]))
	qL = 37
	*(*uint8)(unsafe.Add(a, uint32(qK+int32(uint32(a5)>>4)))) = uint8(qL)
	t = a5
cp:
	qN = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(qN+t))) = c
	a6 = t + 32
	gO = 0
cq:
	gP = 0
	qO = *(*int32)(unsafe.Add(a, _consts[59]))
	gQ = qO + a6
	*(*uint8)(unsafe.Add(a, uint32(gQ+-16))) = uint8(gP)
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(gQ+-24))) = jh
	qP = *(*int32)(unsafe.Add(a, _consts[59]))
	gR = qP + a6
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(gP)
	*(*int64)(unsafe.Add(a, uint32(gR+-8))) = jh
	gS = gO + 2
	if 2 != gS {
		a6 = a6 + 32
		gO = gS
		goto cq
	}
	qQ = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(qQ+t)+4)) = 2
	a7 = e + t
	*(*uint8)(unsafe.Add(a, uint32(a7)+32)) = uint8(jg)
	*(*float64)(unsafe.Add(a, uint32(a7)+24)) = kl
	if uint32(base.I32_wrap_i64(jg)) < 3 {
		goto l
	}
	qR = 0
	gT = *(*int32)(unsafe.Add(a, _consts[124]))
	if gT == qR {
		goto l
	}
	if uint32(t) < uint32(gT) {
		goto cr
	}
	qS = *(*int32)(unsafe.Add(a, _consts[125]))
	gU = int32(uint32(t) >> 5)
	gV = qS + gU&134217472 + gU&224
	uL = *(*int64)(unsafe.Add(a, uint32(gV)))
	uM = *(*int64)(unsafe.Add(a, uint32(gV)+16))
	if uL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(uM^-1) == 0 {
		goto l
	}
cr:
	qT = *(*int32)(unsafe.Add(a, _consts[126]))
	qU = 1
	*(*uint8)(unsafe.Add(a, uint32(qT+int32(uint32(t)>>9)))) = uint8(qU)
l:
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+16)) = uint8(gW)
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	gX = Fn2512(m, gW, 6)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, _consts[59]))
	gY = gX + qV
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(gY))) = k
	qW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(qW)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(gX)
	qX = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[124]))
	if gZ == qX {
		goto P
	}
	if uint32(c) < uint32(gZ) {
		goto cs
	}
	qY = *(*int32)(unsafe.Add(a, _consts[125]))
	g0 = int32(uint32(c) >> 5)
	g1 = qY + g0&134217472 + g0&224
	uN = *(*int64)(unsafe.Add(a, uint32(g1)))
	uO = *(*int64)(unsafe.Add(a, uint32(g1)+16))
	if uN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(uO^-1) == 0 {
		goto P
	}
cs:
	qZ = *(*int32)(unsafe.Add(a, _consts[126]))
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(qZ+int32(uint32(c)>>9)))) = uint8(q0)
P:
	q1 = 0
	g2 = Fn2512(m, q1, 6)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, _consts[59]))
	g3 = g2 + q2
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g3))) = f + 882
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	km = base.F64_convert_i32_u(g2)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = km
	q3 = 2
	g4 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g4<<1)+uint32(_consts[100]))))
	cp = g4 * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101])))
	q4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[102])))
	if uint32(q4) <= uint32(a8) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[101]))) = a8 + g5
	q5 = *(*int32)(unsafe.Add(a, _consts[103]))
	q6 = 7
	*(*uint8)(unsafe.Add(a, uint32(q5+int32(uint32(a8)>>4)))) = uint8(q6)
	a9 = a8
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(a9)
	q8 = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[59]))
	ba = q9 + a9
	*(*uint16)(unsafe.Add(a, uint32(ba)+2)) = uint16(q3)
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(q8)
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = 65536
	g6 = a9 + 16
	g7 = 2147483647
	if uint32(g6) < uint32(g7) {
		goto cv
	}
	g8 = g7
cw:
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = g8
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = uQ
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bb = e + base.I32_trunc_sat_f64_u(kn)
	ra = 6
	*(*uint8)(unsafe.Add(a, uint32(bb)+16)) = uint8(ra)
	*(*float64)(unsafe.Add(a, uint32(bb)+24)) = km
	rb = 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(rb)
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	if g9 != 0 {
		goto cx
	}
	rc = 0
	rd = m.G0
	E = rd - 32
	m.G0 = E
	re = *(*int32)(unsafe.Add(a, _consts[59]))
	T = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[147])))
	cq = Fn2603(m, T, T)
	a = m.M
	ha = T << 3
	if ha == rc {
		goto cy
	}
	cr = *(*int32)(unsafe.Add(a, _consts[59]))
	rf = *(*int32)(unsafe.Add(a, uint32(cr+cq)+4))
	base.MemoryCopy(m, cr+rf, cr+106384, ha)
cy:
	if T < 1 {
		goto cz
	}
	rg = 0
	rh = *(*int32)(unsafe.Add(a, _consts[59]))
	cs = 106384
	ct = rg
	cu = rh
cA:
	ji = *(*int64)(unsafe.Add(a, uint32(cu+cs)))
	if ji&-8796093022208 != -1618481116086272 {
		hb = cu
		goto cB
	}
	ri = Fn2612(m, base.I32_wrap_i64(ji))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = base.F64_convert_i32_u(ri)
	jj = 72
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = jj
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = jj
	uR = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = uR
	Fn2609(m, cq, ct, E)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, _consts[59]))
	hb = rj
cB:
	hc = ct + 1
	if T != hc {
		cs = cs + 8
		ct = hc
		cu = hb
		goto cA
	}
cz:
	m.G0 = E + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(cq)
	jk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jk
	uS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = uU
	Fn1487(m, b+4304, b+1088, 1069136, b+1072)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
cC:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 33030144 <= uint32(b+4304) {
		goto Q
	}
	rl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(rl-(b+4304)) < 131073 {
		goto Q
	}
	Fn935(m, b+4304)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
Q:
	hd = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd<<1)+uint32(_consts[100]))))
	cv = hd * 12
	bc = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101])))
	rn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
	if uint32(rn) <= uint32(bc) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[101]))) = bc + he
	ro = *(*int32)(unsafe.Add(a, _consts[103]))
	rp = 37
	*(*uint8)(unsafe.Add(a, uint32(ro+int32(uint32(bc)>>4)))) = uint8(rp)
	u = bc
cE:
	rr = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(rr+u))) = c
	bd = u + 32
	hf = 0
cF:
	hg = 0
	rs = *(*int32)(unsafe.Add(a, _consts[59]))
	hh = rs + bd
	*(*uint8)(unsafe.Add(a, uint32(hh+-16))) = uint8(hg)
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(hh+-24))) = jm
	rt = *(*int32)(unsafe.Add(a, _consts[59]))
	hi = rt + bd
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(hg)
	*(*int64)(unsafe.Add(a, uint32(hi+-8))) = jm
	hj = hf + 2
	if 2 != hj {
		bd = bd + 32
		hf = hj
		goto cF
	}
	ru = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(ru+u)+4)) = 2
	be = e + u
	*(*uint8)(unsafe.Add(a, uint32(be)+32)) = uint8(jl)
	*(*float64)(unsafe.Add(a, uint32(be)+24)) = kn
	if uint32(base.I32_wrap_i64(jl)) < 3 {
		goto m
	}
	rv = 0
	hk = *(*int32)(unsafe.Add(a, _consts[124]))
	if hk == rv {
		goto m
	}
	if uint32(u) < uint32(hk) {
		goto cG
	}
	rw = *(*int32)(unsafe.Add(a, _consts[125]))
	hl = int32(uint32(u) >> 5)
	hm = rw + hl&134217472 + hl&224
	uV = *(*int64)(unsafe.Add(a, uint32(hm)))
	uW = *(*int64)(unsafe.Add(a, uint32(hm)+16))
	if uV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(uW^-1) == 0 {
		goto m
	}
cG:
	rx = *(*int32)(unsafe.Add(a, _consts[126]))
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(rx+int32(uint32(u)>>9)))) = uint8(ry)
m:
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(be)+16)) = uint8(hn)
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = 0
	ho = Fn2512(m, hn, 6)
	a = m.M
	rz = *(*int32)(unsafe.Add(a, _consts[59]))
	hp = ho + rz
	*(*int32)(unsafe.Add(a, uint32(hp)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(hp))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 6
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(ho)
	uX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = uY
	Fn1724(m, b+2240, b+1056, b+1040)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u0
	Fn574(m, b+2160, c, b+1024, b+1008, b+992)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	wH = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = wH
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(jn)
	if uint32(base.I32_wrap_i64(jn)) < 3 {
		goto n
	}
	rC = 0
	hq = *(*int32)(unsafe.Add(a, _consts[124]))
	if hq == rC {
		goto n
	}
	if uint32(c) < uint32(hq) {
		goto cH
	}
	rD = *(*int32)(unsafe.Add(a, _consts[125]))
	hr = int32(uint32(c) >> 5)
	hs = rD + hr&134217472 + hr&224
	u1 = *(*int64)(unsafe.Add(a, uint32(hs)))
	u2 = *(*int64)(unsafe.Add(a, uint32(hs)+16))
	if u1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(u2^-1) == 0 {
		goto n
	}
cH:
	rE = *(*int32)(unsafe.Add(a, _consts[126]))
	rF = 1
	*(*uint8)(unsafe.Add(a, uint32(rE+int32(uint32(c)>>9)))) = uint8(rF)
n:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bl
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bl
	Fn1724(m, b+4304, b+976, b+960)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jp
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jo
	Fn574(m, b+2144, c, b+944, b+928, b+912)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bm
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u6
	Fn1724(m, b+4304, b+896, b+880)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jr
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jq
	Fn574(m, b+4304, c, b+864, b+848, b+832)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	wI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(js)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = wI
	if uint32(base.I32_wrap_i64(js)) < 3 {
		goto o
	}
	rK = 0
	ht = *(*int32)(unsafe.Add(a, _consts[124]))
	if ht == rK {
		goto o
	}
	if uint32(c) < uint32(ht) {
		goto cI
	}
	rL = *(*int32)(unsafe.Add(a, _consts[125]))
	hu = int32(uint32(c) >> 5)
	hv = rL + hu&134217472 + hu&224
	u7 = *(*int64)(unsafe.Add(a, uint32(hv)))
	u8 = *(*int64)(unsafe.Add(a, uint32(hv)+16))
	if u7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(u8^-1) == 0 {
		goto o
	}
cI:
	rM = *(*int32)(unsafe.Add(a, _consts[126]))
	rN = 1
	*(*uint8)(unsafe.Add(a, uint32(rM+int32(uint32(c)>>9)))) = uint8(rN)
o:
	hw = 0
	hx = Fn2512(m, hw, 6)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, _consts[59]))
	hy = hx + rO
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(hy))) = f + 902
	ko = base.F64_convert_i32_u(hx)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = ko
	jt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jt
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u9
	Fn2643(m, b+4304, b+816, 328, 1317248)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = vd
	Fn2643(m, b+4304, b+800, 69048, 1317320)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ju
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ve
	if base.I32_wrap_i64(ju) != 7 {
		goto R
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(jv+-1) {
		goto cJ
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	kq = float64(0)
	if base.F64_gt(kp, kq)|base.F64_lt(kp, kq) != 1 {
		goto p
	}
R:
	vj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = vk
	U = b + 1696
	cw = b + 768
	rT = m.G0
	i = rT - 48
	m.G0 = i
	hz = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if hz == 6 {
		goto cK
	}
	if hz != 33 {
		goto cL
	}
	rU = 0
	hA = *(*int32)(unsafe.Add(a, _consts[59]))
	wJ = *(*float64)(unsafe.Add(a, uint32(cw)))
	cx = hA + base.I32_trunc_sat_f64_u(wJ)
	rV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if rV == rU {
		goto cM
	}
	rW = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if rW != 0 {
		goto cN
	}
cM:
	jy = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = jy
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = jy
b:
	jA = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = jB
	*(*int64)(unsafe.Add(a, uint32(i))) = jB
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = jA
	Fn1252(m, U, i)
	a = m.M
S:
	m.G0 = i + 48
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(jC+-1) {
		goto cO
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ks = float64(0)
	if base.F64_gt(kr, ks)|base.F64_lt(kr, ks) == 1 {
		goto T
	}
U:
	Fn2532(m, 42, 106488)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
Z:
	kC = Fn2534(m, cC, 37)
	a = m.M
	c = kC
	goto aa
aj:
	lp = Fn2534(m, da, 7)
	a = m.M
	Y = lp
	goto ak
al:
	dd = db
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(de)
	goto as
at:
	lI = Fn2534(m, dj, 37)
	a = m.M
	j = lI
	goto au
ay:
	l4 = Fn2534(m, dB, 7)
	a = m.M
	af = l4
	goto az
aA:
	dE = dC
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(ah)+6)) = uint16(dF)
	goto aH
aI:
	mn = Fn2534(m, dK, 37)
	a = m.M
	l = mn
	goto aJ
aN:
	mH = Fn2534(m, d3, 7)
	a = m.M
	am = mH
	goto aO
aP:
	d6 = d4
	goto aQ
aR:
	*(*uint16)(unsafe.Add(a, uint32(ao)+6)) = uint16(d7)
	goto aW
aX:
	m0 = Fn2534(m, ec, 37)
	a = m.M
	n = m0
	goto aY
a2:
	nl = Fn2534(m, eu, 7)
	a = m.M
	at = nl
	goto a3
a4:
	ex = ev
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(av)+6)) = uint16(ey)
	goto bb
bc:
	nE = Fn2534(m, eD, 37)
	a = m.M
	o = nE
	goto bd
bg:
	nT = Fn2534(m, eT, 7)
	a = m.M
	aA = nT
	goto bh
bi:
	eW = eU
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(aC)+6)) = uint16(eX)
	goto bp
bq:
	oc = Fn2534(m, e2, 37)
	a = m.M
	p = oc
	goto br
bv:
	ox = Fn2534(m, fk, 7)
	a = m.M
	aH = ox
	goto bw
bx:
	fn = fl
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(aJ)+6)) = uint16(fo)
	goto bE
bF:
	oQ = Fn2534(m, ft, 37)
	a = m.M
	q = oQ
	goto bG
bK:
	pb = Fn2534(m, fL, 7)
	a = m.M
	aO = pb
	goto bL
bM:
	fO = fM
	goto bN
bO:
	*(*uint16)(unsafe.Add(a, uint32(aQ)+6)) = uint16(fP)
	goto bT
bU:
	pu = Fn2534(m, fU, 37)
	a = m.M
	r = pu
	goto bV
bZ:
	pP = Fn2534(m, gc, 7)
	a = m.M
	aV = pP
	goto b0
b1:
	gf = gd
	goto b2
b3:
	*(*uint16)(unsafe.Add(a, uint32(aX)+6)) = uint16(gg)
	goto b8
b9:
	p8 = Fn2534(m, gl, 37)
	a = m.M
	s = p8
	goto ca
ce:
	qt = Fn2534(m, gE, 7)
	a = m.M
	a2 = qt
	goto cf
cg:
	gH = gF
	goto ch
ci:
	*(*uint16)(unsafe.Add(a, uint32(a4)+6)) = uint16(gI)
	goto cn
co:
	qM = Fn2534(m, gN, 37)
	a = m.M
	t = qM
	goto cp
ct:
	q7 = Fn2534(m, g5, 7)
	a = m.M
	a9 = q7
	goto cu
cv:
	g8 = g6
	goto cw
cx:
	*(*uint16)(unsafe.Add(a, uint32(bb)+6)) = uint16(g9)
	goto cC
cD:
	rq = Fn2534(m, he, 37)
	a = m.M
	u = rq
	goto cE
q:
	Fn2532(m, 42, 106544)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jE
	jF = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jF
	vB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jE
	vD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = vE
	Fn1547(m, b+4304, b+592, b+576, b+560, 0)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	hD = 0
	hE = Fn2512(m, hD, 6)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, _consts[59]))
	hF = hE + r7
	*(*int32)(unsafe.Add(a, uint32(hF)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(hF))) = f + 884
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(hE)
	jG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jG
	jH = 4681030567523778560
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jH
	jI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jI
	vF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = vH
	Fn1295(m, b+4304, b+544, b+528, b+512)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	hG = 0
	hH = Fn2512(m, hG, 6)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, _consts[59]))
	hI = hH + r9
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(hI))) = f + 885
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(hH)
	jJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jJ
	jK = 4679536331221630976
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jK
	jL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jL
	vI = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = vK
	Fn1295(m, b+4304, b+496, b+480, b+464)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	sb = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(sb)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = ko
	sc = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[124]))
	if hJ == sc {
		goto W
	}
	if uint32(c) < uint32(hJ) {
		goto cP
	}
	sd = *(*int32)(unsafe.Add(a, _consts[125]))
	hK = int32(uint32(c) >> 5)
	hL = sd + hK&134217472 + hK&224
	vL = *(*int64)(unsafe.Add(a, uint32(hL)))
	vM = *(*int64)(unsafe.Add(a, uint32(hL)+16))
	if vL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vM^-1) == 0 {
		goto W
	}
cP:
	se = *(*int32)(unsafe.Add(a, _consts[126]))
	sf = 1
	*(*uint8)(unsafe.Add(a, uint32(se+int32(uint32(c)>>9)))) = uint8(sf)
W:
	sg = 0
	hM = Fn2512(m, sg, 6)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, _consts[59]))
	hN = hM + sh
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(hN))) = f + 886
	si = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(si)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = base.F64_convert_i32_u(hM)
	sj = 0
	hO = *(*int32)(unsafe.Add(a, _consts[124]))
	if hO == sj {
		goto X
	}
	if uint32(c) < uint32(hO) {
		goto cQ
	}
	sk = *(*int32)(unsafe.Add(a, _consts[125]))
	hP = int32(uint32(c) >> 5)
	hQ = sk + hP&134217472 + hP&224
	vN = *(*int64)(unsafe.Add(a, uint32(hQ)))
	vO = *(*int64)(unsafe.Add(a, uint32(hQ)+16))
	if vN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vO^-1) == 0 {
		goto X
	}
cQ:
	sl = *(*int32)(unsafe.Add(a, _consts[126]))
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(sl+int32(uint32(c)>>9)))) = uint8(sm)
X:
	sn = 2
	hR = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(hR<<1)+uint32(_consts[100]))))
	cy = hR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[101])))
	so = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[102])))
	if uint32(so) <= uint32(bf) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[101]))) = bf + hS
	sp = *(*int32)(unsafe.Add(a, _consts[103]))
	sq = 7
	*(*uint8)(unsafe.Add(a, uint32(sp+int32(uint32(bf)>>4)))) = uint8(sq)
	bg = bf
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(bg)
	ss = 0
	st = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = st + bg
	*(*uint16)(unsafe.Add(a, uint32(bh)+2)) = uint16(sn)
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(ss)
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = 65536
	hT = bg + 16
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cT
	}
	hV = hU
cU:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = hV
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cA
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vP
	wL = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(cA)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = wL
	if uint32(base.I32_wrap_i64(cA)) < 3 {
		goto r
	}
	su = 0
	hW = *(*int32)(unsafe.Add(a, _consts[124]))
	if hW == su {
		goto r
	}
	if uint32(c) < uint32(hW) {
		goto cV
	}
	sv = *(*int32)(unsafe.Add(a, _consts[125]))
	hX = int32(uint32(c) >> 5)
	hY = sv + hX&134217472 + hX&224
	vQ = *(*int64)(unsafe.Add(a, uint32(hY)))
	vR = *(*int64)(unsafe.Add(a, uint32(hY)+16))
	if vQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(vR^-1) == 0 {
		goto r
	}
cV:
	sw = *(*int32)(unsafe.Add(a, _consts[126]))
	sx = 1
	*(*uint8)(unsafe.Add(a, uint32(sw+int32(uint32(c)>>9)))) = uint8(sx)
r:
	vS = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = vS
	vT = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = vV
	Fn2643(m, b+4304, b+448, 70712, 1318184)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vX
	sz = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if sz == 0 {
		goto cW
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v1
	Fn1562(m, b+4304, b+432, 106808, b+416, 1318256, 1)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = v3
	v4 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = v4
	v5 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v5
	sB = 18
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ<<1)+uint32(_consts[100]))))
	cz = hZ * 12
	bi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101])))
	sC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[102])))
	if uint32(sC) <= uint32(bi) {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101]))) = bi + h0
	sD = *(*int32)(unsafe.Add(a, _consts[103]))
	sE = 72
	*(*uint8)(unsafe.Add(a, uint32(sD+int32(uint32(bi)>>4)))) = uint8(sE)
	h = bi
cY:
	h1 = 0
	sG = *(*int32)(unsafe.Add(a, _consts[59]))
	bj = sG + h
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = sB
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(bj))) = h1
	h2 = 0
	h3 = Fn2512(m, h2, 6)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, _consts[59]))
	h4 = h3 + sH
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(h4))) = f + 887
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(h3)
	jM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jM
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v6
	h5 = 0
	Fn2609(m, h, h5, b+400)
	a = m.M
	h6 = Fn2512(m, h5, 6)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, _consts[59]))
	h7 = h6 + sI
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h7))) = f + 888
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(h6)
	jN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jN
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v7
	Fn2609(m, h, 1, b+384)
	a = m.M
	sJ = 0
	h8 = Fn2512(m, sJ, 6)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, _consts[59]))
	h9 = h8 + sK
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h9))) = f + 890
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(h8)
	jO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jO
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v8
	Fn2609(m, h, 2, b+368)
	a = m.M
	sL = 0
	ia = Fn2512(m, sL, 6)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, _consts[59]))
	ib = ia + sM
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ib))) = f + 891
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ia)
	jP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jP
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v9
	Fn2609(m, h, 3, b+352)
	a = m.M
	wa = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wb
	Fn2643(m, b+4304, b+336, 70416, 1318760)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jQ
	Fn2609(m, h, 4, b+320)
	a = m.M
	wc = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = wd
	Fn2643(m, b+4304, b+304, 70288, 1318832)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jS
	Fn2609(m, h, 5, b+288)
	a = m.M
	we = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wf
	Fn2643(m, b+2096, b+272, 70392, 1318904)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = wh
	Fn2609(m, h, 6, b+256)
	a = m.M
	wi = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wj
	Fn2643(m, b+2080, b+240, 70224, 1318976)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	wk = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wl
	Fn2609(m, h, 7, b+224)
	a = m.M
	wm = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wn
	Fn2643(m, b+2064, b+208, 69504, 1319048)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wp
	Fn2609(m, h, 8, b+192)
	a = m.M
	wq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wr
	Fn2643(m, b+2048, b+176, 70328, 1319120)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wt
	Fn2609(m, h, 9, b+160)
	a = m.M
	sT = 0
	ic = Fn2512(m, sT, 6)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, _consts[59]))
	id = ic + sU
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(id))) = f + 892
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(ic)
	jU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jU
	wu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wu
	Fn2609(m, h, 10, b+144)
	a = m.M
	sV = 0
	ie = Fn2512(m, sV, 6)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, _consts[59]))
	ig = ie + sW
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ig))) = f + 893
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ie)
	jV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jV
	wv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wv
	Fn2609(m, h, 11, b+128)
	a = m.M
	ih = 0
	ii = Fn2512(m, ih, 6)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, _consts[59]))
	ij = ii + sX
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(ij))) = f + 894
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(ii)
	jW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jW
	ww = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ww
	Fn2609(m, h, 12, b+112)
	a = m.M
	ik = 0
	il = Fn2512(m, ik, 6)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, _consts[59]))
	im = il + sY
	*(*int32)(unsafe.Add(a, uint32(im)+4)) = ik
	*(*int32)(unsafe.Add(a, uint32(im))) = f + 896
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(il)
	jX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jX
	wx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = wx
	Fn2609(m, h, 13, b+96)
	a = m.M
	in = 0
	io = Fn2512(m, in, 6)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, _consts[59]))
	ip = io + sZ
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(ip))) = f + 897
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(io)
	jY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jY
	wy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wy
	Fn2609(m, h, 14, b+80)
	a = m.M
	s0 = 0
	iq = Fn2512(m, s0, 6)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, _consts[59]))
	ir = iq + s1
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ir))) = f + 898
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(iq)
	jZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jZ
	wz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wz
	Fn2609(m, h, 15, b+64)
	a = m.M
	s2 = 0
	is = Fn2512(m, s2, 6)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, _consts[59]))
	it = is + s3
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(it))) = f + 899
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(is)
	j0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j0
	wA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wA
	Fn2609(m, h, 16, b+48)
	a = m.M
	s4 = 0
	iu = Fn2512(m, s4, 6)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, _consts[59]))
	iv = iu + s5
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(iv))) = f + 900
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(iu)
	j1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j1
	wB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wB
	Fn2609(m, h, 17, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(h)
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if s6 == 0 {
		goto cZ
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b))) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = wF
	Fn1562(m, b+4304, b+16, 106824, b, 1319768, 1)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	j2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j2
	*(*int64)(unsafe.Add(a, uint32(l0))) = j2
	m.G0 = b + 6352
	return
p:
	jw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jw
	jx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jx
	vh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jw
	Fn1179(m, b+4304, b+624, b+608)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto V
cJ:
	if jv == 0 {
		goto p
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = vg
	rR = Fn2518(m, b+784)
	a = m.M
	if rR != 0 {
		goto R
	}
	goto p
cK:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	rY = *(*int32)(unsafe.Add(a, _consts[59]))
	wK = *(*float64)(unsafe.Add(a, uint32(cw)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY+base.I32_trunc_sat_f64_u(wK))))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(rZ)+uint32(_consts[151]))))
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(int32(uint32(r0)>>4) & 1)
	goto S
cL:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	goto S
cN:
	rX = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	I = *(*int64)(unsafe.Add(a, uint32(hA+rX)))
	if I == 0 {
		jz = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = jz
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = jz
		goto b
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = I
		goto b
	}
	if I&4398046511104 != 0 {
		Fn2513(m, i+32, I)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto b
T:
	vn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = vo
	Fn2643(m, b+2112, b+736, 328, 1317392)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	vp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = vq
	hB = b + 1680
	*(*int64)(unsafe.Add(a, uint32(hB)+8)) = 2
	hC = *(*int32)(unsafe.Add(a, uint32(b+720)+8))
	*(*float64)(unsafe.Add(a, uint32(hB))) = base.F64_convert_i32_u(base.B2i32(5 < hC) & base.B2i32(hC&-129 != 67))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(jD+-1) {
		goto c0
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ku = float64(0)
	if base.F64_gt(kt, ku)|base.F64_lt(kt, ku) == 1 {
		goto Y
	}
	goto q
cO:
	if jC == 0 {
		goto U
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = vm
	r1 = Fn2518(m, b+752)
	a = m.M
	if r1 == 0 {
		goto U
	}
	goto T
Y:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vw
	Fn1179(m, b+4304, b+688, b+672)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = vA
	Fn1179(m, b+4304, b+656, b+640)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	goto V
c0:
	if jD == 0 {
		goto q
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = vs
	r3 = Fn2518(m, b+704)
	a = m.M
	if r3 == 0 {
		goto q
	}
	goto Y
cR:
	sr = Fn2534(m, hS, 7)
	a = m.M
	bg = sr
	goto cS
cT:
	hV = hT
	goto cU
cZ:
	Fn2532(m, 42, 67560)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn2532(m, 42, 67560)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	sF = Fn2534(m, h0, 72)
	a = m.M
	h = sF
	goto cY
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fP, b, fQ, fR, o, f, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, bp, f8, f9, bq, br, bs, ga, bt, gb, gc int32
	var gd, ge, gf, aq, gg, bu, gh, gi, bv, bw, bx, z, gj, by, bz, bA int32
	var gk, bB, gl, bC, bD, bE, bF, gm, bG, bH, bI, bJ, bK, gn, Q, bL int32
	var gp, R, gq, gr, gs, bM, gt, gu, bN, gv, bO, bP, ar, S, gw, gx int32
	var gy, gz, T, gA, gB, U, bQ, bR, bS, k, gC, gD, gE, bT, gF, gG int32
	var p, gH, K, as, bU, at, gI, gJ, gK, au, av, aw, gL, gM, bV, bW int32
	var gN, gO, gP, gQ, V, gR, gS, gT, ax, gU, gV, gW, gX, A, gY, gZ int32
	var d, bX, ay, g0, g1, g2, bY, bZ, g3, g4, g5, g6, b0, b1, b2, g7 int32
	var g8, g9, W, ha, B, hb, hc, e, b3, az, hd, he, hf, b4, b5, hg int32
	var hh, hi, hj, hk, hl, hm, hn, L, ho, b6, b7, aA, X, hp, hq, hr int32
	var hs, Y, ht, hu, Z, b8, b9, ca, hv, hw, hx, hy, hz, cb, hA, hB int32
	var hC, cc, cd, ce, hD, hE, hF, cf, cg, ch, hG, hH, ci, cj, ck, aB int32
	var aa, hI, hJ, hK, hL, C, hM, cl, ab, cm, cn, hN, co, hO, aC, cp int32
	var cq, hP, hQ, cr, hR, hS, hT, hU, hV, cs, ct, aD, ac, hW, hX, hY int32
	var N, ad, cu, hZ, cv, h0, aE, cw, cx, h1, h2, cy, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, cz, cA, aF, ae, ic, id, ie, ig, af, ih, ii int32
	var ag, cB, cC, cD, h, ij, ik, cE, il, im, q, in, O, aG, cF, aH int32
	var io, ip, iq, aI, aJ, aK, ir, is, cG, cH, it, iu, iv, iw, aL, cI int32
	var cJ, cK, cL, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, cM, iI int32
	var iJ, iK, iL, iM, iN, iO, cN, cO, cP, cQ, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var c, i3, i4, cR, cS, aM, i5, i6, i7, cT, cU, i8, i9, cV, cW, cX int64
	var ja, jb, jc, cY, jd, cZ, c0, je, jf, jg, jh, c1, c2, c3, c4, c5 int64
	var c6, ji, jj, jk, jl, c7, jm, jn, jo, jp, c8, c9, D, jq, jr, js int64
	var jt, aN, da, ju, jv, aO, aP, aQ, jw, db, jx, jy, jz, jA, dc, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, dd, de, jL, df, jM, jN, jO int64
	var jP, dg, dh, s, di, jQ, jR, dj, dk, ah, aR, jS, jT, aS, dl, jU int64
	var jV, dm, jW, jX, jY, aT, jZ, dn, j0, j1, j2, j3, do, j4, j5, j6 int64
	var j7, j8, dp, j9, ka, dq, kb, kc, kd, ke, aU, kf, kg, kh, ki, kj int64
	var kk, kl, km, kn, ko, kp, dr, ds, aV, kq, kr, dt, du, ks, dv, kt int64
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, t, kI int64
	var kJ, kK, aW, dw, kL, kM, dx, kN, kO, dy, dz, kP, kQ, dA, dB, kR int64
	var kS, kT, kU, kV, kW, kX, kY, dC, u, dD, dE, kZ, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, dF, lh, li int64
	var lj, lk, ll, lm, ln, lo, lp, lq, aX, dG, lr, ls, dH, v, dI, dJ int64
	var lt, lu, lv, lw, lx, ly, lz, dK, lA, lB, dL, dM, aY, aZ, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, dN, dO, a0, a1, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, dP, dQ, lW, lX, lY, lZ, l6, l7, l8, l9 int64
	var ma, mb, dR, a2, mc, dS, dT, ai, md, me, mf, mg, mh, mi, mj, mk int64
	var dU, dV, dW, dX, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, dY, dZ int64
	var mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, a3, d0 int64
	var d1, d2, mJ, mK, mL, mM, mN, d3, mO, mP, mQ, mR, mS, d4, d5, mT int64
	var mU, d6, mV, mW, mX, d7, mY, mZ, m0, d8, d9, m1, m2, ea, m3, m4 int64
	var m5, m6, m7, eb, ec, ed, ee, ef, aj, eg, m8, m9, na, nb, eh, ei int64
	var ej, ek, a4, a5, nc, nd, ne, nf, ng, nh, ni, nj, el, em, en, eo int64
	var ep, ak, eq, er, nk, nl, nm, nn, no, np, nq, es, et, nr, ns, nt int64
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, eu, ev, nF, nG, ew int64
	var ex, nH, nI, ey, ez, nJ, nK, nL, nM, nN, nO, eA, eB, nP, eC, nQ int64
	var nR, nS, eD, eE, nT, nU, nV, nW, nX, nY, eF, eG, nZ, n0, n1, n2 int64
	var a6, eH, n3, n4, eI, eJ, a7, eK, n5, n6, eL, eM, eN, eO, n7, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, eP, oj, eQ, eR, ok, ol int64
	var om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int64
	var oC, oD, oE, oF, oG, oH, oI, oJ, eS, oK, eT, eU, oL, oM, oN, oO int64
	var eV, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, eW int64
	var r, eX, o1, o2, eY, E, o3, eZ, al, am, e0, e1, o4, w, i, F float64
	var e2, a8, e3, g, an, ao, e4, a9, ba, ap, e5, o5, x, e6, bb, e7 float64
	var e8, bc, e9, fa, bd, G, fb, be, fc, fd, bf, fe, ff, bg, fg, fh float64
	var fi, bh, fj, fk, fl, o6, fm, o7, o8, o9, P, fn, fo, fp, pa, pb float64
	var H, fq, bi, fr, fs, pc, pd, ft, fu, fv, pe, pf, fw, I, fx, bj float64
	var fy, J, fz, bk, fA, fB, l, n, pg, ph, pi, pj, pk, pl, fC, bl float64
	var fD, fE, bm, fF, fG, j, pm, pn, po, fH, fI, fJ, pp, y, fK, bn float64
	var fL, fM, bo, fN, fO float64
	_, _, _, _ = ga, gk, gR, ha
	fP = m.G0
	b = fP - 5136
	m.G0 = b
	if 33030144 <= uint32(b+3072) {
		goto s
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fQ-(b+3072)) < 131073 {
		goto s
	}
	Fn935(m, b+3072)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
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
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = r
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	f = o + l1
	*(*int64)(unsafe.Add(a, uint32(f)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	fS = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2560)) = uint8(fS)
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = i4
	Fn2643(m, b+3056, b+2432, 87960, 1427768)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = r
	fU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2576)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(f)+2568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cR
	Fn2643(m, b+5120, b+2416, 105784, 1427840)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aM
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = i7
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	Fn2643(m, b+5120, b+2400, 105808, 1427912)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cT
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i9
	Fn2643(m, b+5120, b+2384, 91576, 1427984)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cV
	Fn2643(m, b+2992, b+2368, 68600, 1428056)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cX
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ja
	if base.I32_wrap_i64(cX) != 7 {
		goto R
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(o1) == 0 {
		s = aM
		w = eX
		goto c
	}
R:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jc
	Fn2643(m, b+5120, b+2352, 91576, 1428128)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cY
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jd
	if base.I32_wrap_i64(cY) == 0 {
		goto S
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cZ
	c0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c0
	je = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c0
	Fn1562(m, b+5120, b+2336, 68600, b+2320, 1428200, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jh
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c2
	Fn2643(m, b+5120, b+2304, 4208, 1428272)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c3
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if f2 == 0 {
		goto T
	}
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c5
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c6
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c6
	Fn1562(m, b+5120, b+2288, 4208, b+2272, 1428344, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jl
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	switch f4 {
	case 0:
		goto U
	default:
	case 7:
		goto V
	}
W:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jp
	Fn1562(m, b+5120, b+2256, 4208, b+2240, 1428416, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c8
	D = aM
	E = eX
X:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jt
	Fn2643(m, b+5120, b+2224, 87824, 1428488)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aN
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = da
	if base.I32_wrap_i64(aN) == 7 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4607182418800017408
Z:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jv
	Fn2643(m, b+5120, b+2208, 87960, 1428560)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aO
	Fn2643(m, b+2928, b+2192, 105808, 1428632)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aQ
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jw
	al = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	db = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	am = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if aQ != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	bq = base.B2i32(db != 1) | base.F64_ne(al, am)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bq)
	if bq != 0 {
		goto d
	}
	s = D
	w = E
c:
	aq = base.I32_trunc_sat_f64_u(w)
	di = s & 4294967295
	if di != 7 {
		goto ab
	}
	if aq == 0 {
		goto t
	}
ab:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jR
	Fn2643(m, b+5120, b+2048, 88784, 1428920)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ah
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dj
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	i = float64(0)
h:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jT
	Fn2643(m, b+5120, b+2032, 90368, 1428992)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aS
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aS
	if aS == 1 {
		bv = b + 2992
		goto ac
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jV
	Fn1032(m, b+5120, b+2016)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bv = b + 5120
ac:
	F = *(*float64)(unsafe.Add(a, uint32(bv)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	bx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
ae:
	z = bx & -536870913
	g = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = g
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dm
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jY
	Fn2643(m, b+5120, b+2000, 90368, 1429064)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aT
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jZ
	an = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if dn != 1 {
		goto af
	}
	by = base.B2i32(aT != 1) | base.F64_ne(an, ao)
	e4 = base.F64_convert_i32_u(by)
	if by == 0 {
		bd = e4
		goto i
	}
	ap = e4
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = r
	do = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = do
	e5 = *(*float64)(unsafe.Add(a, uint32(f)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = e5
	if do == 1 {
		x = e5
		goto ag
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j5
	Fn1032(m, b+5120, b+1936)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	x = o5
ag:
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
ai:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		bF = z
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bE = 0
		goto ak
	}
	e8 = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), e8)), g)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto al
	}
	e9 = bc
am:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
ak:
	bF = bE
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if base.F64_eq(g, base.F64_convert_i32_s(bF&bD)) != 0 {
		goto an
	}
	fa = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = fa
	bg = ap
ap:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(dp+-1) {
		goto aq
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) == 1 {
		goto u
	}
v:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nE
	Fn2643(m, b+5120, b+496, 87784, 1430288)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eu
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nG
	Fn2643(m, b+5120, b+480, 91392, 1430360)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ew
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nI
	Fn2643(m, b+5120, b+464, 71024, 1430432)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ey
	ib = 5
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[100]))))
	aF = cz * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[101])))
	ic = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
	if uint32(ic) <= uint32(ae) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[101]))) = ae + cA
	id = *(*int32)(unsafe.Add(a, _consts[103]))
	ie = 7
	*(*uint8)(unsafe.Add(a, uint32(id+int32(uint32(ae)>>4)))) = uint8(ie)
	af = ae
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = base.F64_convert_i32_u(af)
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = ii + af
	*(*uint16)(unsafe.Add(a, uint32(ag)+2)) = uint16(ib)
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(ih)
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 65536
	cB = af + 16
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto at
	}
	cD = cC
au:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cD
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = nK
	pg = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	h = o + base.I32_trunc_sat_f64_u(pg)
	ph = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ph
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(nL)
	pi = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = pi
	nM = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(nM)
	pj = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = pj
	nN = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(nN)
	pk = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = pk
	nO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(nO)
	ij = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(ij)
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	ik = 5
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ik)
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	if cE != 0 {
		goto av
	}
	il = 0
	im = m.G0
	q = im - 32
	m.G0 = q
	in = *(*int32)(unsafe.Add(a, _consts[59]))
	O = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[156])))
	aG = Fn2603(m, O, O)
	a = m.M
	cF = O << 3
	if cF == il {
		goto aw
	}
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	io = *(*int32)(unsafe.Add(a, uint32(aH+aG)+4))
	base.MemoryCopy(m, aH+io, aH+110832, cF)
aw:
	if O < 1 {
		goto ax
	}
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[59]))
	aI = 110832
	aJ = ip
	aK = iq
ay:
	eA = *(*int64)(unsafe.Add(a, uint32(aK+aI)))
	if eA&-8796093022208 != -1618481116086272 {
		cG = aK
		goto az
	}
	ir = Fn2612(m, base.I32_wrap_i64(eA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(ir)
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = eB
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eB
	nP = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = nP
	Fn2609(m, aG, aJ, q)
	a = m.M
	is = *(*int32)(unsafe.Add(a, _consts[59]))
	cG = is
az:
	cH = aJ + 1
	if O != cH {
		aI = aI + 8
		aJ = cH
		aK = cG
		goto ay
	}
ax:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(aG)
	eC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eC
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nS
	Fn1487(m, b+5120, b+448, 1072952, b+432)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
aA:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	switch iu {
	case 0:
		goto aB
	default:
	case 7:
		goto aC
	}
aD:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nY
	Fn1562(m, b+5120, b+416, 4208, b+400, 1430504, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eF
	aL = b + 2752
aE:
	nZ = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = n0
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aG:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		cL = z
		goto aH
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		cK = 0
		goto aI
	}
	fE = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), fE)), g)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto aJ
	}
	fF = bm
aK:
	cK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fF))
aI:
	cL = cK
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	fG = base.F64_convert_i32_s(cL | cJ)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = fG
	j = fG
k:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n2
	Fn2643(m, b+5120, b+384, 4208, 1430576)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a6
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eH
	if base.I32_wrap_i64(a6) != 7 {
		i = j
		goto h
	}
	pm = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(pm) != 0 {
		i = j
		goto h
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n4
	Fn2643(m, b+5120, b+368, 91576, 1430648)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eI
	Fn2643(m, b+5120, b+352, 68600, 1430720)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a7
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eK
	if base.I32_wrap_i64(a7) != 7 {
		goto aL
	}
	pn = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(pn) == 0 {
		goto aM
	}
aL:
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n6
	iA = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	Fn2643(m, b+5120, b+336, 4208, 1430792)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eL
	if iA == 0 {
		goto aN
	}
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eN
	eO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eO
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eO
	Fn1562(m, b+5120, b+320, 4208, b+304, 1430864, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oa
	iD = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if iD == 0 {
		goto aO
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oe
	Fn1562(m, b+5120, b+288, 105808, b+272, 1430936, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oi
	Fn2643(m, b+5120, b+256, 91576, 1431008)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eP
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = oj
	if base.I32_wrap_i64(eP) == 0 {
		goto aP
	}
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eQ
	eR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eR
	ok = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eR
	Fn1562(m, b+5120, b+240, 68600, b+224, 1431080, 1)
	a = m.M
	iG = m.ExcPending
	if iG == 0 {
		om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
		*(*int64)(unsafe.Add(a, uint32(b)+2840)) = om
		on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
		*(*int64)(unsafe.Add(a, uint32(b)+2832)) = on
		i = j
		goto h
	}
a:
	return
S:
	Fn2532(m, 42, 67560)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2532(m, 42, 67560)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn2532(m, 42, 67560)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2532(m, 42, 67560)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2532(m, 42, 67560)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(o2) != 0 {
		goto W
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c7
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eY
	D = c7
	E = eY
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	bp = base.I32_trunc_sat_f64_u(o3)
	if bp != 0 {
		goto aS
	}
	eZ = float64(0)
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eZ
	if bp == 0 {
		s = D
		w = E
		goto c
	}
	goto Z
aS:
	eZ = float64(1)
	goto aT
d:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	switch gb {
	case 0:
		goto aU
	default:
	case 7:
		goto aV
	}
aW:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jK
	Fn1562(m, b+5120, b+2112, 4208, b+2096, 1428776, 1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dd
	jL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2952)))
	df = jL
aX:
	if base.I32_wrap_i64(df) == 0 {
		goto aR
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jP
	Fn1562(m, b+5120, b+2080, 105808, b+2064, 1428848, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dg
	s = D
	w = E
	goto c
aa:
	br = base.I32_wrap_i64(db)
	bs = base.I32_wrap_i64(aQ)
	if bs&-129 != 67 {
		goto aY
	}
	if br&-129 == 67 {
		goto aZ
	}
aY:
	if bs == br {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
	goto d
aZ:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jA
	bt = Fn2625(m, b+2176, b+2160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	if bt != 0 {
		goto a1
	}
	e1 = float64(1)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e1
	if bt != 0 {
		s = D
		w = E
		goto c
	}
	goto d
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	ga = base.B2i32(base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(am))
	if base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(am) {
		goto a3
	}
	e0 = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e0
	if base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(am) {
		goto d
	}
	s = D
	w = E
	goto c
a3:
	e0 = float64(1)
	goto a4
a1:
	e1 = float64(0)
	goto a2
aU:
	Fn2532(m, 42, 67560)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(o4) != 0 {
		goto aW
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2952)))
	if dc == 0 {
		goto aQ
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jE
	Fn1562(m, b+2880, b+2144, 105784, b+2128, 1428704, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jG
	df = dc
	goto aX
a5:
	Fn2532(m, 42, 67560)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn2532(m, 42, 67560)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn2532(m, 42, 67560)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2532(m, 42, 67560)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn2532(m, 42, 67560)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn2532(m, 42, 67560)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	m.G0 = b + 5136
	return
aM:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if iH == 7 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
w:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if iI == 0 {
		goto a7
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ot
	Fn1562(m, b+5120, b+208, 88784, b+192, 1431152, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oz
	Fn1562(m, b+5120, b+176, 105784, b+160, 1431224, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oF
	Fn1562(m, b+5120, b+144, 105808, b+128, 1431296, 1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oH
	if di != 7 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if aq != 0 {
		goto a9
	}
	fI = float64(1)
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = fI
	if aq != 0 {
		goto x
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oJ
	Fn2643(m, b+5120, b+112, 91576, 1431368)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eS
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = oK
	if base.I32_wrap_i64(eS) == 0 {
		goto a6
	}
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eT
	eU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eU
	oL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	Fn1562(m, b+5120, b+96, 88040, b+80, 1431440, 1)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = oO
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = r
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eV
	fJ = *(*float64)(unsafe.Add(a, uint32(f)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = fJ
	if eV == 1 {
		y = fJ
		goto bb
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oQ
	Fn1032(m, b+5120, b+64)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	y = pp
bb:
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	cO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
bd:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	fO = base.F64_convert_i32_s(cQ | cO)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = fO
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2608)) = uint8(iP)
	*(*float64)(unsafe.Add(a, uint32(f)+2600)) = fO
	iQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iQ == 0 {
		goto a5
	}
	oR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oU
	Fn1562(m, b+5120, b+48, 88040, b+32, 1431512, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o0
	Fn1562(m, b+5120, b+16, 87936, b, 1431584, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto t
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bw = 0
		goto bg
	}
	e2 = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), e2)), F)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto bh
	}
	e3 = a8
bi:
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e3))
bg:
	bx = bw
	goto ae
bh:
	e3 = base.F64_add(a8, e2)
	goto bi
i:
	j6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j6 == 1 {
		bG = l5
		goto bj
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j8
	Fn1032(m, b+5120, b+1952)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	bG = b + 5120
bj:
	G = *(*float64)(unsafe.Add(a, uint32(bG)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
bl:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		bK = z
		goto bm
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bJ = 0
		goto bn
	}
	fd = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), fd)), g)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto bo
	}
	fe = bf
bp:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fe))
bn:
	bK = bJ
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	if base.F64_eq(g, base.F64_convert_i32_s(bK&bI)) != 0 {
		goto bq
	}
	ff = float64(0)
br:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ff
	bg = bd
	goto ap
af:
	bz = base.I32_wrap_i64(aT)
	bA = base.I32_wrap_i64(dn)
	if bA&-129 != 67 {
		goto bs
	}
	if bz&-129 == 67 {
		goto bt
	}
bs:
	if bA != bz {
		ap = float64(1)
		goto j
	}
	gk = base.B2i32(base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao))
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		goto bu
	}
	a9 = float64(0)
bv:
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		ap = a9
		goto j
	}
	bd = a9
	goto i
bt:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j3
	bB = Fn2625(m, b+1984, b+1968)
	a = m.M
	if bB != 0 {
		goto bw
	}
	ba = float64(1)
bx:
	if bB != 0 {
		bd = ba
		goto i
	}
	ap = ba
	goto j
bu:
	a9 = float64(1)
	goto bv
bw:
	ba = float64(0)
	goto bx
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bC = 0
		goto by
	}
	e6 = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), e6)), x)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto bz
	}
	e7 = bb
bA:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
by:
	bD = bC
	goto ai
bz:
	e7 = base.F64_add(bb, e6)
	goto bA
al:
	e9 = base.F64_add(bc, e8)
	goto am
an:
	fa = float64(1)
	goto ao
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		bH = 0
		goto bB
	}
	fb = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), fb)), G)
	if base.F64_lt(be, float64(0)) != 0 {
		goto bC
	}
	fc = be
bD:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fc))
bB:
	bI = bH
	goto bl
bC:
	fc = base.F64_add(be, fb)
	goto bD
bo:
	fe = base.F64_add(bf, fd)
	goto bp
bq:
	ff = float64(1)
	goto br
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	if z != 0 {
		goto bE
	}
	fi = float64(0)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = fi
	if z == 0 {
		goto bG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	bh = *(*float64)(unsafe.Add(a, uint32(f)+2248))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2256)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = base.I64_extend_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = bh
	fj = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if dq != 1 {
		goto bH
	}
	R = base.B2i32(Q == 1) & base.F64_eq(fj, bh)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_s(R)
bG:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aU
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kf
	if 1 < uint64(aU+-1) {
		goto bI
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto y
	}
m:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if gs == 7 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4607182418800017408
bK:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kl
	Fn2643(m, b+2912, b+1856, 87784, 1429136)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kp
	Fn2643(m, b+5120, b+1840, 91392, 1429208)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dr
	bN = b + 2816
	gv = 5
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[100]))))
	ar = bO * 12
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	gw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102])))
	if uint32(gw) <= uint32(S) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101]))) = S + bP
	gx = *(*int32)(unsafe.Add(a, _consts[103]))
	gy = 7
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(S)>>4)))) = uint8(gy)
	T = S
bM:
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_convert_i32_u(T)
	gA = 0
	gB = *(*int32)(unsafe.Add(a, _consts[59]))
	U = gB + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(gv)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(gA)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	bQ = T + 16
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto bN
	}
	bS = bR
bO:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bS
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	k = o + base.I32_trunc_sat_f64_u(o7)
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(gC)
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aV
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = o8
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(kq)
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = o9
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(kr)
	gD = 1799
	*(*uint16)(unsafe.Add(a, uint32(k)+19)) = uint16(gD)
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = aV
	gE = 5
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(gE)
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	if bT != 0 {
		goto bP
	}
	gF = 0
	gG = m.G0
	p = gG - 32
	m.G0 = p
	gH = *(*int32)(unsafe.Add(a, _consts[59]))
	K = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[158])))
	as = Fn2603(m, K, K)
	a = m.M
	bU = K << 3
	if bU == gF {
		goto bQ
	}
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	gI = *(*int32)(unsafe.Add(a, uint32(at+as)+4))
	base.MemoryCopy(m, at+gI, at+110776, bU)
bQ:
	if K < 1 {
		goto bR
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[59]))
	au = 110776
	av = gJ
	aw = gK
bS:
	dt = *(*int64)(unsafe.Add(a, uint32(aw+au)))
	if dt&-8796093022208 != -1618481116086272 {
		bV = aw
		goto bT
	}
	gL = Fn2612(m, base.I32_wrap_i64(dt))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(gL)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = du
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = du
	ks = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = ks
	Fn2609(m, as, av, p)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, _consts[59]))
	bV = gM
bT:
	bW = av + 1
	if K != bW {
		au = au + 8
		av = bW
		aw = bV
		goto bS
	}
bR:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(as)
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dv
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kv
	Fn1487(m, b+5120, b+1824, 1072880, b+1808)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
bU:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if gO == 0 {
		goto bV
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kz
	Fn1562(m, b+2800, b+1792, 4208, b+1776, 1429280, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kB
bW:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kH
	Fn2643(m, b+5120, b+1760, 87784, 1429352)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = t
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kI
	P = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if t != 1 {
		goto bX
	}
	if base.F64_eq(P, float64(1)) != 0 {
		goto z
	}
	if base.F64_eq(P, float64(3)) != 0 {
		goto A
	}
	if base.F64_eq(P, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(P, float64(2)) != 0 {
		goto B
	}
b:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mI
	Fn2643(m, b+5120, b+912, 71024, 1429856)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a3
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d0
	if base.I32_wrap_i64(a3) == 7 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4607182418800017408
bZ:
	hA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hA == 0 {
		goto b0
	}
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d1
	d2 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d2
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d1
	Fn1170(m, b+2768, b+896, b+880, -1554927784)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if mL == 1 {
		cc = b + 2768
		goto b1
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mN
	Fn1032(m, b+2560, b+864)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	cc = b + 2560
b1:
	I = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto b2
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
b3:
	d3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d3
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(ce | 64)
	mO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d3
	Fn1562(m, b+5120, b+848, 32800, b+832, 1429928, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = bg
	if base.F64_eq(bg, float64(0)) != 0 {
		goto b4
	}
	d4 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d4
	d5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d5
	mT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d5
	Fn1170(m, b+5120, b+816, b+800, -1554927784)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d6
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = mV
	if d6 == 1 {
		cf = b + 2768
		goto b5
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mX
	Fn1032(m, b+2560, b+784)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	cf = b + 2560
b5:
	J = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto b6
	}
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
b7:
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d7
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_s(ch | 8192)
	mY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d7
	Fn1562(m, b+5120, b+768, 32800, b+752, 1430000, 1)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d8
b4:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = m2
	Fn2643(m, b+5120, b+736, 97344, 1430072)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ea
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = m3
	fB = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ci = base.I32_wrap_i64(ea)
	if ci == 72 {
		goto b8
	}
	if ci != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(fB) != 0 {
		goto C
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = m5
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[100]))))
	aB = cj * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	hI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[102])))
	if uint32(hI) <= uint32(aa) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101]))) = aa + ck
	hJ = *(*int32)(unsafe.Add(a, _consts[103]))
	hK = 72
	*(*uint8)(unsafe.Add(a, uint32(hJ+int32(uint32(aa)>>4)))) = uint8(hK)
	C = aa
ca:
	hM = 0
	cl = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = cl + C
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = hM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 4
	cm = C + 16
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	base.MemoryFill(m, cl+cm, int32(0), int32(32))
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = m7
	cn = b + 608
	l = *(*float64)(unsafe.Add(a, uint32(cn)))
	eb = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	ec = eb + -1
	if 3 < uint64(ec) {
		goto o
	}
	switch base.I32_wrap_i64(ec) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cb
	}
	ed = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ed) {
		goto cc
	}
	ee = ed
cd:
	aj = ee
D:
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[59]))
	cr = hQ + C
	*(*int32)(unsafe.Add(a, uint32(cr))) = 1
	if aj == 0 {
		goto ce
	}
	eg = aj
cf:
	*(*int64)(unsafe.Add(a, uint32(cr+hP)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(o+C))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(C)
	hR = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if hR == 0 {
		goto cg
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nb
	Fn1562(m, b+5120, b+592, 97344, b+576, 1430144, 1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eh
	j = i
	goto k
aq:
	if dp == 0 {
		goto v
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ka
	gn = Fn2518(m, b+1920)
	a = m.M
	if gn == 0 {
		goto v
	}
	goto u
bE:
	fi = float64(1)
	goto bF
bH:
	bL = base.I32_wrap_i64(dq)
	if bL&-129 != 67 {
		goto ch
	}
	if Q&127 == 67 {
		kb = *(*int64)(unsafe.Add(a, uint32(b)+2856))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kb
		kc = *(*int64)(unsafe.Add(a, uint32(b)+2848))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kc
		kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
		*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kd
		ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
		*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ke
		gp = Fn2625(m, b+1904, b+1888)
		a = m.M
		R = gp
		goto l
	}
ch:
	if bL != Q {
		R = 0
		goto l
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(fj) == base.I32_trunc_sat_f64_u(bh))
	goto l
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = r
	gr = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2560)) = uint8(gr)
	*(*int64)(unsafe.Add(a, uint32(f)+2552)) = 4607182418800017408
	goto m
bI:
	if aU == 0 {
		goto m
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kh
	gq = Fn2518(m, b+1872)
	a = m.M
	if gq == 0 {
		goto m
	}
	goto y
E:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mG
	goto b
F:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mE
	goto E
p:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dZ
	mv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	mw = *(*int64)(unsafe.Add(a, uint32(l4)))
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mv
	mz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mA
	Fn1720(m, b+5120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mC
	goto F
ci:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dU
	Fn2643(m, b+2752, b+1008, 67040, 1480688)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dX
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dW
	mn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ms
	Fn2470(m, b+5120, b+992, b+976, b+960, b+944, b+928)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mu
	goto E
e:
	dR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dR
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a2
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	switch base.I32_wrap_i64(a2) {
	case 0:
		goto cj
	default:
	case 7:
		goto ck
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = r
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = mc
	pe = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = pe
	ho = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[100]))))
	aA = b6 * 12
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[102])))
	if uint32(hp) <= uint32(X) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101]))) = X + b7
	hq = *(*int32)(unsafe.Add(a, _consts[103]))
	hr = 7
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(X)>>4)))) = uint8(hr)
	Y = X
cm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = base.F64_convert_i32_u(Y)
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[59]))
	Z = hu + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(ho)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ht)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	b8 = Y + 16
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto cn
	}
	ca = b9
co:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ca
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dT
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ai
	md = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dT
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mi
	Fn2470(m, b+5120, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mk
	goto b
H:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mb
	L = b + 2896
	goto e
q:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dQ
	lW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lW
	l6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l7
	Fn1720(m, b+5120, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = l9
	goto H
cp:
	Fn2532(m, 42, 67560)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn2532(m, 42, 67560)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	bM = base.I32_trunc_sat_f64_u(o6)
	if bM != 0 {
		goto cq
	}
	fm = float64(0)
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = fm
	if bM == 0 {
		goto bW
	}
	goto bK
cq:
	fm = float64(1)
	goto cr
bL:
	gz = Fn2534(m, bP, 7)
	a = m.M
	T = gz
	goto bM
bN:
	bS = bQ
	goto bO
bP:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bT)
	goto bU
n:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lq
	Fn2643(m, b+5120, b+1664, 91392, 1429712)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aX
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dG
	W = base.I32_wrap_i64(aX)
	if W == 33 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	ha = base.B2i32(W == 6)
	if W == 6 {
		goto ct
	}
	fs = float64(0)
cu:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = fs
	if W == 6 {
		goto cv
	}
	L = b + 2784
	goto e
A:
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = k7
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if g3 != 9 {
		goto cw
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k9
	Fn1130(m, b+5120, b+1728)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = lb
cx:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lg
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dF
	if dF == 1 {
		b0 = b + 2896
		goto cy
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = li
	Fn1032(m, b+5120, b+1712)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	b0 = b + 5120
cy:
	H = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto cz
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_s(b2&-65665 | 128)
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if g7 == 0 {
		goto cp
	}
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	Fn1562(m, b+5120, b+1696, 32800, b+1680, 1429640, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lo
	goto n
z:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kK
	Fn2643(m, b+5120, b+1248, 91392, 1429424)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aW
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dw
	ax = base.I32_wrap_i64(aW)
	if ax == 33 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	gU = base.B2i32(ax == 6)
	if ax == 6 {
		goto cC
	}
	fn = float64(0)
cD:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = fn
	if gU == 0 {
		goto I
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kM
	Fn1538(m, b+2656, b+1232)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(dx+-1) {
		goto cE
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) == 1 {
		goto J
	}
	goto p
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = r
	gS = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2576)) = uint8(gS)
	*(*int64)(unsafe.Add(a, uint32(f)+2568)) = 4607182418800017408
	goto b
bX:
	V = base.I32_trunc_sat_f64_u(P)
	gR = base.B2i32(base.I32_wrap_i64(t) != 1)
	if base.I32_wrap_i64(t) != 1 {
		goto cF
	}
	if V == 1 {
		goto z
	}
cF:
	if base.I32_wrap_i64(t) != 1 {
		goto cG
	}
	if V == 3 {
		goto A
	}
cG:
	if base.I32_wrap_i64(t) != 1 {
		goto cH
	}
	if V == 0 {
		goto n
	}
cH:
	if base.I32_wrap_i64(t) != 1 {
		goto b
	}
	if V != 2 {
		goto b
	}
	goto B
I:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = k5
	goto b
cB:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kY
	A = b + 2672
	gY = 0
	gZ = m.G0
	d = gZ - 48
	m.G0 = d
	bX = *(*int32)(unsafe.Add(a, _consts[59]))
	pa = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	ay = bX + base.I32_trunc_sat_f64_u(pa)
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if g0 == gY {
		goto cI
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if g1 != 0 {
		goto cJ
	}
cI:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dC
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dC
f:
	dE = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dE
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = kZ
	bY = base.I32_wrap_i64(dE)
	if bY == 33 {
		goto cK
	}
	if bY != 6 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665034322607079424
K:
	m.G0 = d + 48
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k3
	bZ = Fn2624(m, b+1024, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(bZ)
	if bZ != 0 {
		goto ci
	}
	goto I
cC:
	fn = float64(1)
	goto cD
J:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dy
	Fn2643(m, b+2832, b+1200, 67040, 1429496)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kQ
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dA
	kR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kW
	Fn2470(m, b+2896, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto F
cE:
	if dx == 0 {
		goto p
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kO
	gV = Fn2518(m, b+1216)
	a = m.M
	if gV == 0 {
		goto p
	}
	goto J
cJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bX+g2)))
	if u == 0 {
		dD = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = dD
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = dD
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		Fn2513(m, d+32, u)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
cL:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665051914793123840
	goto K
cK:
	k0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k1
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	pb = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pb))
	goto K
cw:
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ld
	Fn2643(m, b+5120, b+1744, 32800, 1429568)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = lf
	goto cx
cz:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		b1 = 0
		goto cM
	}
	fq = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), fq)), H)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto cN
	}
	fr = bi
cO:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fr))
cM:
	b2 = b1
	goto cA
cN:
	fr = base.F64_add(bi, fq)
	goto cO
cP:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dN
	Fn2643(m, b+5120, b+1424, 67040, 1480760)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a0
	lO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lT
	Fn2470(m, b+5120, b+1408, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lV
	L = b + 2896
	goto e
cv:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lz
	Fn1538(m, b+2624, b+1648)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(dK+-1) {
		goto cQ
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto L
	}
	goto q
cs:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ls
	B = b + 2640
	hb = 0
	hc = m.G0
	e = hc - 48
	m.G0 = e
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	pc = *(*float64)(unsafe.Add(a, uint32(b+1456)))
	az = b3 + base.I32_trunc_sat_f64_u(pc)
	hd = *(*int32)(unsafe.Add(a, uint32(az)))
	if hd == hb {
		goto cR
	}
	he = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if he != 0 {
		goto cS
	}
cR:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dH
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dH
g:
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dJ
	lt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lt
	b4 = base.I32_wrap_i64(dJ)
	if b4 == 33 {
		goto cT
	}
	if b4 != 6 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665034322607079424
M:
	m.G0 = e + 48
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lx
	b5 = Fn2624(m, b+1440, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(b5)
	if b5 != 0 {
		goto cP
	}
	L = b + 2784
	goto e
ct:
	fs = float64(1)
	goto cu
cS:
	hf = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = *(*int64)(unsafe.Add(a, uint32(b3+hf)))
	if v == 0 {
		dI = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = dI
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = dI
		goto g
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
		goto g
	}
	if v&4398046511104 != 0 {
		Fn2513(m, e+32, v)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto g
cU:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665051914793123840
	goto M
cT:
	lu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = lv
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	pd = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pd))
	goto M
L:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dL
	Fn2643(m, b+5120, b+1616, 67040, 1429784)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aY
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aY
	lE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lJ
	Fn2470(m, b+5120, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lL
	goto H
cQ:
	if dK == 0 {
		goto q
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lB
	hg = Fn2518(m, b+1632)
	a = m.M
	if hg == 0 {
		goto q
	}
	goto L
cj:
	if base.I32_trunc_sat_f64_u(fv) == 0 {
		goto b
	}
	goto G
ck:
	if base.I32_trunc_sat_f64_u(fv) != 0 {
		goto G
	}
	goto b
cl:
	hs = Fn2534(m, b7, 7)
	a = m.M
	Y = hs
	goto cm
cn:
	ca = b8
	goto co
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	pf = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cb = base.I32_trunc_sat_f64_u(pf)
	if cb != 0 {
		goto cV
	}
	fw = float64(0)
cW:
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = fw
	if cb == 0 {
		j = i
		goto k
	}
	goto bZ
cV:
	fw = float64(1)
	goto cW
cg:
	Fn2532(m, 42, 67560)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn2532(m, 42, 67560)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		cd = 0
		goto cX
	}
	fx = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), fx)), I)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto cY
	}
	fy = bj
cZ:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fy))
cX:
	ce = cd
	goto b3
cY:
	fy = base.F64_add(bj, fx)
	goto cZ
b6:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		cg = 0
		goto c0
	}
	fz = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), fz)), J)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto c1
	}
	fA = bk
c2:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fA))
c0:
	ch = cg
	goto b7
c1:
	fA = base.F64_add(bk, fz)
	goto c2
N:
	nz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = nA
	j = i
	goto k
C:
	es = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = es
	Fn2643(m, b+2736, b+560, 68512, 1480832)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nw
	Fn1713(m, b+5120, b+544, b+528, b+512)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ny
	goto N
b8:
	hT = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(fB))+12))
	if hT == 0 {
		goto c3
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ej
	Fn2643(m, b+5120, b+720, 68512, 1430216)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a4
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nf
	Fn1713(m, b+5120, b+704, b+688, b+672)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nh
c4:
	np = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = nq
	goto N
b9:
	hL = Fn2534(m, ck, 72)
	a = m.M
	C = hL
	goto ca
o:
	aj = eb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto D
cb:
	if base.F64_ge(l, float64(0)) == 0 {
		goto c5
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto o
	}
c5:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	cq = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
c6:
	aj = base.I64_extend_i32_u(cq) | -2212217395085312
	goto D
cc:
	ee = 9221120237041090560
	goto cd
O:
	hN = 0
	co = Fn2512(m, hN, 4)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = co + hO
	ef = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(l, float64(0))
	if uint64(ef) < 4294967296 {
		goto c7
	}
	cp = 2
c8:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cp
	cq = co
	goto c6
c7:
	cp = 1
	goto c8
ce:
	eg = -2243003720663040
	goto cf
c3:
	cs = 72
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[100]))))
	aD = bu * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	hW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	if uint32(hW) <= uint32(ac) {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[101]))) = ac + ct
	hX = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*uint8)(unsafe.Add(a, uint32(hX+int32(uint32(ac)>>4)))) = uint8(cs)
	N = ac
da:
	ad = o + N
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ni = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nj
	cu = b + 656
	n = *(*float64)(unsafe.Add(a, uint32(cu)))
	el = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	em = el + -1
	if 3 < uint64(em) {
		goto r
	}
	switch base.I32_wrap_i64(em) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto db
	}
	en = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(en) {
		goto dc
	}
	eo = en
dd:
	ak = eo
P:
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[59]))
	cy = h2 + N
	*(*int32)(unsafe.Add(a, uint32(cy))) = 1
	if ak == 0 {
		goto de
	}
	eq = ak
df:
	*(*int64)(unsafe.Add(a, uint32(cy+h1)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(N)
	er = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = er
	nk = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nm
	Fn1167(m, b+5120, b+640, b+624)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = no
	goto c4
c9:
	hY = Fn2534(m, ct, cs)
	a = m.M
	N = hY
	goto da
r:
	ak = el<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto P
db:
	if base.F64_ge(n, float64(0)) == 0 {
		goto dg
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto r
	}
dg:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	cx = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
dh:
	ak = base.I64_extend_i32_u(cx) | -2212217395085312
	goto P
dc:
	eo = 9221120237041090560
	goto dd
Q:
	hZ = 0
	cv = Fn2512(m, hZ, 4)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, _consts[59]))
	aE = cv + h0
	ep = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(n, float64(0))
	if uint64(ep) < 4294967296 {
		goto di
	}
	cw = 2
dj:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cw
	cx = cv
	goto dh
di:
	cw = 1
	goto dj
de:
	eq = -2243003720663040
	goto df
ar:
	ig = Fn2534(m, cA, 7)
	a = m.M
	af = ig
	goto as
at:
	cD = cB
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cE)
	goto aA
aB:
	Fn2532(m, 42, 67560)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	pl = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(pl) != 0 {
		goto aD
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eD
	nT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = nU
	aL = b + 2864
	goto aE
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		cI = 0
		goto dk
	}
	fC = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), fC)), i)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto dl
	}
	fD = bl
dm:
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fD))
dk:
	cJ = cI
	goto aG
dl:
	fD = base.F64_add(bl, fC)
	goto dm
aJ:
	fF = base.F64_add(bm, fE)
	goto aK
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	po = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cM = base.I32_trunc_sat_f64_u(po)
	if cM != 0 {
		goto dn
	}
	fH = float64(1)
do:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = fH
	if cM != 0 {
		goto w
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = op
	goto w
dn:
	fH = float64(0)
	goto do
a9:
	fI = float64(0)
	goto ba
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		cN = 0
		goto dp
	}
	fK = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), fK)), y)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto dq
	}
	fL = bn
dr:
	cN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fL))
dp:
	cO = cN
	goto bd
dq:
	fL = base.F64_add(bn, fK)
	goto dr
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		cP = 0
		goto ds
	}
	fM = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), fM)), j)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto dt
	}
	fN = bo
du:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fN))
ds:
	cQ = cP
	goto bf
dt:
	fN = base.F64_add(bo, fM)
	goto du
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gs, b, gt, gu, br, d, P, gv, Q, am, gw, bs, bt, bu, gx, gy int32
	var gz, gA, gB, gC, an, ao, ap, bv, bw, bx, aq, R, gD, gE, gF, gG int32
	var K, gH, by, S, bz, T, bA, U, gI, V, ar, gJ, bB, bC, bD, gK int32
	var gL, bE, bF, gM, bG, gN, bH, gO, gP, gQ, bI, W, gR, X, as, gS int32
	var bJ, bK, bL, gT, gU, gV, bM, Y, gW, Z, at, gX, bN, bO, bP, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, bQ, bR, aa, g8, ab, au, g9 int32
	var bS, bT, bU, ha, hb, hc, bV, bW, hd, he, hf, hg, hh, hi, hj, hk int32
	var ac, hl, ad, av, hm, bX, bY, bZ, hn, ho, hp, hq, hr, hs, ht, aw int32
	var ax, ay, hu, hv, hw, hx, hy, b0, b1, b2, hz, b3, b4, b5, hA, hB int32
	var hC, hD, hE, b6, b7, b8, hF, b9, ca, cb, hG, hH, hI, hJ, hK, hL int32
	var hM, cc, cd, ce, hN, cf, ae, cg, ch, ci, hO, hP, hQ, cj, ck, cl int32
	var hR, cm, cn, co, az, hS, hT, hU, hV, cp, cq, cr, hW, cs, ct, cu int32
	var hX, hY, hZ, h0, cv, cw, cx, h1, cy, cz, cA, cB, cC, h2, cD, cE int32
	var h3, h4, h5, h6, h7, L, k, h8, f, cF, cG, h9, af, cH, N, l int32
	var ia, g, cI, cJ, ib, ag, ic, id, ah, aA, ie, ig, ih, cK, cL, cM int32
	var ii, cN, cO, cP, ai, ij, ik, il, cQ, cR, cS, im, cT, cU, cV, in int32
	var io, ip, iq, ir, is, it, iu, n, iv, aB, aC, aD, iw, ix, iy, cW int32
	var cX, iz, cY, cZ, c0, c1, c2, iA, iB, iC, iD, iE, iF, iG, iH, O int32
	var o, iI, h, c3, c4, iJ, aj, iK, iL, iM, c5, c6, c7, iN, c8, c9 int32
	var da, iO, iP, iQ, iR, aE, ak, iS, iT, iU, db, dc, dd, iV, de, df int32
	var dg, iW, aF, aG, aH int32
	var c, iX, iY, iZ, i0, dh, di, dj, dk, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, dl, dm, jf, jg, jh, dn, e, do, ji int64
	var jj, jk, jl, jm, jn, jo, jp, jq, aI, jr, js, jt, ju, dp, dq, dr int64
	var jv, jw, jx, jy, jz, jA, ds, dt, jB, jC, jD, jE, du, jF, jG, jH int64
	var dv, jI, jJ, jK, dw, jL, jM, jN, dx, jO, jP, jQ, dy, dz, jR, jS int64
	var dA, dB, aJ, jT, dC, dD, jU, jV, jW, jX, jY, jZ, dE, dF, dG, dH int64
	var aK, aL, j0, j1, j2, j3, aM, dI, dJ, j4, j5, j6, j7, dK, dL, dM int64
	var dN, dO, dP, dQ, j8, j9, dR, ka, kb, aN, kc, kd, ke, dS, dT, kf int64
	var kg, kh, ki, dU, dV, dW, kj, kk, kl, km, aO, dX, i, dY, dZ, d0 int64
	var d1, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, aP, aQ, ky, kz int64
	var kA, kB, kC, kD, d2, d3, kE, kF, kG, kH, kI, kJ, kK, kL, kM, aR int64
	var aS, kN, kO, kP, kQ, kR, kS, d4, d5, d6, d7, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, d8, d9, aT, aU, k1, k2, k3, k4, ea, eb, aV, aW, k5 int64
	var k6, k7, k8, k9, la, ec, ed, ee, ef, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, eg, eh, ei, ej, ll, lm, ln, lo, lp, lq, lr, ls, aX int64
	var lt, lu, lv, lw, lx, ek, el, em, en, ly, lz, lA, lB, lC, lD, lE int64
	var lF, aY, lG, lH, lI, lJ, lK, eo, ep, eq, er, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, es, et, lV, lW, lX, lY, eu, ev, lZ, l5, l6 int64
	var l7, ew, l8, l9, ex, ma, mb, ey, ez, eA, eB, mc, md, me, mf, mg int64
	var mh, eC, mi, mj, mk, ml, mm, mn, mo, mp, mq, eD, mr, ms, mt, mu int64
	var mv, eE, eF, eG, eH, mw, mx, my, mz, eI, eJ, eK, eL, eM, eN, mA int64
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, eO, eP, eQ, eR, mK, mL, mM int64
	var mN, mO, mP, mQ, mR, mS, mT, eS, eT, eU, eV, mU, mV, mW, mX, aZ int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, eW, nb, nc int64
	var eX, eY, eZ, e0, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int64
	var e1, e2, e3, e4, np, nq, nr, ns, nt, nu, nv, nw, nx, e5, e6, ny int64
	var nz, e7, e8, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, e9, a0, nO, nP, fa, nQ, nR, nS, nT, nU, fb, fc, nV, nW, nX int64
	var nY, nZ, n0, n1, n2, n3, n4, fd, fe, ff, fg, n5, n6, fh, fi, fj int64
	var fk, n7, n8, n9, oa, a1, a2, fl, fm, ob, oc, od, oe, of, og, oh int64
	var oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, a3, oC, oD, fn, fo, oE, oF, oG, oH float64
	var oI, oJ, oK, oL, oM, oN, a4, fp, fq, fr, oO, oP, fs, ft, oQ, al float64
	var oR, p, fu, a5, fv, q, fw, a6, fx, r, fy, a7, fz, s, fA, a8 float64
	var fB, t, fC, a9, fD, u, fE, ba, fF, v, fG, bb, fH, w, fI, bc float64
	var fJ, fK, fL, x, fM, bd, fN, y, fO, be, fP, fQ, fR, z, fS, bf float64
	var fT, A, fU, bg, fV, fW, fX, fY, fZ, f0, f1, f2, f3, oS, oT, oU float64
	var oV, oW, oX, oY, oZ, B, f4, bh, f5, C, f6, bi, f7, D, f8, bj float64
	var f9, E, ga, bk, gb, gc, gd, ge, o0, o1, j, gf, bl, gg, F, gh float64
	var bm, gi, o2, o3, o4, o5, o6, G, gj, bn, gk, H, gl, bo, gm, I float64
	var gn, bp, gp, J, gq, bq, gr, o7 float64
	gs = m.G0
	b = gs - 5440
	m.G0 = b
	if 33030144 <= uint32(b+3376) {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gt-(b+3376)) < 131073 {
		goto r
	}
	Fn935(m, b+3376)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	br = 0
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	ov = *(*float64)(unsafe.Add(a, uint32(l3)))
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iX == 7 {
		goto O
	}
	P = br
P:
	if P == 0 {
		Q = br
		goto Q
	}
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(d+P)+6)))
	Q = gv
Q:
	if Q == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+Q<<2&28)+uint32(_consts[159])))
	if int32(uint32(am)>>16) != Q {
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d+P)+12))
	bs = d + gw
	bt = am & 65535
	bu = bt << 3
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = iY
	ow = *(*float64)(unsafe.Add(a, uint32(bs+bu+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ow
R:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dh
	Fn801(m, b+3360, b+2560)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if gz != 7 {
		goto t
	}
	ox = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(ox) != 0 {
		goto t
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dj
	dk = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	Fn1541(m, b+3344, b+48, -1202919206)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i2
	Fn2643(m, b+3328, b+32, 103560, 1293776)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gC == 0 {
		goto S
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i6
	an = b + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ao < 6 {
		goto u
	}
	if ao&2147483519 == 67 {
		goto u
	}
	oy = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.B2i32(ao != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oy) != 0) != 0 {
		ap = an
		goto T
	}
u:
	ap = b
T:
	i7 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i8
c:
	m.G0 = b + 5440
	return
a:
	return
O:
	P = base.I32_trunc_sat_f64_u(ov)
	goto P
s:
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i0
	Fn1556(m, b+5424, b+2576, 98544, 1293704)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto R
t:
	bv = 0
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[100]))))
	aq = bw * 12
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	gD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102])))
	if uint32(gD) <= uint32(R) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101]))) = R + bx
	gE = *(*int32)(unsafe.Add(a, _consts[103]))
	gF = 72
	*(*uint8)(unsafe.Add(a, uint32(gE+int32(uint32(R)>>4)))) = uint8(gF)
	K = R
V:
	gH = 0
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	S = by + K
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = gH
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	bz = K + 16
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	base.MemoryFill(m, by+bz, int32(0), int32(32))
	T = d + K
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(K)
	oz = *(*float64)(unsafe.Add(a, uint32(l3)))
	jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jb == 7 {
		goto W
	}
	U = bA
X:
	if U == 0 {
		V = bv
		goto Y
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(d+U)+6)))
	V = gI
Y:
	if V == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+V<<2&28)+uint32(_consts[162])))
	if int32(uint32(ar)>>16) != V {
		goto v
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d+U)+12))
	bB = d + gJ
	bC = ar & 65535
	bD = bC << 3
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = jc
	oA = *(*float64)(unsafe.Add(a, uint32(bB+bD+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oA
Z:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dl
	Fn2643(m, b+3328, b+2528, 87840, 1293920)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(l1)
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jg
	bE = d + l1
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[163]))))
	oB = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[164])))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jh
	bF = 0
	gM = *(*int32)(unsafe.Add(a, _consts[64]))
	bG = Fn2512(m, bF, 6)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[59]))
	bH = bG + gN
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gM + 136
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(bG)
	dn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dn
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	do = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	Fn800(m, b+5424, b+2512, l1, b+2496, b+2480, b+2464, b+2448, b+2432, b+2416, b+2400, b+2384)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jq
	Fn805(m, b+5424, b, b+2368)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	gQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if gQ != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = a3
	bI = 0
	oC = *(*float64)(unsafe.Add(a, uint32(l3)))
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jr == 7 {
		goto ab
	}
	W = bI
ac:
	if W == 0 {
		X = bI
		goto ad
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(d+W)+6)))
	X = gR
ad:
	if X == 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+X<<2&28)+uint32(_consts[165])))
	if int32(uint32(as)>>16) != X {
		goto w
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d+W)+12))
	bJ = d + gS
	bK = as & 65535
	bL = bK << 3
	js = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = js
	oD = *(*float64)(unsafe.Add(a, uint32(bJ+bL+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oD
ae:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dp
	Fn802(m, b+5424, b+848)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(dr+-1) {
		goto af
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == 1 {
		goto x
	}
f:
	bR = 0
	oM = *(*float64)(unsafe.Add(a, uint32(l3)))
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jW == 7 {
		goto ag
	}
	aa = bR
ah:
	if aa == 0 {
		ab = bR
		goto ai
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+aa)+6)))
	ab = g8
ai:
	if ab == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+ab<<2&28)+uint32(_consts[166])))
	if int32(uint32(au)>>16) != ab {
		goto y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d+aa)+12))
	bS = d + g9
	bT = au & 65535
	bU = bT << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = jX
	oN = *(*float64)(unsafe.Add(a, uint32(bS+bU+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oN
aj:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dH
	Fn2643(m, b+5424, b+656, 98672, 1295216)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aK
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	j2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j3
	Fn1713(m, b+5424, b+640, b+624, b+608)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aM
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = a4
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fp = *(*float64)(unsafe.Add(a, uint32(l4)))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if dJ != 1 {
		goto ak
	}
	if dI != 1 {
		goto g
	}
	if base.F64_ne(fq, fp) != 0 {
		goto g
	}
z:
	dK = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dK
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dL
	Fn1541(m, b+5424, b+560, -1202919206)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dM
	Fn2643(m, b+5424, b+544, 103600, 1295288)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dO
	ak = b + 3296
A:
	fl = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fl
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fm
	ob = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fm
	Fn1541(m, b+3344, b+144, -1202919206)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oe
	Fn2643(m, b+5424, b+128, 103808, 1296512)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if oh == 1 {
		db = b + 3232
		goto al
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oj
	Fn1032(m, b+5424, b+112)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	db = b + 5424
al:
	I = *(*float64)(unsafe.Add(a, uint32(db)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	dd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
an:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if ok == 1 {
		de = b + 3328
		goto ao
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = om
	Fn1032(m, b+2928, b+96)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	de = b + 2928
ao:
	J = *(*float64)(unsafe.Add(a, uint32(de)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_s(dg | dd)
	iW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iW == 0 {
		goto ar
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oq
	aF = b + 80
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG < 6 {
		goto B
	}
	if aG&2147483519 == 67 {
		goto B
	}
	o7 = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(aG != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o7) != 0) != 0 {
		aH = aF
		goto as
	}
B:
	aH = b + 64
as:
	or = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = or
	os = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = os
	goto c
S:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	goto c
U:
	gG = Fn2534(m, bx, 72)
	a = m.M
	K = gG
	goto V
W:
	U = base.I32_trunc_sat_f64_u(oz)
	goto X
v:
	jd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = je
	Fn1556(m, b+5424, b+2544, 98544, 1293848)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto Z
g:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = a4
	e1 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e1
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aM
	Fn1541(m, b+5424, b+528, -1202919206)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e3
	Fn2643(m, b+5424, b+512, 103632, 1295360)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = nq
	if aM == 1 {
		j = a4
		goto at
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ns
	Fn1032(m, b+5424, b+496)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	j = o1
at:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
av:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if nt == 1 {
		cY = b + 3280
		goto aw
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nv
	Fn1032(m, b+2928, b+480)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cY = b + 2928
aw:
	F = *(*float64)(unsafe.Add(a, uint32(cY)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	c1 = c0 & cX
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_s(c1)
	c2 = b + 3264
	if c1 == 0 {
		ak = c2
		goto A
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nx
	Fn803(m, b+3216, l1, b+464)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e5
	e6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e5
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nz
	Fn1714(m, b+3312, b+448, b+432)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if iC != 7 {
		goto C
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.I32_trunc_sat_f64_u(o2) != 0 {
		goto C
	}
	e7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e7
	e8 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e7
	Fn1541(m, b+3184, b+176, -1202919206)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nB
	Fn2643(m, b+3168, b+160, 103744, 1296152)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	aE = b + 3168
az:
	a1 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a1
	ak = c2
	goto A
aa:
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dQ
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j9
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dQ
	Fn1714(m, b+3344, b+2352, b+2336)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kb
	Fn805(m, b+3360, b, b+2320)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	fr = base.F64_convert_i32_u(hi)
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = fr
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_add(fr, float64(-1))
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aN
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aN
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ke
	Fn1714(m, b+5424, b+2304, b+2288)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dS
	Fn805(m, b+3232, b, b+2272)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	oO = *(*float64)(unsafe.Add(a, uint32(l3)))
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kf == 7 {
		goto aA
	}
	ac = 0
aB:
	if ac == 0 {
		ad = bF
		goto aC
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(d+ac)+6)))
	ad = hl
aC:
	if ad == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+ad<<2&28)+uint32(_consts[167])))
	if int32(uint32(av)>>16) != ad {
		goto D
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d+ac)+12))
	bX = d + hm
	bY = av & 65535
	bZ = bY << 3
	kg = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = kg
	oP = *(*float64)(unsafe.Add(a, uint32(bX+bZ+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oP
aD:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dU
	Fn802(m, b+5424, b+2240)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(dW+-1) {
		goto aE
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = a3
	i = aI
	al = a3
aF:
	if i == 0 {
		goto aG
	}
	if i != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto G
	}
aG:
	dY = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dY
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dZ
	Fn1541(m, b+5424, b+928, -1202919206)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d0
	Fn2643(m, b+5424, b+912, 103560, 1296728)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ko
	ht = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ht == 0 {
		goto aH
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ks
	aw = b + 896
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax < 6 {
		goto H
	}
	if ax&2147483519 == 67 {
		goto H
	}
	oR = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(ax != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oR) != 0) != 0 {
		ay = aw
		goto aI
	}
H:
	ay = b + 880
aI:
	kt = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ku
	goto c
ab:
	W = base.I32_trunc_sat_f64_u(oC)
	goto ac
w:
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ju
	Fn1556(m, b+5424, b+864, 98544, 1294424)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto ae
x:
	bM = 0
	oE = *(*float64)(unsafe.Add(a, uint32(l3)))
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jx == 7 {
		goto aJ
	}
	Y = bM
aK:
	if Y == 0 {
		Z = bM
		goto aL
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(d+Y)+6)))
	Z = gW
aL:
	if Z == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+Z<<2&28)+uint32(_consts[168])))
	if int32(uint32(at)>>16) != Z {
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d+Y)+12))
	bN = d + gX
	bO = at & 65535
	bP = bO << 3
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = jy
	oF = *(*float64)(unsafe.Add(a, uint32(bN+bP+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oF
aM:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	Fn2643(m, b+3296, b+800, 4488, 1294568)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jC
aN:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if g0 != 7 {
		goto aO
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(oG) == 0 {
		goto h
	}
aO:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jE
	Fn2643(m, b+5424, b+784, 87784, 1294640)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = du
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jF
	if du != 1 {
		goto aP
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_eq(oH, float64(4)) != 0 {
		goto aQ
	}
aP:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jH
	Fn2643(m, b+5424, b+736, 87784, 1294856)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dv
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jI
	if dv != 1 {
		goto aR
	}
	oI = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_eq(oI, float64(3)) != 0 {
		goto h
	}
aR:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jK
	Fn2643(m, b+5424, b+720, 87784, 1294928)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dw
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jL
	if dw != 1 {
		goto aS
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_eq(oJ, float64(5)) != 0 {
		goto h
	}
aS:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jN
	Fn2643(m, b+5424, b+704, 87784, 1295000)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dx
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jO
	if dx != 1 {
		goto aT
	}
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_eq(oK, float64(27)) != 0 {
		goto h
	}
aT:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jQ
	Fn2643(m, b+5424, b+688, 4488, 1295072)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dy
	goto aN
af:
	if dr == 0 {
		goto f
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jw
	gV = Fn2518(m, b+832)
	a = m.M
	if gV == 0 {
		goto f
	}
	goto x
aJ:
	Y = base.I32_trunc_sat_f64_u(oE)
	goto aK
I:
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jA
	Fn1556(m, b+5424, b+816, 98544, 1294496)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto aM
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	oL = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bQ = base.B2i32(dD != 7) | base.B2i32(base.I32_trunc_sat_f64_u(oL) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bQ)
	if bQ != 1 {
		goto f
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jV
	goto f
h:
	dC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 0
	dD = dC
	goto J
aQ:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jS
	Fn2643(m, b+5424, b+768, 87856, 1294712)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dA
	Fn2643(m, b+3280, b+752, 72688, 1294784)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aJ
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jT
	if aJ != 0 {
		dD = aJ
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 0
	goto f
ag:
	aa = base.I32_trunc_sat_f64_u(oM)
	goto ah
y:
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jZ
	Fn1556(m, b+5424, b+672, 98544, 1295144)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto aj
ak:
	bV = base.I32_wrap_i64(dI)
	bW = base.I32_wrap_i64(dJ)
	if bW&-129 != 67 {
		goto aU
	}
	if bV&-129 == 67 {
		goto aV
	}
aU:
	if bW != bV {
		goto g
	}
	if base.I32_trunc_sat_f64_u(fq) == base.I32_trunc_sat_f64_u(fp) {
		goto z
	}
	goto g
aV:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j7
	hd = Fn2625(m, b+592, b+576)
	a = m.M
	if hd == 0 {
		goto g
	}
	goto z
aA:
	ac = base.I32_trunc_sat_f64_u(oO)
	goto aB
D:
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ki
	Fn1556(m, b+5424, b+2256, 98544, 1296584)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto aD
E:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = km
	Fn2643(m, b+5424, b+2208, 103856, 1296656)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aO
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aO
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	i = aO
	al = oQ
	goto aF
aE:
	if dW == 0 {
		goto F
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kk
	hp = Fn2518(m, b+2224)
	a = m.M
	if hp == 0 {
		goto F
	}
	goto E
G:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = i
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kx
	Fn2643(m, b+5424, b+2192, 98672, 1296800)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kB
	Fn1713(m, b+5424, b+2176, b+2160, b+2144)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kD
	d2 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d2
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d3
	Fn1541(m, b+3264, b+2128, -1202919206)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kF
	Fn2643(m, b+3216, b+2112, 103632, 1296872)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if kG == 1 {
		b0 = b + 3280
		goto aW
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kI
	Fn1032(m, b+5424, b+2096)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	b0 = b + 5424
aW:
	p = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aY:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if kJ == 1 {
		b3 = b + 3216
		goto aZ
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kL
	Fn1032(m, b+2928, b+2080)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	b3 = b + 2928
aZ:
	q = *(*float64)(unsafe.Add(a, uint32(b3)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kM
	Fn2643(m, b+5424, b+2064, 98672, 1296944)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aR
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kQ
	Fn1713(m, b+5424, b+2048, b+2032, b+2016)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kS
	d4 = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d4
	d5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d5
	Fn1541(m, b+5424, b+2000, -1202919206)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d6
	Fn2643(m, b+5424, b+1984, 103632, 1297016)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if kV == 1 {
		b6 = b + 3280
		goto a2
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kX
	Fn1032(m, b+5424, b+1968)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	b6 = b + 5424
a2:
	r = *(*float64)(unsafe.Add(a, uint32(b6)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a4:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if kY == 1 {
		b9 = b + 3216
		goto a5
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k0
	Fn1032(m, b+2928, b+1952)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	b9 = b + 2928
a5:
	s = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a6
	}
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a7:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d9
	Fn2643(m, b+5424, b+1936, 98672, 1297088)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aU
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aT
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k4
	Fn1713(m, b+3104, b+1920, b+1904, b+1888)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ea
	Fn2643(m, b+5424, b+1872, 98672, 1297160)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aW
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aV
	k7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k8
	Fn1713(m, b+3088, b+1856, b+1840, b+1824)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = la
	ec = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ec
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ed
	Fn1541(m, b+5424, b+1808, -1202919206)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ee
	Fn2643(m, b+5424, b+1792, 103632, 1297232)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if ld == 1 {
		cc = b + 3344
		goto a8
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lf
	Fn1032(m, b+5424, b+1776)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	cc = b + 5424
a8:
	t = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
ba:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if lg == 1 {
		cf = b + 3296
		goto bb
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = li
	Fn1032(m, b+2928, b+1760)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	cf = b + 2928
bb:
	ae = b5 & b2
	u = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	ci = ch & ce
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_s(ci)
	if ci != 0 {
		goto be
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lk
	eg = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eg
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eh
	Fn1541(m, b+5424, b+1744, -1202919206)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ei
	Fn2643(m, b+3200, b+1728, 103632, 1297304)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if ll == 1 {
		cj = b + 3264
		goto bf
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ln
	Fn1032(m, b+5424, b+1712)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	cj = b + 5424
bf:
	v = *(*float64)(unsafe.Add(a, uint32(cj)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bh:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if lo == 1 {
		cm = b + 3200
		goto bi
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lq
	Fn1032(m, b+2928, b+1696)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	cm = b + 2928
bi:
	w = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_s(co & cl)
be:
	az = cb & b8
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_s(ae)
	if ae == 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_s(az)
bl:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aX
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lt
	if 1 < uint64(aX+-1) {
		goto bm
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) == 1 {
		goto K
	}
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aY
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lG
	if 1 < uint64(aY+-1) {
		goto bn
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	fR = float64(0)
	if base.F64_gt(fQ, fR)|base.F64_lt(fQ, fR) == 1 {
		goto L
	}
k:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lU
	if ae == 0 {
		goto d
	}
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	fX = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	et = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if et != 1 {
		goto bo
	}
	if es != 1 {
		goto d
	}
	if base.F64_ne(fX, fW) != 0 {
		goto d
	}
b:
	ey = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ey
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ez
	Fn1541(m, b+5424, b+1424, -1202919206)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eA
	Fn2643(m, b+5424, b+1408, 103632, 1297520)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = md
	aA = b + 3296
bp:
	eI = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eI
	eK = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eK
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eL
	Fn1541(m, b+5424, b+1296, -1202919206)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eM
	Fn2643(m, b+5424, b+1280, 103560, 1297664)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if mC == 1 {
		cK = b + 3344
		goto bq
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mE
	Fn1032(m, b+5424, b+1264)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cK = b + 5424
bq:
	B = *(*float64)(unsafe.Add(a, uint32(cK)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto br
	}
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bs:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if mF == 1 {
		cN = b + 3296
		goto bt
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mH
	Fn1032(m, b+2928, b+1248)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	cN = b + 2928
bt:
	C = *(*float64)(unsafe.Add(a, uint32(cN)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bu
	}
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bv:
	ai = b + 3360
	if cP&cM != 0 {
		n = ai
		goto i
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mJ
	eO = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eO
	eP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eP
	Fn1541(m, b+5424, b+1232, -1202919206)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eQ
	Fn2643(m, b+5424, b+1216, 103808, 1297736)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if mM == 1 {
		cQ = b + 3280
		goto bw
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mO
	Fn1032(m, b+5424, b+1200)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cQ = b + 5424
bw:
	D = *(*float64)(unsafe.Add(a, uint32(cQ)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bx
	}
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
by:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if mP == 1 {
		cT = b + 3216
		goto bz
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mR
	Fn1032(m, b+2928, b+1184)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	cT = b + 2928
bz:
	E = *(*float64)(unsafe.Add(a, uint32(cT)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bB:
	if cV&cS != 0 {
		n = ai
		goto i
	}
	mS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mT
	Fn2642(m, b+5424, b+1168, 98544, 1299176, 1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eS
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eU
	eV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eV
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mV
	Fn1714(m, b+5424, b+1152, b+1136)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = mX
	ip = *(*int32)(unsafe.Add(a, uint32(T)))
	gc = base.F64_convert_i32_u(ip)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = gc
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_add(gc, float64(-1))
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aZ
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = m0
	Fn1714(m, b+3168, b+1120, b+1104)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = na
	Fn835(m, b+5424, l1, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if 1 < uint64(eW+-1) {
		goto bC
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	ge = float64(0)
	if base.F64_gt(gd, ge)|base.F64_lt(gd, ge) != 1 {
		goto l
	}
	n = ai
i:
	nf = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ng
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iv == 0 {
		goto bD
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nk
	aB = b + 960
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto M
	}
	if aC&2147483519 == 67 {
		goto M
	}
	o0 = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o0) != 0) != 0 {
		aD = aB
		goto bE
	}
M:
	aD = b + 944
bE:
	nl = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nm
	goto c
aH:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kw
	goto c
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		b1 = 0
		goto bF
	}
	fu = float64(4.294967296e+09)
	a5 = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), fu)), p)
	if base.F64_lt(a5, float64(0)) != 0 {
		goto bG
	}
	fv = a5
bH:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fv))
bF:
	b2 = b1
	goto aY
bG:
	fv = base.F64_add(a5, fu)
	goto bH
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		b4 = 0
		goto bI
	}
	fw = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), fw)), q)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto bJ
	}
	fx = a6
bK:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fx))
bI:
	b5 = b4
	goto a1
bJ:
	fx = base.F64_add(a6, fw)
	goto bK
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b7 = 0
		goto bL
	}
	fy = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), fy)), r)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto bM
	}
	fz = a7
bN:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fz))
bL:
	b8 = b7
	goto a4
bM:
	fz = base.F64_add(a7, fy)
	goto bN
a6:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		ca = 0
		goto bO
	}
	fA = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), fA)), s)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto bP
	}
	fB = a8
bQ:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fB))
bO:
	cb = ca
	goto a7
bP:
	fB = base.F64_add(a8, fA)
	goto bQ
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		cd = 0
		goto bR
	}
	fC = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), fC)), t)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto bS
	}
	fD = a9
bT:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fD))
bR:
	ce = cd
	goto ba
bS:
	fD = base.F64_add(a9, fC)
	goto bT
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cg = 0
		goto bU
	}
	fE = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), fE)), u)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto bV
	}
	fF = ba
bW:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fF))
bU:
	ch = cg
	goto bd
bV:
	fF = base.F64_add(ba, fE)
	goto bW
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ck = 0
		goto bX
	}
	fG = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), fG)), v)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto bY
	}
	fH = bb
bZ:
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fH))
bX:
	cl = ck
	goto bh
bY:
	fH = base.F64_add(bb, fG)
	goto bZ
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		cn = 0
		goto b0
	}
	fI = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), fI)), w)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto b1
	}
	fJ = bc
b2:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fJ))
b0:
	co = cn
	goto bk
b1:
	fJ = base.F64_add(bc, fI)
	goto b2
K:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lx
	ek = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = el
	Fn1541(m, b+5424, b+1664, -1202919206)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = em
	Fn2643(m, b+5424, b+1648, 103776, 1297376)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if lA == 1 {
		cp = b + 3296
		goto b3
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lC
	Fn1032(m, b+5424, b+1632)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	cp = b + 5424
b3:
	x = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto b4
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
b5:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if lD == 1 {
		cs = b + 3264
		goto b6
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lF
	Fn1032(m, b+2928, b+1616)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	cs = b + 2928
b6:
	y = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto b7
	}
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_s(cu & cr)
	goto j
bm:
	if aX == 0 {
		goto j
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lv
	hS = Fn2518(m, b+1680)
	a = m.M
	if hS == 0 {
		goto j
	}
	goto K
b4:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cq = 0
		goto b9
	}
	fM = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), fM)), x)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto ca
	}
	fN = bd
cb:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fN))
b9:
	cr = cq
	goto b5
ca:
	fN = base.F64_add(bd, fM)
	goto cb
b7:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		ct = 0
		goto cc
	}
	fO = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), fO)), y)
	if base.F64_lt(be, float64(0)) != 0 {
		goto cd
	}
	fP = be
ce:
	ct = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fP))
cc:
	cu = ct
	goto b8
cd:
	fP = base.F64_add(be, fO)
	goto ce
L:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lK
	eo = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ep
	Fn1541(m, b+5424, b+1584, -1202919206)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eq
	Fn2643(m, b+5424, b+1568, 103744, 1297448)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if lN == 1 {
		cv = b + 3280
		goto cf
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lP
	Fn1032(m, b+5424, b+1552)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	cv = b + 5424
cf:
	z = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto cg
	}
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ch:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if lQ == 1 {
		cy = b + 3216
		goto ci
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lS
	Fn1032(m, b+2928, b+1536)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	cy = b + 2928
ci:
	A = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cj
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_s(cA & cx)
	goto k
bn:
	if aY == 0 {
		goto k
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lI
	hX = Fn2518(m, b+1600)
	a = m.M
	if hX == 0 {
		goto k
	}
	goto L
cg:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cw = 0
		goto cl
	}
	fS = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), fS)), z)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto cm
	}
	fT = bf
cn:
	cw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fT))
cl:
	cx = cw
	goto ch
cm:
	fT = base.F64_add(bf, fS)
	goto cn
cj:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cz = 0
		goto co
	}
	fU = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), fU)), A)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto cp
	}
	fV = bg
cq:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fV))
co:
	cA = cz
	goto ck
cp:
	fV = base.F64_add(bg, fU)
	goto cq
m:
	if ae != 0 {
		goto cr
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mh
	L = b + 1392
	k = b + 1376
	h8 = m.G0
	f = h8 - 32
	m.G0 = f
	eC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if eC != 1 {
		goto cs
	}
	mi = *(*int64)(unsafe.Add(a, uint32(k)+8))
	oS = *(*float64)(unsafe.Add(a, uint32(L)))
	oT = *(*float64)(unsafe.Add(a, uint32(k)))
	af = base.B2i32(mi == 1) & base.F64_eq(oS, oT)
n:
	m.G0 = f + 32
	if af != 0 {
		goto ct
	}
cr:
	cH = b + 3104
	if az != 0 {
		ah = cH
		goto N
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mq
	N = b + 1360
	l = b + 1344
	ia = m.G0
	g = ia - 32
	m.G0 = g
	eD = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if eD != 1 {
		goto cu
	}
	mr = *(*int64)(unsafe.Add(a, uint32(l)+8))
	oW = *(*float64)(unsafe.Add(a, uint32(N)))
	oX = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = base.B2i32(mr == 1) & base.F64_eq(oW, oX)
o:
	m.G0 = g + 32
	if ag == 0 {
		ah = cH
		goto N
	}
ct:
	eE = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eE
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eF
	Fn1541(m, b+5424, b+1328, -1202919206)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eG
	Fn2643(m, b+5424, b+1312, 103808, 1297592)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mx
	ah = b + 3280
N:
	my = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mz
	aA = b + 3328
	goto bp
d:
	if az == 0 {
		goto e
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fY = *(*float64)(unsafe.Add(a, uint32(l4)))
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if ev != 1 {
		goto cv
	}
	if eu != 1 {
		goto e
	}
	if base.F64_ne(fZ, fY) != 0 {
		goto e
	}
	goto b
bo:
	cB = base.I32_wrap_i64(es)
	cC = base.I32_wrap_i64(et)
	if cC&-129 != 67 {
		goto cw
	}
	if cB&-129 == 67 {
		goto cx
	}
cw:
	if cC != cB {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fX) != base.I32_trunc_sat_f64_u(fW) {
		goto d
	}
	goto b
cx:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lY
	h2 = Fn2625(m, b+1520, b+1504)
	a = m.M
	if h2 != 0 {
		goto b
	}
	goto d
e:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if 1 < uint64(ew+-1) {
		goto cy
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	f1 = float64(0)
	if base.F64_gt(f0, f1)|base.F64_lt(f0, f1) != 1 {
		goto p
	}
	goto b
cv:
	cD = base.I32_wrap_i64(eu)
	cE = base.I32_wrap_i64(ev)
	if cE&-129 != 67 {
		goto cz
	}
	if cD&-129 == 67 {
		goto cA
	}
cz:
	if cE != cD {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fZ) != base.I32_trunc_sat_f64_u(fY) {
		goto e
	}
	goto b
cA:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l7
	h3 = Fn2625(m, b+1488, b+1472)
	a = m.M
	if h3 != 0 {
		goto b
	}
	goto e
p:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(ex+-1) {
		goto cB
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	f3 = float64(0)
	if base.F64_gt(f2, f3)|base.F64_lt(f2, f3) == 1 {
		goto b
	}
	goto m
cy:
	if ew == 0 {
		goto p
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l9
	h4 = Fn2518(m, b+1456)
	a = m.M
	if h4 != 0 {
		goto b
	}
	goto p
cB:
	if ex == 0 {
		goto m
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mb
	h5 = Fn2518(m, b+1440)
	a = m.M
	if h5 == 0 {
		goto m
	}
	goto b
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cG = base.I32_wrap_i64(eC)
	if cG&-129 != 67 {
		goto cC
	}
	if cF&-129 == 67 {
		mj = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = mj
		mk = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = mk
		ml = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = ml
		mm = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = mm
		h9 = Fn2625(m, f+16, f)
		a = m.M
		af = h9
		goto n
	}
cC:
	if cG != cF {
		af = 0
		goto n
	}
	oU = *(*float64)(unsafe.Add(a, uint32(L)))
	oV = *(*float64)(unsafe.Add(a, uint32(k)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(oU) == base.I32_trunc_sat_f64_u(oV))
	goto n
cu:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cJ = base.I32_wrap_i64(eD)
	if cJ&-129 != 67 {
		goto cD
	}
	if cI&-129 == 67 {
		ms = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = ms
		mt = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = mt
		mu = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = mu
		mv = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = mv
		ib = Fn2625(m, g+16, g)
		a = m.M
		ag = ib
		goto o
	}
cD:
	if cJ != cI {
		ag = 0
		goto o
	}
	oY = *(*float64)(unsafe.Add(a, uint32(N)))
	oZ = *(*float64)(unsafe.Add(a, uint32(l)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(oY) == base.I32_trunc_sat_f64_u(oZ))
	goto o
br:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		cL = 0
		goto cE
	}
	f4 = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), f4)), B)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto cF
	}
	f5 = bh
cG:
	cL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f5))
cE:
	cM = cL
	goto bs
cF:
	f5 = base.F64_add(bh, f4)
	goto cG
bu:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		cO = 0
		goto cH
	}
	f6 = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), f6)), C)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto cI
	}
	f7 = bi
cJ:
	cO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f7))
cH:
	cP = cO
	goto bv
cI:
	f7 = base.F64_add(bi, f6)
	goto cJ
bx:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cR = 0
		goto cK
	}
	f8 = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), f8)), D)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto cL
	}
	f9 = bj
cM:
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f9))
cK:
	cS = cR
	goto by
cL:
	f9 = base.F64_add(bj, f8)
	goto cM
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		cU = 0
		goto cN
	}
	ga = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), ga)), E)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto cO
	}
	gb = bk
cP:
	cU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gb))
cN:
	cV = cU
	goto bB
cO:
	gb = base.F64_add(bk, ga)
	goto cP
l:
	eX = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eX
	eY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eY
	Fn1541(m, b+5424, b+992, -1202919206)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eZ
	Fn2643(m, b+5424, b+976, 103808, 1299248)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ne
	n = b + 3216
	goto i
bC:
	if eW == 0 {
		goto l
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nc
	is = Fn2518(m, b+1008)
	a = m.M
	if is != 0 {
		n = ai
		goto i
	}
	goto l
bD:
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = no
	goto c
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		cW = 0
		goto cQ
	}
	gf = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), gf)), j)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cR
	}
	gg = bl
cS:
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gg))
cQ:
	cX = cW
	goto av
cR:
	gg = base.F64_add(bl, gf)
	goto cS
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		cZ = 0
		goto cT
	}
	gh = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), gh)), F)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto cU
	}
	gi = bm
cV:
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gi))
cT:
	c0 = cZ
	goto ay
cU:
	gi = base.F64_add(bm, gh)
	goto cV
C:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nD
	Fn805(m, b+3184, b, b+416)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nF
	Fn2643(m, b+3168, b+400, 98672, 1296224)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nL
	Fn1713(m, b+5424, b+384, b+368, b+352)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nN
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e9
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e9
	nO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nP
	O = b + 336
	o = b + 320
	iI = m.G0
	h = iI - 32
	m.G0 = h
	fa = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if fa != a0 {
		goto cW
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	o3 = *(*float64)(unsafe.Add(a, uint32(O)))
	o4 = *(*float64)(unsafe.Add(a, uint32(o)))
	aj = base.B2i32(nQ == 1) & base.F64_eq(o3, o4)
q:
	m.G0 = h + 32
	if aj != 0 {
		goto cX
	}
	fb = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fb
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fc
	nV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fc
	Fn1541(m, b+3136, b+304, -1202919206)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nY
	Fn2643(m, b+3120, b+288, 103776, 1296296)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if nZ == 1 {
		c5 = b + 3152
		goto cY
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n1
	Fn1032(m, b+5424, b+272)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	c5 = b + 5424
cY:
	G = *(*float64)(unsafe.Add(a, uint32(c5)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto cZ
	}
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
c0:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if n2 == 1 {
		c8 = b + 3120
		goto c1
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n4
	Fn1032(m, b+2928, b+256)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	c8 = b + 2928
c1:
	H = *(*float64)(unsafe.Add(a, uint32(c8)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto c2
	}
	da = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
c3:
	if da&c7 == 0 {
		goto c4
	}
cX:
	fd = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fd
	fe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fe
	Fn1541(m, b+5424, b+240, -1202919206)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	Fn2643(m, b+5424, b+224, 103776, 1296368)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n6
c5:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = oa
	aE = b + 3152
	goto az
c4:
	fh = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fh
	fi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fi
	Fn1541(m, b+5424, b+208, -1202919206)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fj
	Fn2643(m, b+5424, b+192, 103744, 1296440)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = n8
	goto c5
cW:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c4 = base.I32_wrap_i64(fa)
	if c4&-129 != 67 {
		goto c6
	}
	if c3&-129 == 67 {
		nR = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = nR
		nS = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = nS
		nT = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(h))) = nT
		nU = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = nU
		iJ = Fn2625(m, h+16, h)
		a = m.M
		aj = iJ
		goto q
	}
c6:
	if c4 != c3 {
		aj = 0
		goto q
	}
	o5 = *(*float64)(unsafe.Add(a, uint32(O)))
	o6 = *(*float64)(unsafe.Add(a, uint32(o)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(o5) == base.I32_trunc_sat_f64_u(o6))
	goto q
cZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		c6 = 0
		goto c7
	}
	gj = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), gj)), G)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto c8
	}
	gk = bn
c9:
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gk))
c7:
	c7 = c6
	goto c0
c8:
	gk = base.F64_add(bn, gj)
	goto c9
c2:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		c9 = 0
		goto da
	}
	gl = float64(4.294967296e+09)
	bo = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), gl)), H)
	if base.F64_lt(bo, float64(0)) != 0 {
		goto db
	}
	gm = bo
dc:
	c9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gm))
da:
	da = c9
	goto c3
db:
	gm = base.F64_add(bo, gl)
	goto dc
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		dc = 0
		goto dd
	}
	gn = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), gn)), I)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto de
	}
	gp = bp
df:
	dc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gp))
dd:
	dd = dc
	goto an
de:
	gp = base.F64_add(bp, gn)
	goto df
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		df = 0
		goto dg
	}
	gq = float64(4.294967296e+09)
	bq = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), gq)), J)
	if base.F64_lt(bq, float64(0)) != 0 {
		goto dh
	}
	gr = bq
di:
	df = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gr))
dg:
	dg = df
	goto aq
dh:
	gr = base.F64_add(bq, gq)
	goto di
ar:
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ou
	goto c
}
