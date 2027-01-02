package p82

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p81"
	"unsafe"
)

func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ew, b, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, Z, eJ int32
	var eK, eL, eM, aO, aP, eN, aa, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, aQ, e1, e2, e3, ab, aR, e4, e5, aS, w, aT, e6 int32
	var e7, e8, aU, e9, aV, fa, fb, aW, fc, fd, fe, ff, ac, aX, fg, fh int32
	var fi, fj, fk, fl, fm, fn, aY, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, aZ, fA, fB, fC, fD, fE, fF, fG, fH, fI, f, a0, J int32
	var a1, x, ad, A, a2, fJ, fK, a3, fL, fM, fN, ae, fO, a4, h, a5 int32
	var af, fP, fQ, fR, a6, fS, fT, fU, fV, fW, fX, fY, a7, a8, i, a9 int32
	var ag, fZ, f0, f1, ba, f2, f3, f4, f5, f6, f7, f8, f9, ga, ah, gb int32
	var bb, K, gc, gd, ge, bc, L, bd, be, ai, gf, gg, B, bf, bg, gh int32
	var gi, gj, bh, bi, bj, bk, bl, gk, bm, bn, gl, gm, gn, gp, gq, bo int32
	var bp, bq, gr, gs, N, O, gt, br, bs, bt, d, bu, bv, gu, gv, gw int32
	var gx, gy, gz, bw, aj, gA, e, bx, gB, gC, by, gD, ak, gE, gF, gG int32
	var bz, bA, gH, gI, gJ, gK, gL, g, C, bB, bC, j, bD, al, gM, gN int32
	var gO, bE, gP, gQ, gR, gS, gT, bF, gU, gV, bG, y, gW, bH, gX, gY int32
	var gZ, bI, z, bJ, g0, g1, P, Q, bK, g2, g3, g4, g5, k, g6, bL int32
	var bM, am, g7, g8, g9, bN, ha, hb, hc, bO, an, hd, he, hf, bP, hg int32
	var hh, hi, hj, hk, bQ, hl, hm, hn, ho, hp int32
	var c, hq, hr, bR, bS, bT, hs, ht, bU, bV, hu, hv, hw, hx, bW, hy int64
	var hz, ao, bX, hA, hB, D, hC, hD, hE, hF, hG, hH, hI, bY, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, ap, hT, hU, hV, bZ, hW, hX, b0 int64
	var hY, hZ, b1, h0, h1, h2, h3, b2, b3, b4, b5, aq, h4, h5, h6, h7 int64
	var h8, R, b6, h9, ia, ib, ic, b7, b8, id, ie, ig, ih, ar, ii, ij int64
	var ik, b9, il, ca, cb, im, in, io, ip, iq, ir, as, S, is, it, iu int64
	var cc, iv, cd, ce, iw, ix, cf, cg, iy, iz, ch, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, ci, cj, iJ, iK, iL, iM, at, iN, iO, iP, iQ, ck int64
	var iR, iS, cl, iT, iU, iV, cm, cn, co, cp, iW, iX, iY, iZ, i0, i1 int64
	var T, i2, i3, i4, i5, i6, i7, cq, cr, cs, ct, cu, cv, i8, i9, ja int64
	var jb, cw, cx, jc, jd, je, jf, jg, jh, ji, jj, cy, jk, jl, cz, cA int64
	var au, av, cB, cC, jm, jn, jo, jp, cD, cE, cF, cG, cH, jq, jr, js int64
	var jt, ju, cI, cJ, jv, jw, jx, jy, jz, jA, jB, jC, aw, jD, jE, jF int64
	var jG, cK, jH, jI, jJ, jK, cL, cM, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var l, cN, cO, jT, cP, jU, jV, jW, ax, ay, jX, jY, jZ, j0, j1, j2 int64
	var j3, n, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, cQ, cR, kt, cS, ku int64
	var kv, kw, kx, ky, az, kz, kA, kB, kC, o, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, cT, cU, kW int64
	var cV, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, cW, k8, cX, cY int64
	var k9, la, cZ, lb, U, lc, ld, le, lf, V, lg, lh, li, lj, lk, ll int64
	var lm, ln, c0, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int64
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l6, l7, l8, c1, l9, ma, mb int64
	var c2, c3, mc, md, me, mf, mg, mh, c4, c5, mi, mj, mk, ml, W, mm int64
	var mn, mo, mp, c6, mq, c7, c8, mr, ms, c9, da, p, mt, mu, mv, mw int64
	var q, db, dc, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int64
	var dd, de, mK, df, mL, mM, mN, aA, aB, mO, r, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, dg, dh int64
	var m8, di, m9, na, nb, nc, nd, aC, ne, nf, ng, dj, dk, dl, dm, nh int64
	var ni, nj, nk, nl, dn, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, do, nD, nE, nF, nG, nH, dp, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, aD, nV, dq, nW, nX, dr int64
	var ds, aE, dt, X, s, nY, aF, du, nZ, n0, aG, aH, dv, dw, n1, n2 int64
	var n3, n4, dx, dy, n5, n6, n7, n8, aI, dz, dA, t, dB, dC, n9, oa int64
	var dD, dE, ob, oc, od, oe, of, dF, dG, og, oh, oi, oj, dH, aJ, ok int64
	var dI, ol, dJ, om, dK, dL, dM, on, oo, dN, op, oq, or, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, dO, dP, dQ, aK, dR, oK, dS, aL, dT, dU, dV, dW, dX float64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, oL, d8, Y, d9, oM, oN float64
	var oO, oP, oQ, ea, eb, oR, ec, ed, oS, oT, oU, ee, ef, oV, oW, eg float64
	var eh, oX, ei, ej, E, ek, el, F, oY, oZ, o0, o1, G, o2, o3, u float64
	var H, o4, o5, em, aM, en, o6, o7, o8, eo, ep, o9, I, pa, v, eq float64
	var pb, pc, pd, pe, pf, pg, er, ph, pi, es, pj, aN, pk, pl, et, eu float64
	var ev float64
	ew = m.G0
	b = ew - 6016
	m.G0 = b
	if 33030144 <= uint32(b+3968) {
		goto O
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ex-(b+3968)) < 131073 {
		goto O
	}
	Fn8678(m, b+3968)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
O:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ez != 0 {
		goto au
	}
	Fn9120(m, b+3952, 2)
	a = m.M
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l4))) = hr
au:
	eA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eA != 0 {
		goto av
	}
	Fn9120(m, b+3472, 2)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bS
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l5))) = bS
av:
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bT == 0 {
		goto P
	}
	if bT != 7 {
		goto aw
	}
	oH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(oH) == 0 {
		goto P
	}
aw:
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ht
	Fn10157(m, b+3472, b+2960, 502072, 4375824)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bU
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hv
	Fn10157(m, b+3904, b+2944, 502088, 4375896)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = hx
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bW == 0 {
		goto Q
	}
	if bW != 7 {
		goto ax
	}
	oI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(oI) == 0 {
		goto Q
	}
ax:
	hy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hz
	Fn10157(m, b+3472, b+2928, 502104, 4375968)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ao
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bX
	if ao != 0 {
		goto R
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.I32_trunc_sat_f64_u(oJ) != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = 4682408805349195776
R:
	hA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hB
	Fn10157(m, b+3472, b+2912, 502120, 4376040)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = D
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hE
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	Fn479(m, b+3472, l1, b+2896)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hG
	Fn485(m, b+3872, b+2880)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hI
	Fn478(m, b+3856, l1, b+2864)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(bY+-1) {
		goto ay
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	dQ = float64(0)
	Z = base.F64_gt(dP, dQ) | base.F64_lt(dP, dQ)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	aK = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = aK
	dR = float64(0)
	if base.F64_gt(aK, dR)|base.F64_lt(aK, dR) != 0 {
		goto az
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hM
	Fn9551(m, b+3472, b+2832)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+base.I32_trunc_sat_f64_u(oK))))
	if eL != 0 {
		goto aA
	}
	dS = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = dS
az:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hS
	Fn10157(m, b+3472, b+2816, 502240, 4376616)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ap
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = hT
	if 1 < uint64(ap+-1) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 2
	aL = float64(0)
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	aO = base.F64_gt(dT, aL) | base.F64_lt(dT, aL)
	if aO != 0 {
		goto aD
	}
	dU = float64(1)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = dU
	if aO == 0 {
		goto k
	}
T:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(b0+-1) {
		goto aF
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) != 1 {
		goto l
	}
c:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if 1 < uint64(cj+-1) {
		goto aG
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto U
	}
e:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if aw == 0 {
		goto f
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	aZ = base.I32_trunc_sat_f64_u(oW)
	if aw != 7 {
		goto aH
	}
	if aZ == 0 {
		goto f
	}
aH:
	if base.I32_wrap_i64(aw) != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+aZ)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(fB)
aJ:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(cK+-1) {
		goto aK
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto V
	}
f:
	br = b + 3472
	bs = 2
	Fn9120(m, br, bs)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c2
	bt = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = Fn10106(m, bt, bs)
	a = m.M
	bv = d + bu
	*(*int32)(unsafe.Add(a, uint32(bv))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(bu)
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = md
	Fn9551(m, br, b+960)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = mf
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	gv = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(o6))+12))
	if gv == 0 {
		goto aL
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mh
	Fn10157(m, b+3472, b+944, 435952, 4378704)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c4
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mj
	Fn9881(m, b+3472, b+928, b+912)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ml
aM:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c6
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mq
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c7
	c8 = c6 & 4294967295
	if c8 == 72 {
		goto aN
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ms
	Fn9115(m, b+3472, b+864)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c9
	Fn10116(m, b+848)
	a = m.M
aN:
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	bw = base.I32_trunc_sat_f64_u(o7)
	aj = d + bw
	gA = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = 0
g:
	if c8 != 72 {
		goto aO
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bx <= e {
		goto m
	}
	if uint32(bx) <= uint32(e) {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(gB) <= uint32(e) {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+gC+e<<3)))
	if p == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(p) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = p
o:
	de = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = de
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mK
	if base.I32_wrap_i64(de) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(bw)
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = df
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mL
	Fn9424(m, b+3472, b+736, e)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mN
aQ:
	g = e + 1
	C = b + 3760
p:
	aA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	if bB != 72 {
		goto aR
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if mO != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto W
	}
	j = base.I32_trunc_sat_f64_u(I)
aS:
	if 2147483646 < uint32(j) {
		goto X
	}
	if base.F64_ne(I, base.F64_convert_i32_u(j)) != 0 {
		goto X
	}
	pa = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bD = base.I32_trunc_sat_f64_u(pa)
	al = d + bD
	gM = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(gM) <= uint32(j) {
		goto r
	}
	gN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(gN) <= uint32(j) {
		goto r
	}
	gO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+gO+j<<3)))
	if r == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(r) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = r
s:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dh
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = m8
	if base.I32_wrap_i64(dh) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bD)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = m9
	Fn9424(m, b+3472, b+624, j)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = nb
aU:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nd
t:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aC
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ne
	if base.I32_wrap_i64(aC) != 1 {
		goto h
	}
	if aC == 1 {
		bF = b + 3504
		goto aV
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ng
	Fn9067(m, b+3472, b+608)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bF = b + 3472
aV:
	v = *(*float64)(unsafe.Add(a, uint32(bF)))
	if base.F64_gt(v, float64(0)) == 0 {
		goto u
	}
	if base.F64_le(v, float64(2.147483647e+09)) == 0 {
		goto u
	}
	if base.F64_ne(v, base.F64_trunc(v)) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = 0
h:
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nO
	g3 = Fn10129(m, b+400, 214592, 4)
	a = m.M
	if g3 == 0 {
		goto aW
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nQ
	Fn483(m, b+3760, l1, b+384)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
aX:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aD
	er = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	k = base.I32_wrap_i64(nV)
	if uint32(k+-80) < 12 {
		aH = aD
		goto Y
	}
	dq = 0
	if k == 72 {
		X = dq
		goto Z
	}
	if k == 195 {
		X = dq
		goto Z
	}
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nX
	Fn9115(m, b+3472, b+336)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	Fn10116(m, b+320)
	a = m.M
	ph = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	bL = base.I32_trunc_sat_f64_u(ph)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	dt = aE & 4294967295
	if dt != 0 {
		goto aa
	}
	if bL != 0 {
		goto aa
	}
	X = aE
Z:
	if k != 72 {
		aH = X
		goto Y
	}
	bM = base.I32_trunc_sat_f64_u(er)
	am = d + bM
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if g7 == 0 {
		goto i
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if g8 == 0 {
		goto i
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+g9)))
	if s == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(s) {
		goto aY
	}
	aG = 1
	aN = base.F64_reinterpret_i64(s)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = aN
	aI = X
ac:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dz
	if k != 72 {
		goto aZ
	}
	bO = base.I32_trunc_sat_f64_u(er)
	an = d + bO
	hd = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(hd) < 2 {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(he) <= 1 {
		goto v
	}
	hf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+hf)+8))
	if t == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(t) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = t
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aJ
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ok
	if base.I32_wrap_i64(aJ) != 0 {
		dK = aJ
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bO)
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dI
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ol
	Fn9424(m, b+3472, b+128, 1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dJ
	om = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = om
	dK = dJ
a1:
	pl = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	dL = dK
	et = pl
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dL
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = et
	bQ = 0
	dM = aI
a3:
	if dM != 0 {
		goto a4
	}
	if bQ == 0 {
		goto a5
	}
a4:
	Fn10117(m)
	a = m.M
	on = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oo
	Fn9116(m, b+3472, b+112)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
a5:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if 1 < uint64(dN+-1) {
		goto a6
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		e = g
		goto g
	}
a7:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if hn != 1 {
		goto a8
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ow
	Fn9292(m, b+3472, b+32, b+16, b)
	a = m.M
	ho = m.ExcPending
	if ho == 0 {
		ox = *(*int64)(unsafe.Add(a, uint32(b)+3480))
		*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ox
		oy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
		*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oy
		e = g
		goto g
	}
a:
	return
x:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 0
	goto e
ad:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jA
	goto x
y:
	cI = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cJ
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cJ
	Fn9179(m, b+3472, b+2064, b+2048)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jy
	goto ad
Q:
	Fn10017(m, 42, 96968)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96968)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if base.B2i32(bY == 0) != 0 {
		Z = 0
		goto S
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hK
	eI = Fn10003(m, b+2848)
	a = m.M
	Z = eI
	goto S
aA:
	dS = float64(1)
	goto aB
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if 1 < uint64(bZ+-1) {
		goto a9
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dX = float64(0)
	aa = base.F64_gt(dW, dX) | base.F64_lt(dW, dX) ^ 1
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aa)
	goto T
aC:
	if ap != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = 4607182418800017408
	goto k
aD:
	dU = aL
	goto aE
ba:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hV
	aP = Fn10003(m, b+2800)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 2
	if aP != 0 {
		goto bb
	}
	dV = float64(1)
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = dV
	if aP != 0 {
		goto T
	}
	goto k
bb:
	dV = float64(0)
	goto bc
a9:
	if base.B2i32(bZ == 0) != 0 {
		aa = 1
		goto ae
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hX
	eN = Fn10003(m, b+2784)
	a = m.M
	aa = base.B2i32(eN == 0)
	goto ae
l:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(b1+-1) {
		goto bd
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) == 1 {
		goto af
	}
	goto c
aF:
	if b0 == 0 {
		goto l
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hZ
	eO = Fn10003(m, b+2768)
	a = m.M
	if eO != 0 {
		goto c
	}
	goto l
af:
	h2 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h2
	h3 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h3
	Fn10157(m, b+3472, b+2736, 316032, 4376688)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b2
	Fn10157(m, b+3472, b+2720, 316048, 4376760)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b4
	Fn10157(m, b+3824, b+2704, 502272, 4376832)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = aq
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = h4
	if 1 < uint64(aq+-1) {
		goto be
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) != 1 {
		goto z
	}
j:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if ci == 0 {
		goto bf
	}
	if ci != 7 {
		goto c
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.I32_trunc_sat_f64_u(oQ) != 0 {
		goto c
	}
bf:
	aU = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = Fn10106(m, aU, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9+aV))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(aV)
	goto c
bd:
	if b1 == 0 {
		goto c
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h1
	eP = Fn10003(m, b+2752)
	a = m.M
	if eP == 0 {
		goto c
	}
	goto af
z:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h8
	Fn10157(m, b+3472, b+2672, 502288, 4376904)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = R
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = R
	if 1 < uint64(R+-1) {
		goto bg
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) != 1 {
		goto A
	}
ag:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ar
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ii
	if 1 < uint64(ar+-1) {
		goto bh
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto B
	}
ah:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if as == 0 {
		goto j
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if as != 7 {
		goto bi
	}
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto j
	}
bi:
	if base.B2i32(D == 0) == 0 {
		goto bj
	}
	Y = float64(1)
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = Y
	d9 = float64(0)
	if base.F64_gt(Y, d9)|base.F64_lt(Y, d9) != 0 {
		goto bl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = D
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = S
	is = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iu
	Fn9870(m, b+3472, b+2512, b+2496, b+2480)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(l1)
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = ab + l1
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+160)))
	oM = *(*float64)(unsafe.Add(a, uint32(aR)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cc
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iv
	Fn10157(m, b+3472, b+2464, 482392, 4377264)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cd
	iw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ix
	Fn10157(m, b+3472, b+2448, 502328, 4377336)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cf
	aS = 2
	Fn9120(m, b+3744, aS)
	a = m.M
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	w = ab + base.I32_trunc_sat_f64_u(oN)
	oO = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = oO
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(iy)
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = oP
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(iz)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if aT != 0 {
		goto bm
	}
	e6 = Fn10115(m, 502352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(e6)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ch
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iC
	Fn9394(m, b+3472, b+2432, 2305248, b+2416)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
bn:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iI
	Fn9870(m, b+3936, b+2400, b+2384, b+2368)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto j
be:
	if aq == 0 {
		goto z
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h6
	eT = Fn10003(m, b+2688)
	a = m.M
	if eT != 0 {
		goto j
	}
	goto z
A:
	ib = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ib
	ic = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ic
	Fn10157(m, b+3472, b+2640, 316032, 4376976)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b7
	Fn10157(m, b+3808, b+2624, 316048, 4377048)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ie
	Fn10157(m, b+3792, b+2608, 502304, 4377120)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ih
	goto ag
bg:
	if R == 0 {
		goto A
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ia
	eV = Fn10003(m, b+2656)
	a = m.M
	if eV != 0 {
		goto ag
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(l1)
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = e0 + l1
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+160)))
	oL = *(*float64)(unsafe.Add(a, uint32(aQ)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b9
	il = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = il
	Fn10157(m, b+3776, b+2576, 487008, 4377192)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ca
	im = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ip
	Fn9870(m, b+3472, b+2560, b+2544, b+2528)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ir
	goto ah
bh:
	if ar == 0 {
		goto B
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ik
	eZ = Fn10003(m, b+2592)
	a = m.M
	if eZ != 0 {
		goto ah
	}
	goto B
bj:
	Y = base.F64_convert_i32_u(base.B2i32(D == 7) & base.B2i32(base.I32_trunc_sat_f64_u(dO) == 0))
	goto bk
bm:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aT)
	goto bn
U:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iM
	fb = Fn10129(m, b+2336, 502384, 9)
	a = m.M
	if fb == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if at == 0 {
		goto d
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	aW = base.I32_trunc_sat_f64_u(oR)
	if at != 7 {
		goto bo
	}
	if aW == 0 {
		goto d
	}
bo:
	if base.I32_wrap_i64(at) != 72 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+aW)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(fd)
bq:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(ck+-1) {
		goto br
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) != 1 {
		goto d
	}
	goto e
aG:
	if cj == 0 {
		goto e
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iK
	fa = Fn10003(m, b+2352)
	a = m.M
	if fa == 0 {
		goto e
	}
	goto U
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(l1)
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = ac + l1
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+192)))
	oS = *(*float64)(unsafe.Add(a, uint32(aX)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cl
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iT
	Fn9551(m, b+3472, b+2288)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = iV
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[6]))
	fj = Fn10113(m, fi+4326, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(fj)
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	fk = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(oT))+12))
	if fk == fh {
		goto bs
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cm
	Fn10157(m, b+3760, b+2272, 97256, 4377408)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = co
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iZ
	Fn9870(m, b+3472, b+2256, b+2240, b+2224)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i1
bt:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+3800))
	if aY == 81 {
		goto bu
	}
	if aY != 72 {
		goto bv
	}
	oU = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	fo = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(oU))+12))
	if fo == 0 {
		goto bw
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cq
	Fn10157(m, b+3728, b+2032, 97264, 4377480)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ct
	cu = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cs
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = i9
	Fn9870(m, b+3472, b+2016, b+2000, b+1984)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jb
bx:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jh
	goto x
bp:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iO
	Fn9872(m, b+3472, b+2320)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = iQ
	goto bq
br:
	if ck == 0 {
		goto d
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iS
	ff = Fn10003(m, b+2304)
	a = m.M
	if ff != 0 {
		goto e
	}
	goto d
bs:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = T
	Fn8733(m, b+3472, b+2208, b+2192, b+2176)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i7
	goto bt
bv:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cD
	Fn10157(m, b+3472, b+1936, 97264, 6247248)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	oV = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = oV
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cF
	cG = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cF
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = js
	Fn9870(m, b+3472, b+1920, b+1904, b+1888)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ju
	goto x
bu:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jj
	Fn8778(m, b+3376, b+2160)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(cy+-1) {
		goto by
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) == 1 {
		goto ai
	}
	goto y
bw:
	cw = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cx
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cx
	Fn9192(m, b+3472, b+1968, b+1952)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jf
	goto bx
ai:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cz
	Fn10157(m, b+3472, b+2128, 97264, 4377552)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = au
	cB = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = au
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jn
	Fn9870(m, b+3472, b+2112, b+2096, b+2080)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jp
	goto ad
by:
	if cy == 0 {
		goto y
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jl
	fs = Fn10003(m, b+2144)
	a = m.M
	if fs == 0 {
		goto y
	}
	goto ai
aI:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jE
	Fn9872(m, b+3472, b+1872)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = jG
	goto aJ
V:
	jJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jK
	Fn10157(m, b+3472, b+1840, 502328, 4378488)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cM
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cL
	Fn487(m, b+3696, l1, b+1824, b+1808)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jO
	fG = Fn10129(m, b+1792, 502384, 9)
	a = m.M
	if fG == 0 {
		goto aj
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jQ
	Fn9551(m, b+3472, b+1776)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jS
	fI = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	oX = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	a0 = base.I32_trunc_sat_f64_u(oX)
	J = f + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a1 < 1 {
		goto aj
	}
	x = f + l1
	ei = base.F64_convert_i32_u(l1)
	ad = f
	A = fI
	a2 = a1
bz:
	if uint32(a2) <= uint32(A) {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fJ) <= uint32(A) {
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ad+fK)))
	if l == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(l) {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = l
D:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cO
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jT
	if base.I32_wrap_i64(cO) != 0 {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(a0)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cP
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jU
	Fn9424(m, b+3472, b+1760, A)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jW
bB:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ax
	fM = Fn10129(m, b+1744, 489072, 4)
	a = m.M
	if fM != 0 {
		goto ak
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jY
	fN = Fn10129(m, b+1728, 489056, 2)
	a = m.M
	if fN != 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = ei
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x)+192)))
	ej = *(*float64)(unsafe.Add(a, uint32(x)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = ej
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = base.I64_extend_i32_u(ae) & 255
	fO = Fn10129(m, b+1664, 489080, 12)
	a = m.M
	if fO == 0 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = 4692147867031175168
bD:
	if ae&255 != 72 {
		goto bE
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if j3 != 1 {
		goto E
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto al
	}
	h = base.I32_trunc_sat_f64_u(E)
bF:
	if 2147483646 < uint32(h) {
		goto am
	}
	if base.F64_ne(E, base.F64_convert_i32_u(h)) != 0 {
		goto am
	}
	a5 = base.I32_trunc_sat_f64_u(ej)
	af = f + a5
	fP = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(fP) <= uint32(h) {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(fQ) <= uint32(h) {
		goto F
	}
	fR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+fR+h<<3)))
	if n == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(n) {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = n
G:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cR
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kt
	if base.I32_wrap_i64(cR) != 0 {
		goto bH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(a5)
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cS
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ku
	Fn9424(m, b+3472, b+1552, h)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = kw
bH:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ky
H:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = az
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = kz
	if 1 < uint64(az+-1) {
		goto bI
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto an
	}
ao:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lW
	Fn9074(m, b+3232, b+1056)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l6
	Fn8736(m, b+3472, b+1040, b+1024)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
b:
	bo = A + 1
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bo < bp {
		ad = ad + 8
		A = bo
		a2 = bp
		goto bz
	}
aj:
	bq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	N = Fn10049(m, gs, 72)
	a = m.M
	O = gr + N
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l8
	Fn10109(m, N, bq, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(N)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c1
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mb
	Fn9309(m, b+3856, b+992, b+976)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto f
aK:
	if cK == 0 {
		goto f
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jI
	fD = Fn10003(m, b+1856)
	a = m.M
	if fD == 0 {
		goto f
	}
	goto V
C:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cN
	goto D
bA:
	if l&4398046511104 != 0 {
		a3 = b + 3472
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto D
F:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cQ
	goto G
ak:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ko
	Fn9074(m, b+3216, b+1712)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ks
	Fn8736(m, b+3472, b+1696, b+1680)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto b
bC:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j2
	goto bD
E:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kk
	Fn9878(m, b+3472, b+1616, b+1600)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = km
	goto H
bE:
	if ae&127 != 67 {
		goto E
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if ka != 1 {
		goto E
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ke
	Fn9060(m, b+3472, b+1648, b+1632)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kg
	goto H
al:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bJ
	}
	a4 = 0
bK:
	h = a4
	goto bF
bJ:
	a4 = -1
	goto bK
am:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j7
	Fn9878(m, b+3472, b+1584, b+1568)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = j9
	goto H
bG:
	if n&4398046511104 != 0 {
		a6 = b + 3472
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto G
an:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if a7 != 72 {
		goto bL
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if kC != 1 {
		goto I
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	i = base.I32_trunc_sat_f64_u(F)
bM:
	if 2147483646 < uint32(i) {
		goto aq
	}
	if base.F64_ne(F, base.F64_convert_i32_u(i)) != 0 {
		goto aq
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	a9 = base.I32_trunc_sat_f64_u(oY)
	ag = f + a9
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(fZ) <= uint32(i) {
		goto J
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(f0) <= uint32(i) {
		goto J
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+f1+i<<3)))
	if o == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(o) {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = o
K:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cU
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kW
	if base.I32_wrap_i64(cU) != 0 {
		goto bO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(a9)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cV
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kX
	Fn9424(m, b+3472, b+1424, i)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kZ
bO:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = k1
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = k7
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = ei
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(x)+144)))
	oZ = *(*float64)(unsafe.Add(a, uint32(x)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cW
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k8
	Fn10157(m, b+3472, b+1408, 489464, 4378560)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cX
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = la
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(x)+144)))
	o0 = *(*float64)(unsafe.Add(a, uint32(x)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cZ
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lb
	Fn10157(m, b+3616, b+1392, 489584, 4378632)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lf
	Fn9870(m, b+3600, b+1376, b+1360, b+1344)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ln
	Fn9933(m, b+3584, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3816)))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+3800))
	if ga != 1 {
		goto bP
	}
	ah = base.I32_wrap_i64(c0)
	if ah == 72 {
		goto bQ
	}
	if ah == 81 {
		goto bR
	}
	if ah != 0 {
		goto bS
	}
	Fn10017(m, 42, 96824)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if az == 0 {
		goto ao
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kB
	fY = Fn10003(m, b+1536)
	a = m.M
	if fY == 0 {
		goto ao
	}
	goto an
J:
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cT
	goto K
I:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kT
	Fn9878(m, b+3472, b+1488, b+1472)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = kV
	goto L
bL:
	if a7&-129 != 67 {
		goto I
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if kJ != 1 {
		goto I
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kN
	Fn9060(m, b+3472, b+1520, b+1504)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = kP
	goto L
ap:
	if base.F64_gt(F, float64(0)) != 0 {
		goto bT
	}
	a8 = 0
bU:
	i = a8
	goto bM
bT:
	a8 = -1
	goto bU
aq:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kG
	Fn9878(m, b+3472, b+1456, b+1440)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = kI
	goto L
bN:
	if o&4398046511104 != 0 {
		ba = b + 3472
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto K
bP:
	if c0 == 0 {
		goto bV
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lS
	Fn9292(m, b+3472, b+1248, b+1232, b+1216)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lU
	goto b
bS:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lM
	Fn9292(m, b+3472, b+1104, b+1088, b+1072)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
bR:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if ly != 1 {
		goto bW
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	u = o2
bX:
	H = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	L = base.I32_trunc_sat_f64_u(H)
bY:
	if base.F64_ne(H, base.F64_convert_i32_u(L)) != 0 {
		goto b
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	bd = f + base.I32_trunc_sat_f64_u(o4)
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != -1 {
		bl = be
		goto bZ
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lE
	ai = b + 1184
	gf = 0
	gg = m.G0
	B = gg - 16
	m.G0 = B
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	o5 = *(*float64)(unsafe.Add(a, uint32(ai)))
	bg = bf + base.I32_trunc_sat_f64_u(o5)
	gh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(gh-gi+bf)))
	if gj&2147483647 == 2147483646 {
		bk = gf
		goto b0
	}
	lF = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(B))) = lG
	bh = Fn9061(m, B)
	a = m.M
	bi = 0
	if bi < bh {
		goto b1
	}
	bj = bi
b2:
	bk = bj
b0:
	m.G0 = B + 16
	bl = bk
bZ:
	if uint32(bl) <= uint32(L) {
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
b4:
	*(*uint8)(unsafe.Add(a, uint32(f+gk+L)+4)) = uint8(bn)
	goto b
bQ:
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	G = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto as
	}
	K = base.I32_trunc_sat_f64_u(G)
b5:
	if 2147483646 < uint32(K) {
		goto at
	}
	if base.F64_ne(G, base.F64_convert_i32_u(K)) != 0 {
		goto at
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lp
	Fn10112(m, base.I32_trunc_sat_f64_u(o1), K, b+1120)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lr
	goto b
as:
	if base.F64_gt(G, float64(0)) != 0 {
		goto b6
	}
	bb = 0
b7:
	K = bb
	goto b5
b6:
	bb = -1
	goto b7
at:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lx
	Fn9292(m, b+3568, b+1168, b+1152, b+1136)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
bW:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if gd != 1 {
		goto b8
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = lA
b9:
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	u = o3
	goto bX
b8:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lC
	Fn9062(m, b+3472, b+1200)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto b9
ar:
	if base.F64_gt(H, float64(0)) != 0 {
		goto ca
	}
	bc = 0
cb:
	L = bc
	goto bY
ca:
	bc = -1
	goto cb
b1:
	bj = bh
	goto b2
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bm = 0
		goto cc
	}
	em = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), em)), u)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto cd
	}
	en = aM
ce:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(en))
cc:
	bn = bm
	goto b4
cd:
	en = base.F64_add(aM, em)
	goto ce
bV:
	Fn10017(m, 42, 96824)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = W
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	Fn8739(m, b+3472, b+896, b+880)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mp
	goto aM
n:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dd
	goto o
m:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if mz != 0 {
		goto cf
	}
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.I32_trunc_sat_f64_u(o9) == 0 {
		goto cg
	}
cf:
	Fn10117(m)
	a = m.M
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mB
	Fn9116(m, b+3472, b+800)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
cg:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mD
	Fn481(m, b+3472, b+784)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gK == 0 {
		goto ch
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mH
	Fn10004(m, l0, b+768, b+752)
	a = m.M
ci:
	m.G0 = b + 6016
	return
aO:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mu
	Fn9207(m, b+3472, b+832)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mw
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	ak = d + base.I32_trunc_sat_f64_u(o8)
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(gE) < 3 {
		goto M
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(gF) <= 2 {
		goto M
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+gG)+16))
	if q == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(q) {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = q
N:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(dc+-1) {
		goto ck
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		g = e
		C = b + 3568
		goto p
	}
	goto m
aP:
	if p&4398046511104 != 0 {
		by = b + 3472
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto o
M:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = db
	goto N
cj:
	if q&4398046511104 != 0 {
		bz = b + 3152
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto N
ck:
	bA = b + 3568
	if dc == 0 {
		g = e
		C = bA
		goto p
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = my
	gH = Fn10003(m, b+816)
	a = m.M
	if gH == 0 {
		g = e
		C = bA
		goto p
	}
	goto m
ch:
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mJ
	goto ci
r:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dg
	goto s
q:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m5
	Fn9878(m, b+3472, b+688, b+672)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = m7
	goto t
aR:
	if bB&-129 != 67 {
		goto q
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if mV != 1 {
		goto q
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mZ
	Fn9060(m, b+3472, b+720, b+704)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = m1
	goto t
W:
	if base.F64_gt(I, float64(0)) != 0 {
		goto cl
	}
	bC = 0
cm:
	j = bC
	goto aS
cl:
	bC = -1
	goto cm
X:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mS
	Fn9878(m, b+3472, b+656, b+640)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mU
	goto t
aT:
	if r&4398046511104 != 0 {
		bE = b + 3472
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	eq = base.F64_copysign(base.F64_sub(v, base.F64_trunc(v)), v)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = eq
	if base.F64_eq(eq, float64(0)) != 0 {
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if gU == 0 {
		goto cn
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dk
	dl = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dm
	Fn9303(m, b+3472, b+592, b+576, -378767545)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = nk
	pb = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bG = 2
	Fn9120(m, b+3632, bG)
	a = m.M
	pc = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	y = d + base.I32_trunc_sat_f64_u(pc)
	pd = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = pd
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(nl)
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(gW)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = pb
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if bH != 0 {
		goto co
	}
	gX = Fn10115(m, 502464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(gX)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dn
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = no
	Fn9394(m, b+3472, b+560, 2305392, b+544)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
cp:
	np = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nu
	Fn9870(m, b+3472, b+528, b+512, b+496)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nw
	goto h
cn:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nA
	bI = 2
	Fn9120(m, b+3712, bI)
	a = m.M
	pe = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	z = d + base.I32_trunc_sat_f64_u(pe)
	pf = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = pf
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(nB)
	pg = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = pg
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(nC)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if bJ != 0 {
		goto cq
	}
	g0 = Fn10115(m, 502496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(g0)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = do
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nF
	Fn9394(m, b+3472, b+480, 2305464, b+464)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
cr:
	P = Fn10049(m, gA, 72)
	a = m.M
	Q = d + P
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nH
	Fn10109(m, P, bK, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(P)
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dp
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nK
	Fn9301(m, b+3472, b+432, b+416)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nM
	goto h
co:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(bH)
	goto cp
cq:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bJ)
	goto cr
aW:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nU
	Fn484(m, b+3760, l1, b+368, b+352)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto aX
v:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dH
	goto w
aa:
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = of
	Fn9207(m, b+3472, b+288)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dF
	og = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oh
	Fn9207(m, b+3472, b+272)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = oj
	bQ = base.B2i32(dt == 0) | base.B2i32(bL != 0)
	dM = aE
	goto a3
Y:
	if k&-129 != 67 {
		goto cs
	}
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dw
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dw
	Fn9060(m, b+3472, b+224, b+208)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = n4
	aI = aH
	goto ac
i:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(bM)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nZ
	Fn9424(m, b+3472, b+304, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	pj = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	aG = n0
	aN = pj
	goto ab
aY:
	if s&4398046511104 == 0 {
		goto ct
	}
	bN = b + 3472
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	pi = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	aF = nY
	es = pi
cu:
	if base.I32_wrap_i64(aF) != 0 {
		aG = aF
		aN = es
		goto ab
	}
	goto i
ct:
	aF = int64(uint64(s)>>43) & 255
	es = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto cu
cs:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dx
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dy
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	Fn9878(m, b+3472, b+256, b+240)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = n8
	aI = aH
	goto ac
aZ:
	if k&-129 != 67 {
		goto cv
	}
	dB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dB
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dC
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	Fn9060(m, b+3472, b+160, b+144)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
cw:
	od = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	pk = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	dL = od
	et = pk
	goto a2
a0:
	if t&4398046511104 != 0 {
		bP = b + 3472
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto w
cv:
	dD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dD
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dE
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dE
	Fn9878(m, b+3472, b+192, b+176)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto cw
a6:
	if dN == 0 {
		e = g
		goto g
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oq
	hm = Fn10003(m, b+96)
	a = m.M
	if hm == 0 {
		e = g
		goto g
	}
	goto a7
a8:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oE
	Fn9292(m, b+3472, b+80, b+64, b+48)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = oG
	e = g
	goto g
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var eL, a, eM, eN, C, eO, eP, ao, f, ap, n, aq, ar, eQ, eR, eS int32
	var as, at, eT, eU, eV, eW, eX, eY, au, av, D, eZ, g, aw, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, ax, P, fc, ay, az, aA int32
	var aB, h, fd, aC, fe, ff, fg, Q, fh, fi, fj, aD, fk, fl, fm, fn int32
	var fo, z, A, fp, aE, fq, fr, aF, R, fs, ft, fu, fv, fw, fx, S int32
	var fy, fz, fA, aG, T, d, aH, fB, fC, fD, fE, U, fF, fG, fH, aI int32
	var fI, e, fJ, fK, fL, E, p, fM, fN, fO, aJ, fP, fQ, aK, fR, fS int32
	var fT, fU, fV, fW, aL, fX, fY, fZ, f0, f1, f2, aM, f3, f4, aN, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, aO, gw, aP, i, gx, gy, aQ int32
	var gz, gA, gB, gC, aR, gD, aS, j, gE, gF, aT, gG, gH, F, G, aU int32
	var gI, gJ, gK, aV, gL, aW, k, gM, gN, aX, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, aY, V, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, aZ, a0, hw, hx, a1, hy, a2, l int32
	var hz, hA, a3, hB, hC, hD, hE, hF int32
	var c, hG, hH, hI, hJ, hK, hL, a4, hM, hN, hO, hP, hQ, hR, hS, H int64
	var I, a5, hT, hU, a6, a7, a8, a9, ba, hV, bb, hW, hX, W, hY, bc int64
	var hZ, h0, bd, be, bf, bg, v, bh, X, h1, bi, h2, h3, h4, h5, h6 int64
	var bj, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, bk, bl, ii, ij, bm int64
	var w, bn, bo, bp, x, bq, br, ik, il, bs, bt, Y, bu, bv, im, in int64
	var bw, bx, q, io, ip, iq, ir, r, by, bz, is, it, iu, iv, iw, ix int64
	var iy, bA, bB, iz, iA, bC, bD, iB, bE, iC, bF, Z, aa, bG, iD, iE int64
	var bH, bI, ab, bJ, iF, iG, iH, iI, iJ, J, s, bK, bL, bM, iK, iL int64
	var bN, bO, iM, iN, iO, bP, ac, iP, bQ, iQ, iR, bR, ad, ae, iS, iT int64
	var iU, iV, bS, bT, bU, iW, iX, iY, iZ, t, i0, af, bV, i1, i2, ag int64
	var i3, i4, ah, u, bW, bX, i5, i6, y, i7, i8, i9, ja, jb, bY, bZ int64
	var b0, jc, jd, b1, je, jf, b2, b3, b4, b5, b6, b7, jg, jh, b8, b9 int64
	var ji, jj, ca, jk, jl, cb, jm, cc, K, cd, ce, cf, cg, ch, jn, jo int64
	var ci, jp, jq, jr, js, cj, ck, jt, ju, cl, jv, jw, cm, L, cn, co int64
	var jx, jy, cp, jz, jA, cq, cr, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, cs, ct, cu, cv, cw, cx, jP, jQ, jR, jS, jT int64
	var jU, jV, jW, cy, cz, cA, cB, jX, jY, cC, cD, jZ, j0, j1, j2, j3 int64
	var j4, cE, j5, j6, cF, j7, j8, cG, cH, cI, cJ, cK, cL, j9, ka, cM int64
	var kb, kc, cN, cO, cP, cQ, cR, cS, kd, ke, kf, kg, kh, ki, kj, kk int64
	var kl, km, kn, ko, o, cT, cU, cV, cW, kp, kq, kr, ks, cX, cY, cZ int64
	var kt, ku, kv, kw, c0, c1, kx, ky, c2, kz, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, c3, c4, c5, kO, kP, kQ, kR, c6 int64
	var c7, kS, kT, kU, kV, c8, kW, kX, kY, kZ, k0, c9, k1, k2, k3, k4 int64
	var k5, k6, k7, da, db, k8, k9, la, lb, dc, dd, de, lc, ld, le, lf int64
	var df, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var dg, dh, lv, lw, lx, ly, di, lz, lA, lB, lC, dj, dk, dl, dm, lD int64
	var lE, lF, lG, dn, do, dp, dq, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, dr, ds, dt, du, dv, lR, lS, lT, lU, dw, lV, lW, dx, dy, dz int64
	var dA, lX, lY, lZ, l3, dB, dC, dD, dE, l4, l5, dF, dG, l6, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, dH, dI, dJ, dK, mi, mj, dL int64
	var dM, dN, dO, mk, ml, mm, mn, mo, mp, mq, mr, dP, dQ, ms, mt, mu int64
	var mv, dR, mw, mx, my, mz, dS, mA, mB, dT, dU, dV, dW, mC, mD, mE int64
	var mF, dX, dY, dZ, d0, mG, mH, d1, d2, mI, mJ, mK, mL, mM, mN, mO int64
	var mP, mQ, mR, d3, d4, d5, d6, mS, mT, d7, d8, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, N, d9, m6, ea, eb, m7, m8, m9, na int64
	var ec, ed, ee, nb, nc, nd, ne, ef, eg, nf, ng, nh, ni, eh, nj, nk int64
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, ai, aj, ak, nw, nx, ny, nz, nA, ei, ej, nB, nC, ek, el, nD float64
	var nE, nF, nG, nH, nI, al, em, nJ, en, nK, am, an, nL, eo, ep, B float64
	var nM, nN, eq, er, es, et, eu, ev, ew, ex, O, nO, nP, nQ, nR, nS float64
	var nT, nU, nV, nW, nX, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI float64
	var eJ, eK, nY, nZ, n0, n1, n2 float64
	eL = m.G0
	a = eL - 6944
	m.G0 = a
	if 33030144 <= uint32(a+4880) {
		goto v
	}
	eM = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(eM-(a+4880)) < 131073 {
		goto v
	}
	Fn8678(m, a+4880)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
v:
	c = 0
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
	C = Fn10114(m, l1, 2)
	b = m.M
	hG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = hH
	Fn10157(m, a+4848, a+3336, 316048, 4823952)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = hJ
	Fn10157(m, a+4832, a+3320, 482320, 4824024)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = hL
	ao = 0
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	ap = Fn10106(m, ao, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+ap))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 37
	n = f + C
	aq = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(aq)
	ar = f + aq
	a4 = int64(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[77]))))
	nv = *(*float64)(unsafe.Add(b, uint32(ar)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = nv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = 72
	ai = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = a4
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = hM
	Fn9921(m, a+4288, a+3304)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = hQ
	Fn9212(m, a+6928, a+3288, a+3272)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = hS
	Fn10157(m, a+4816, a+3256, 640752, 4824096)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if H == 0 {
		goto T
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if H != 7 {
		I = H
		ak = aj
		goto w
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		I = H
		ak = aj
		goto w
	}
T:
	as = 0
	at = Fn10106(m, as, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+at))) = as
	I = 72
	ak = base.F64_convert_i32_u(at)
w:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ai
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = I
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = I
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = hU
	Fn9212(m, a+6928, a+3240, a+3224)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = ai
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = a6
	a7 = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = a8
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = a9
	ba = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = a6
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hV
	Fn8869(m, a+6928, a+3208, a+3192, a+3176)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	nw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(bb)
	*(*float64)(unsafe.Add(b, uint32(n)+8)) = nw
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto U
	}
	Fn10056(m, C)
	b = m.M
U:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hX
	Fn10157(m, a+6928, a+3160, 640784, 4824168)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = W
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = hY
	if W == 0 {
		goto V
	}
	if W != 7 {
		goto x
	}
	nx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if base.I32_trunc_sat_f64_u(nx) != 0 {
		goto x
	}
V:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = 7
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bc
	eW = 7
	*(*uint8)(unsafe.Add(b, uint32(n)+32)) = uint8(eW)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = bc
W:
	Fn10056(m, C)
	b = m.M
X:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = 37
	au = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = base.F64_convert_i32_u(au)
	av = f + au
	bi = int64(*(*uint8)(unsafe.Add(b, uint32(av)+1120)))
	nz = *(*float64)(unsafe.Add(b, uint32(av)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = nz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bi
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = h2
	D = a + 3064
	eZ = m.G0
	g = eZ - 48
	m.G0 = g
	aw = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if aw == 6 {
		goto Y
	}
	if aw != 33 {
		goto Z
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = h4
	Fn8721(m, g+32, g+16)
	b = m.M
	h5 = *(*int64)(unsafe.Add(b, uint32(g)+40))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(g)+32))
	*(*int64)(unsafe.Add(b, uint32(g))) = h6
	Fn8779(m, a+4176, g)
	b = m.M
y:
	m.G0 = g + 48
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	if 1 < uint64(bj+-1) {
		goto aa
	}
	ei = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = h0
	Fn10157(m, a+6928, a+3144, 640784, 4824240)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = be
	bf = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bg
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = v
	bh = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = v
	Fn9511(m, a+6928, a+3128, a+3112, a+3096, a+3080)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = X
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = h1
	ny = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*uint8)(unsafe.Add(b, uint32(n)+32)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(n)+24)) = ny
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto X
	}
	goto W
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = 2
	e0 = *(*int32)(unsafe.Add(b, _consts[1]))
	nA = *(*float64)(unsafe.Add(b, uint32(D)))
	e1 = *(*int32)(unsafe.Add(b, uint32(e0+base.I32_trunc_sat_f64_u(nA))))
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(e1)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = base.F64_convert_i32_u(int32(uint32(e2)>>4) & 1)
	goto y
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = 0
	goto y
z:
	Fn9120(m, a+6928, 4)
	b = m.M
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ic
	Fn10157(m, a+4800, a+3032, 376, 4824312)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = ih
	Fn9306(m, a+6928, a+3016, a+3000)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = -2251799813685248
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bl
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bl
	Fn9895(m, a+4768, a+2984, a+2968, a+2952, 0, a+4168)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = bm
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = w
	bn = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = w
	bo = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = w
	Fn9121(m, a+4752, a+2936, a+2920, a+2904)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bp
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = x
	bq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = x
	br = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = x
	Fn9121(m, a+4736, a+2888, a+2872, a+2856)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = il
	Fn10157(m, a+6928, a+2840, 127048, 4824384)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bs
	Fn10157(m, a+6928, a+2824, 622128, 4824456)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = Y
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bu
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = bu
	if base.I32_wrap_i64(Y) == 72 {
		goto ab
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = in
	Fn9115(m, a+6928, a+2808)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bw
	Fn10116(m, a+2792)
	b = m.M
ab:
	nB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	ax = base.I32_trunc_sat_f64_u(nB)
	P = f + ax
	fc = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	ay = a + 3464
	az = a + 3528
	aA = a + 3384
	aB = a + 3704
	h = 0
B:
	fd = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	if fd != 72 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(b, uint32(P)))
	if aC <= h {
		goto f
	}
	if uint32(aC) <= uint32(h) {
		goto g
	}
	fe = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(fe) <= uint32(h) {
		goto g
	}
	ff = *(*int32)(unsafe.Add(b, uint32(P)+4))
	q = *(*int64)(unsafe.Add(b, uint32(f+ff+h<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = q
h:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bD
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = iB
	if base.I32_wrap_i64(bD) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4056)) = base.F64_convert_i32_u(ax)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bE
	iC = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = iC
	Fn9424(m, a+4704, a+2680, h)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
ae:
	z = h + 1
i:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = bF
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = aa
	A = base.I32_wrap_i64(aa)
	if uint32(A+-80) < 12 {
		bK = Z
		goto C
	}
	nE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	bG = 0
	if A == 72 {
		J = bG
		goto j
	}
	if A == 195 {
		J = bG
		goto j
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = iE
	Fn9115(m, a+6928, a+2664)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bH
	Fn10116(m, a+2648)
	b = m.M
	nF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	aE = base.I32_trunc_sat_f64_u(nF)
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	bJ = ab & 4294967295
	if bJ != 0 {
		goto af
	}
	if aE == 0 {
		J = ab
		goto j
	}
af:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = iG
	Fn8912(m, a+6928, a+2616)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = iI
	Fn9207(m, a+6928, a+2600)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	nG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	S = base.B2i32(bJ == 0) | base.B2i32(aE != 0)
	ad = iJ
	al = nG
	ae = ab
D:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = al
	if ae != 0 {
		goto ag
	}
	if S == 0 {
		goto ah
	}
ag:
	Fn10117(m)
	b = m.M
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = iT
	Fn9116(m, a+6928, a+2520)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
ah:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = iV
	Fn10157(m, a+6928, a+2504, 622176, 4824528)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bT
	em = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = em
	bU = bT & 4294967295
	if bU == 72 {
		goto ai
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = iX
	Fn9115(m, a+4656, a+2488)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iZ
	Fn10116(m, a+2472)
	b = m.M
ai:
	aG = base.I32_trunc_sat_f64_u(em)
	T = f + aG
	d = 0
b:
	if bU != 72 {
		goto aj
	}
	aH = *(*int32)(unsafe.Add(b, uint32(T)))
	if aH <= d {
		goto k
	}
	if uint32(aH) <= uint32(d) {
		goto d
	}
	fB = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(fB) <= uint32(d) {
		goto d
	}
	fC = *(*int32)(unsafe.Add(b, uint32(T)+4))
	t = *(*int64)(unsafe.Add(b, uint32(f+fC+d<<3)))
	if t == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(t) {
		goto ak
	}
	ag = 1
	am = base.F64_reinterpret_i64(t)
E:
	e = d + 1
	y = ag
	B = am
l:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = y
	if y == 0 {
		goto F
	}
	if y != 7 {
		goto al
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto F
	}
al:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = i8
	Fn10157(m, a+6928, a+2392, 594632, 4824600)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = i9
	nM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = nM
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = jb
	Fn10157(m, a+4592, a+2376, 3152, 4824672)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bY
	Fn10157(m, a+4576, a+2360, 139696, 4824744)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if E|128 != 195 {
		d = e
		goto b
	}
	nN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	p = f + base.I32_trunc_sat_f64_u(nN)
	fM = *(*int32)(unsafe.Add(b, uint32(p)))
	switch fM + -10 {
	case 0:
		goto am
	default:
		d = e
		goto b
	case 2:
		goto an
	case 4:
		goto ao
	}
aa:
	if bj == 0 {
		goto A
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = h8
	e3 = Fn10003(m, a+3048)
	b = m.M
	if e3 == 0 {
		goto A
	}
	goto z
g:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = bC
	goto h
f:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if iu != 0 {
		goto ap
	}
	nD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if base.I32_trunc_sat_f64_u(nD) == 0 {
		goto aq
	}
ap:
	Fn10117(m)
	b = m.M
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = iw
	Fn9116(m, a+6928, a+2744)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aq:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iy
	Fn10157(m, a+6928, a+2728, 631168, 4827984)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bA
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = iA
	Fn9881(m, l0, a+2712, a+2696)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	m.G0 = a + 6944
	return
ac:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ip
	Fn9207(m, a+6928, a+2776)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ir
	nC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	Q = f + base.I32_trunc_sat_f64_u(nC)
	fh = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(fh) < 3 {
		goto m
	}
	fi = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(fi) <= 2 {
		goto m
	}
	fj = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	r = *(*int64)(unsafe.Add(b, uint32(f+fj)+16))
	if r == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(r) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = r
n:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	if 1 < uint64(bz+-1) {
		goto as
	}
	ek = *(*float64)(unsafe.Add(b, uint32(a)+4040))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		z = h
		goto i
	}
	goto f
ad:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
m:
	by = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = by
	goto n
ar:
	if r&4398046511104 != 0 {
		aD = a + 4040
		*(*int64)(unsafe.Add(b, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4040)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
as:
	if bz == 0 {
		z = h
		goto i
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = it
	fk = Fn10003(m, a+2760)
	b = m.M
	if fk == 0 {
		z = h
		goto i
	}
	goto f
e:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ac
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = iP
	if base.I32_wrap_i64(ac) != 0 {
		bR = ac
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4024)) = base.F64_convert_i32_u(aF)
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bQ
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = iQ
	Fn9424(m, a+4672, a+2632, 1)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	bR = iR
at:
	nI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	S = 0
	ad = bR
	al = nI
	ae = J
	goto D
o:
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = bP
	goto e
C:
	if A&-129 != 67 {
		goto au
	}
	bL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bL
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bM
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = iL
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bM
	Fn9060(m, a+6928, a+2552, a+2536)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
av:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	nH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	S = 0
	ad = iO
	al = nH
	ae = bK
	goto D
j:
	if A != 72 {
		bK = J
		goto C
	}
	aF = base.I32_trunc_sat_f64_u(nE)
	R = f + aF
	fs = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(fs) < 2 {
		goto o
	}
	ft = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(ft) <= 1 {
		goto o
	}
	fu = *(*int32)(unsafe.Add(b, uint32(R)+4))
	s = *(*int64)(unsafe.Add(b, uint32(f+fu)+8))
	if s == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = s
		goto e
	}
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
au:
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bN
	bO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bO
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bO
	Fn9878(m, a+6928, a+2584, a+2568)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto av
k:
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if ns != 0 {
		goto aw
	}
	n2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	if base.I32_trunc_sat_f64_u(n2) == 0 {
		h = z
		goto B
	}
aw:
	Fn10117(m)
	b = m.M
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = nu
	Fn9116(m, a+6928, a+2424)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	h = z
	goto B
aj:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = i4
	Fn9207(m, a+6928, a+2456)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	an = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	nL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	U = f + base.I32_trunc_sat_f64_u(nL)
	fF = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(fF) < 3 {
		goto p
	}
	fG = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(fG) <= 2 {
		goto p
	}
	fH = *(*int32)(unsafe.Add(b, uint32(U)+4))
	u = *(*int64)(unsafe.Add(b, uint32(f+fH)+16))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = u
q:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	if 1 < uint64(bX+-1) {
		goto ay
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+3960))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		e = d
		y = ah
		B = an
		goto l
	}
	goto k
d:
	*(*float64)(unsafe.Add(b, uint32(a)+3976)) = base.F64_convert_i32_u(aG)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bV
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = i1
	Fn9424(m, a+6928, a+2408, d)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	nK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	ag = i2
	am = nK
	goto E
ak:
	if t&4398046511104 == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	nJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	af = i0
	en = nJ
aA:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		am = en
		goto E
	}
	goto d
az:
	af = int64(uint64(t)>>43) & 255
	en = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto aA
p:
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bW
	goto q
ax:
	if u&4398046511104 != 0 {
		aI = a + 3960
		*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3960)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
ay:
	if bX == 0 {
		e = d
		y = ah
		B = an
		goto l
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = i6
	fI = Fn10003(m, a+2440)
	b = m.M
	if fI != 0 {
		goto k
	}
	e = d
	y = ah
	B = an
	goto l
G:
	eK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if N == 0 {
		d = e
		goto b
	}
	if N != 7 {
		goto aB
	}
	if base.I32_trunc_sat_f64_u(eK) == 0 {
		d = e
		goto b
	}
aB:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = 37
	aZ = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = base.F64_convert_i32_u(aZ)
	a0 = f + aZ
	d9 = int64(*(*uint8)(unsafe.Add(b, uint32(a0)+1120)))
	nY = *(*float64)(unsafe.Add(b, uint32(a0)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = nY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d9
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = m6
	Fn10157(m, a+6928, a+1592, 641144, 4826616)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = ea
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = N
	if N&4294967167 != 67 {
		goto aC
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = m8
aD:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = ed
	*(*int64)(unsafe.Add(b, uint32(aB))) = ec
	*(*int64)(unsafe.Add(b, uint32(aB)+8)) = ed
	ee = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 4693755009433600000
	a1 = a + 6928
	Fn10143(m, a1, 3, a+3688)
	b = m.M
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ne
	Fn10157(m, a1, a+1560, 128032, 4826688)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = ef
	a2 = 5
	Fn9120(m, a+6928, a2)
	b = m.M
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ng
	nZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	l = f + base.I32_trunc_sat_f64_u(nZ)
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4693754803275169792
	hz = 50115
	*(*uint16)(unsafe.Add(b, uint32(l)+16)) = uint16(hz)
	n0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = n0
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(nh)
	n1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(l)+48)) = n1
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(b, uint32(l)+19)) = uint8(ni)
	hA = 7
	*(*uint8)(unsafe.Add(b, uint32(l)+20)) = uint8(hA)
	*(*int64)(unsafe.Add(b, uint32(l)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[112])))
	if a3 != 0 {
		goto aE
	}
	hB = Fn10115(m, 641216)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3672)) = base.F64_convert_i32_u(hB)
	eh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eh
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = nl
	Fn9394(m, a+6928, a+1544, 2394672, a+1528)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
aF:
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = nr
	Fn9870(m, a+6928, a+1512, a+1496, a+1480)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	d = e
	goto b
r:
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = m3
	Fn8757(m, a+6928, a+1624, a+1608)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = m4
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = m5
	goto G
H:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if 1 < uint64(dR+-1) {
		goto aG
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) != 1 {
		d = e
		goto b
	}
aH:
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = mz
	Fn8778(m, a+3608, a+2088)
	b = m.M
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	if 1 < uint64(dS+-1) {
		goto aI
	}
	eI = *(*float64)(unsafe.Add(b, uint32(a)+3608))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) == 1 {
		goto I
	}
J:
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = mR
	Fn10157(m, a+6928, a+1912, 183536, 4827264)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = d3
	Fn10157(m, a+6928, a+1896, 111736, 4827336)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = d5
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = mT
	Fn10157(m, a+6928, a+1880, 111688, 4827408)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = d8
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = mX
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = d7
	Fn8759(m, a+6928, a+1864, a+1848, a+1832)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = mZ
	d = e
	goto b
s:
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = mr
	Fn10157(m, a+6928, a+2152, 111688, 4826976)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dQ
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = mt
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dP
	Fn8800(m, a+6928, a+2136, a+2120)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = mv
	goto H
K:
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	if 1 < uint64(di+-1) {
		goto aJ
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) != 1 {
		d = e
		goto b
	}
aK:
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = lC
	Fn10157(m, a+6928, a+504, 430200, 4825320)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dj
	Fn10157(m, a+6928, a+488, 368, 4825392)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dl
	Fn9902(m, a+6928, a+472)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = lG
	Fn10157(m, a+6928, a+456, 430200, 4825464)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = do
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dn
	Fn10157(m, a+4464, a+440, 368, 4825536)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	eB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if dq != 1 {
		goto aL
	}
	if dp != 1 {
		goto c
	}
	if base.F64_eq(eA, eB) != 0 {
		d = e
		goto b
	}
c:
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = lQ
	Fn10157(m, a+6928, a+360, 430200, 4825680)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dr
	Fn10157(m, a+6928, a+344, 368, 4825752)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dt
	Fn2885(m, a+6928, C, a+328)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if 1 < uint64(dv+-1) {
		goto aM
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		d = e
		goto b
	}
L:
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = lU
	Fn8778(m, a+3800, a+296)
	b = m.M
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	if 1 < uint64(dw+-1) {
		goto aN
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+3800))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto M
	}
N:
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = mh
	Fn10157(m, a+6928, a+104, 183536, 4826112)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dH
	Fn10157(m, a+6928, a+88, 111736, 4826184)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dJ
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = mj
	Fn10157(m, a+6928, a+72, 430200, 4826256)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dL
	Fn10157(m, a+6928, a+56, 368, 4826328)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = dO
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = mn
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dN
	Fn8759(m, a+6928, a+40, a+24, a+8)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = mp
	d = e
	goto b
t:
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ls
	Fn10157(m, a+4496, a+584, 430200, 4825176)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = lu
	Fn10157(m, a+6928, a+568, 368, 4825248)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = dh
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = lw
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dg
	Fn8800(m, a+6928, a+552, a+536)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ly
	goto K
O:
	O = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	o = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if o == 0 {
		d = e
		goto b
	}
	if o != 7 {
		goto aO
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		d = e
		goto b
	}
aO:
	gs = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if gs != 72 {
		goto aP
	}
	nO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	gt = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(nO))+12))
	if gt == 0 {
		goto aQ
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cT
	Fn10157(m, a+6928, a+1112, 111680, 4827696)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cV
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = o
	if o&4294967167 != 67 {
		goto aR
	}
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = kq
aS:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = cY
	*(*int64)(unsafe.Add(b, uint32(az))) = cX
	*(*int64)(unsafe.Add(b, uint32(az)+8)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 4693755009433600000
	aO = a + 6928
	Fn10143(m, aO, 3, a+3512)
	b = m.M
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = kw
	Fn10157(m, aO, a+1080, 128032, 4827768)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c0
	aP = 5
	Fn9120(m, a+4368, aP)
	b = m.M
	nP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	i = f + base.I32_trunc_sat_f64_u(nP)
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693754803275169792
	gx = 50115
	*(*uint16)(unsafe.Add(b, uint32(i)+16)) = uint16(gx)
	nQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = nQ
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(kx)
	nR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(b, uint32(i)+48)) = nR
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(b, uint32(i)+19)) = uint8(ky)
	gy = 7
	*(*uint8)(unsafe.Add(b, uint32(i)+20)) = uint8(gy)
	*(*int64)(unsafe.Add(b, uint32(i)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[113])))
	if aQ != 0 {
		goto aT
	}
	gz = Fn10115(m, 641272)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3496)) = base.F64_convert_i32_u(gz)
	c2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c2
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = kB
	Fn9394(m, a+6928, a+1064, 2394744, a+1048)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
aU:
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = kH
	Fn9870(m, a+6928, a+1032, a+1016, a+1000)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = kJ
aV:
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = k7
	d = e
	goto b
u:
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = km
	Fn8757(m, a+6928, a+1272, a+1256)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ko
	goto O
F:
	Fn10017(m, 42, 96968)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cE
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = j6
	cF = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cE
	gi = Fn10130(m, a+1464, a+1448)
	b = m.M
	if gi == 0 {
		d = e
		goto b
	}
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = j8
	Fn10157(m, a+6928, a+1432, 111688, 4827480)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cG
	Fn10157(m, a+6928, a+1416, 183536, 4827552)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cI
	Fn10157(m, a+6928, a+1400, 111736, 4827624)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = cK
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ka
	Fn8778(m, a+3576, a+1384)
	b = m.M
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	if 1 < uint64(cM+-1) {
		goto aX
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+3576))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto P
	}
	goto u
Q:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cy
	Fn10157(m, a+6928, a+2232, 97168, 4826832)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = cA
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = jY
	Fn10157(m, a+6928, a+2216, 111688, 4826904)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = cD
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = j2
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = cC
	Fn9870(m, a+6928, a+2200, a+2184, a+2168)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = j4
	goto H
aY:
	if cg == 0 {
		goto s
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = jW
	ge = Fn10003(m, a+2248)
	b = m.M
	if ge == 0 {
		goto s
	}
	goto Q
R:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ct
	cu = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cu
	cv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cv
	Fn9303(m, a+6928, a+1704, a+1688, -1892672149)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cw
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = jS
	Fn9870(m, a+6928, a+1672, a+1656, a+1640)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jU
	goto G
aZ:
	if b8 == 0 {
		goto r
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = jO
	gb = Fn10003(m, a+1720)
	b = m.M
	if gb == 0 {
		goto r
	}
	goto R
a0:
	ch = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = ch
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = jo
	ci = 4693365232561553408
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ch
	f0 = Fn10130(m, a+872, a+856)
	b = m.M
	if f0 == 0 {
		d = e
		goto b
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = jq
	Fn10157(m, a+4560, a+840, 430200, 4824816)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = js
	Fn10157(m, a+4544, a+824, 368, 4824888)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cj
	ck = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cj
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ju
	aM = Fn10151(m, a+808, a+792)
	b = m.M
	if aM != 2 {
		aN = aM
		goto a1
	}
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cl
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = jw
	cm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cl
	f3 = Fn9093(m, a+776, a+760)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	aN = f3
a1:
	if aN != 0 {
		d = e
		goto b
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = L
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = L
	co = 4693433471001952256
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = L
	Fn9329(m, a+4528, a+744, a+728)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = jy
	Fn8778(m, a+3816, a+712)
	b = m.M
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	if 1 < uint64(cp+-1) {
		goto a2
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3816))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto S
	}
	goto t
an:
	if E != 195 {
		goto a3
	}
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	aL = fV
a4:
	if aL != 80 {
		d = e
		goto b
	}
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = b9
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = jj
	ca = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = b9
	fX = Fn10130(m, a+2344, a+2328)
	b = m.M
	if fX == 0 {
		d = e
		goto b
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = jl
	Fn10157(m, a+6928, a+2312, 111688, 4826760)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = cb
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jm
	if cb&4294967167 != 67 {
		d = e
		goto b
	}
	cc = 4693433471001952256
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = cc
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = K
	cd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = K
	Fn9329(m, a+6928, a+2296, a+2280)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ce
	Fn8778(m, a+3624, a+2264)
	b = m.M
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	if 1 < uint64(cg+-1) {
		goto aY
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3624))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto Q
	}
	goto s
ao:
	if E != 195 {
		goto a5
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	aK = fP
a6:
	if aK != 67 {
		d = e
		goto b
	}
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = b0
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = jd
	b1 = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = b0
	fR = Fn10130(m, a+1816, a+1800)
	b = m.M
	if fR == 0 {
		d = e
		goto b
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = jf
	Fn10157(m, a+6928, a+1784, 129200, 4826400)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = b2
	Fn10157(m, a+6928, a+1768, 183536, 4826472)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = b4
	Fn10157(m, a+6928, a+1752, 111736, 4826544)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = b6
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jh
	Fn8778(m, a+3768, a+1736)
	b = m.M
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	if 1 < uint64(b8+-1) {
		goto aZ
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+3768))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto R
	}
	goto r
am:
	if E != 195 {
		goto a7
	}
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	aJ = fN
a8:
	switch aJ&65535 + -76 {
	case 0:
		goto a0
	case 1:
		goto aW
	default:
		d = e
		goto b
	}
a7:
	fO = int32(*(*uint16)(unsafe.Add(b, uint32(p)+4)))
	aJ = fO
	goto a8
a5:
	fQ = int32(*(*uint16)(unsafe.Add(b, uint32(p)+4)))
	aK = fQ
	goto a6
a3:
	fW = int32(*(*uint16)(unsafe.Add(b, uint32(p)+4)))
	aL = fW
	goto a4
S:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cq
	Fn10157(m, a+4480, a+680, 97168, 4824960)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = jE
	Fn10157(m, a+4448, a+664, 430200, 4825032)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jG
	Fn10157(m, a+4432, a+648, 368, 4825104)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jM
	Fn9870(m, a+4512, a+632, a+616, a+600)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto K
a2:
	if cp == 0 {
		goto t
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = jA
	f6 = Fn10003(m, a+696)
	b = m.M
	if f6 == 0 {
		goto t
	}
	goto S
P:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cO
	cP = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cQ
	Fn9303(m, a+6928, a+1352, a+1336, -1892672149)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cR
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = kg
	Fn9870(m, a+6928, a+1320, a+1304, a+1288)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ki
	goto O
aX:
	if cM == 0 {
		goto u
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = kc
	gm = Fn10003(m, a+1368)
	b = m.M
	if gm == 0 {
		goto u
	}
	goto P
aP:
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = da
	Fn10157(m, a+4352, a+1240, 111680, 6273240)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = o
	if o&4294967167 != 67 {
		goto a9
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = k9
ba:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = dd
	*(*int64)(unsafe.Add(b, uint32(aA))) = dc
	*(*int64)(unsafe.Add(b, uint32(aA)+8)) = dd
	de = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = 4693755009433600000
	aV = a + 6928
	Fn10143(m, aV, 3, a+3368)
	b = m.M
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ld
	nV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	Fn10157(m, aV, a+1208, 128032, 6273312)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	nW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	aW = 5
	Fn9120(m, a+4320, aW)
	b = m.M
	nX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	k = f + base.I32_trunc_sat_f64_u(nX)
	*(*uint8)(unsafe.Add(b, uint32(k)+19)) = uint8(lf)
	gM = 50115
	*(*uint16)(unsafe.Add(b, uint32(k)+16)) = uint16(gM)
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(le)
	gN = 7
	*(*uint8)(unsafe.Add(b, uint32(k)+20)) = uint8(gN)
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4693754803275169792
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = nV
	*(*float64)(unsafe.Add(b, uint32(k)+48)) = nW
	*(*int64)(unsafe.Add(b, uint32(k)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[114])))
	if aX != 0 {
		goto bb
	}
	gO = Fn10115(m, 905504)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3352)) = base.F64_convert_i32_u(gO)
	df = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = df
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = li
	Fn9394(m, a+6928, a+1192, 4827912, a+1176)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
bc:
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = lo
	Fn9870(m, a+6928, a+1160, a+1144, a+1128)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = lq
	d = e
	goto b
aQ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4693751642179239936
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = o
	if o&4294967167 != 67 {
		goto bd
	}
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = kL
be:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c4
	*(*int64)(unsafe.Add(b, uint32(ay))) = c3
	*(*int64)(unsafe.Add(b, uint32(ay)+8)) = c4
	c5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 4693755009433600000
	aR = a + 6928
	Fn10143(m, aR, 3, a+3448)
	b = m.M
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = kR
	Fn10157(m, aR, a+968, 128032, 4827840)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c6
	aS = 5
	Fn9120(m, a+6928, aS)
	b = m.M
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = kT
	nS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	j = f + base.I32_trunc_sat_f64_u(nS)
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = 4693751642179239936
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4693754803275169792
	gE = 50115
	*(*uint16)(unsafe.Add(b, uint32(j)+16)) = uint16(gE)
	nT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = nT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(kU)
	nU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(j)+48)) = nU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(b, uint32(j)+19)) = uint8(kV)
	gF = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+20)) = uint8(gF)
	*(*int64)(unsafe.Add(b, uint32(j)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[115])))
	if aT != 0 {
		goto bf
	}
	gG = Fn10115(m, 641328)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3432)) = base.F64_convert_i32_u(gG)
	c8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c8
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = kY
	Fn9394(m, a+6928, a+952, 2394816, a+936)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
bg:
	F = Fn10049(m, fc, 72)
	b = m.M
	G = f + F
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = F + 16
	aU = 0
	*(*int32)(unsafe.Add(b, uint32(G))) = aU
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = k0
	Fn10109(m, F, aU, a+920)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(G))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3416)) = base.F64_convert_i32_u(F)
	c9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c9
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k3
	Fn9301(m, a+6928, a+904, a+888)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = k5
	goto aV
aR:
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ks
	Fn9072(m, a+3736, a+1096)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aS
aT:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aQ)
	goto aU
bd:
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = kN
	Fn9072(m, a+3736, a+984)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto be
bf:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aT)
	goto bg
a9:
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = lb
	Fn9072(m, a+3736, a+1224)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto ba
bb:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(aX)
	goto bc
aJ:
	if di == 0 {
		d = e
		goto b
	}
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = lA
	gU = Fn10003(m, a+520)
	b = m.M
	if gU == 0 {
		d = e
		goto b
	}
	goto aK
aL:
	aY = base.I32_wrap_i64(dp)
	V = base.I32_wrap_i64(dq)
	if V&-129 != 67 {
		goto bh
	}
	if aY&-129 == 67 {
		goto bi
	}
bh:
	if V != aY {
		goto c
	}
	if V != 4 {
		goto bj
	}
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = lK
	g0 = Fn10146(m, a+424, a+408)
	b = m.M
	if g0 == 0 {
		d = e
		goto b
	}
	goto c
bi:
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = lO
	g1 = Fn10130(m, a+392, a+376)
	b = m.M
	if g1 != 0 {
		d = e
		goto b
	}
	goto c
bj:
	if base.I32_trunc_sat_f64_u(eA) == base.I32_trunc_sat_f64_u(eB) {
		d = e
		goto b
	}
	goto c
aM:
	if dv == 0 {
		goto L
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = lS
	g5 = Fn10003(m, a+312)
	b = m.M
	if g5 != 0 {
		d = e
		goto b
	}
	goto L
M:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dy
	dz = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = dz
	dA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dA
	Fn9303(m, a+6928, a+264, a+248, 1512546099)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = lZ
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l3
	Fn10157(m, a+6928, a+232, 183536, 4825824)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dB
	Fn10157(m, a+6928, a+216, 111736, 4825896)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dD
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l5
	Fn10157(m, a+6928, a+200, 430200, 4825968)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dF
	Fn10157(m, a+4416, a+184, 368, 4826040)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = md
	Fn9876(m, a+6928, a+168, a+152, a+136, a+120)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = mf
	d = e
	goto b
aN:
	if dw == 0 {
		goto N
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = lW
	g6 = Fn10003(m, a+280)
	b = m.M
	if g6 == 0 {
		goto N
	}
	goto M
aG:
	if dR == 0 {
		d = e
		goto b
	}
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = mx
	hk = Fn10003(m, a+2104)
	b = m.M
	if hk == 0 {
		d = e
		goto b
	}
	goto aH
I:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dU
	dV = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = dV
	dW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dW
	Fn9303(m, a+6928, a+2056, a+2040, 1512546099)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = mF
	Fn10157(m, a+6928, a+2024, 183536, 4827048)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dX
	Fn10157(m, a+6928, a+2008, 111736, 4827120)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = dZ
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = mH
	Fn10157(m, a+6928, a+1992, 111688, 4827192)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = d2
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = mN
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d2
	Fn9876(m, a+6928, a+1976, a+1960, a+1944, a+1928)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = mP
	d = e
	goto b
aI:
	if dS == 0 {
		goto J
	}
	mA = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = mB
	hl = Fn10003(m, a+2072)
	b = m.M
	if hl == 0 {
		goto J
	}
	goto I
aC:
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = na
	Fn9072(m, a+3736, a+1576)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto aD
aE:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(a3)
	goto aF
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var dF, a, dG, dH, dI, av, d, aw, ax, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, ay, z, G, dR, f, az, dS, dT, dU, dV, dW, dX, dY, dZ, aA int32
	var aB, d0, d1, aC, T, g, aD, d2, d3, d4, U, d5, d6, d7, aE, d8 int32
	var d9, ea, eb, ec, ed, ee, H, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, V, ez, aF, aG, k int32
	var aH, W, eA, eB, eC, eD, eE, eF, eG, eH, aI, eI, eJ, eK, eL, eM int32
	var X, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, aJ, Y, e, aK, fT, fU, fV, Z, fW, fX, fY int32
	var aL, aM, fZ, f0, f1, A, j, f2, f3, f4, f5, f6, f7, f8, aN, aa int32
	var h, aO, f9, ga, gb, ab, gc, gd, ge, aP, aQ, gf, gg, gh, B, I int32
	var C, gi, aR, ac, v, gj, gk, gl, aS, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, aT, gy, gz, gA, gB, gC int32
	var c, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int64
	var gS, gT, gU, gV, gW, gX, gY, aU, gZ, g0, g1, g2, g3, g4, g5, aV int64
	var g6, g7, g8, g9, aW, aX, ha, hb, aY, aZ, hc, hd, he, hf, hg, hh int64
	var hi, hj, a0, a1, a2, a3, hk, a4, hl, hm, a5, a6, a7, l, hn, ho int64
	var hp, hq, n, a8, a9, hr, hs, ht, hu, hv, hw, hx, ba, hy, hz, hA int64
	var hB, hC, hD, bb, hE, hF, bc, bd, hG, be, hH, J, K, ad, hI, w int64
	var bf, bg, bh, hJ, ae, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, L int64
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, N, il, im, in, io, ip int64
	var iq, ir, bi, is, it, iu, af, iv, bj, bk, iw, ix, iy, iz, iA, iB int64
	var iC, iD, bl, iE, o, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, bm, bn, iX, bo, iY, iZ, i0, i1, i2 int64
	var i3, i4, bp, bq, i5, i6, br, i7, i8, i9, ag, ja, bs, jb, jc, bt int64
	var jd, je, bu, jf, jg, jh, ji, jj, jk, bv, bw, jl, jm, bx, by, bz int64
	var bA, jn, jo, jp, jq, jr, js, ah, jt, x, bB, bC, bD, ju, ai, jv int64
	var jw, jx, jy, jz, jA, bE, bF, bG, bH, O, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, bI, bJ, jT, jU int64
	var bK, bL, jV, jW, jX, jY, P, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var bM, bN, j8, j9, bO, bP, bQ, bR, ka, kb, kc, kd, bS, ke, kf, kg int64
	var kh, bT, bU, ki, kj, bV, kk, kl, km, kn, ko, kp, bW, bX, kq, kr int64
	var bY, bZ, ks, kt, ku, kv, kw, kx, ky, kz, b0, b1, b2, b3, kA, kB int64
	var kC, kD, b4, b5, b6, b7, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, b8, kY, kZ, k0, k1, k2 int64
	var k3, b9, ca, k4, k5, cb, cc, cd, ce, cf, cg, k6, k7, k8, k9, la int64
	var lb, aj, lc, y, ch, ci, cj, ld, ak, le, lf, lg, lh, li, lj, ck int64
	var cl, cm, cn, Q, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz, lA, lB, co, cp, lC, lD, cq, cr, lE, lF, lG, lH int64
	var R, lI, lJ, lK, lL, lM, lN, lO, al, cs, ct, cu, lP, lQ, cv, cw int64
	var p, lR, lS, q, cx, cy, lT, lU, lV, lW, lX, lY, cz, cA, lZ, cB int64
	var l3, l4, l5, cC, cD, l6, l7, l8, l9, cE, cF, ma, mb, cG, cH, cI int64
	var cJ, mc, md, me, mf, cK, mg, mh, mi, mj, cL, cM, mk, cN, ml, mm int64
	var mn, mo, r, mp, mq, mr, ms, s, cO, cP, mt, mu, mv, mw, mx, cQ int64
	var cR, my, cS, mz, mA, mB, cT, am, an, cU, mC, mD, cV, cW, ao, cX int64
	var S, t, ap, cY, cZ, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO int64
	var mP, c0, c1, mQ, mR, mS, mT, mU, mV, c2, c3, mW, mX, mY, mZ, c4 int64
	var c5, m0, m1, m2, m3, c6, c7, m4, c8, m5, c9, da, u, m6, aq, db int64
	var m7, m8, ar, as, m9, na, dc, nb, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, no, np int64
	var dd, nq, nr, de, df, ns, nt, dg, dh, nu, nv, nw, di, dj, D, nx float64
	var ny, nz, nA, dk, at, i, nB, dl, nC, nD, nE, dm, dn, do, dp, dq float64
	var E, nF, dr, ds, dt, du, dv, dw, F, nG, dx, nH, nI, dy, dz, nJ float64
	var dA, dB, nK, nL, dC, dD, nM, nN, nO, nP, dE, nQ, au, nR float64
	dF = m.G0
	a = dF - 6240
	m.G0 = a
	if 33030144 <= uint32(a+4176) {
		goto I
	}
	dG = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dG-(a+4176)) < 131073 {
		goto I
	}
	Fn8678(m, a+4176)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	gD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gE
	Fn5559(m, a+4160, a, a+3104)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	av = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	aw = Fn10106(m, av, 2)
	b = m.M
	ax = d + aw
	*(*int32)(unsafe.Add(b, uint32(ax))) = av
	gF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gG
	Fn10157(m, a+4128, a+3088, 127048, 4920864)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gI
	Fn10157(m, a+4112, a+3072, 622128, 4920936)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 72
	dd = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = dd
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gK
	Fn9920(m, a+3648, a+3056)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gO
	Fn9212(m, a+6224, a+3040, a+3024)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = dd
	dN = *(*int32)(unsafe.Add(b, uint32(ax)+12))
	if dN == 0 {
		goto ae
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gQ
	Fn10157(m, a+4064, a+3008, 317672, 4921008)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gU
	Fn9881(m, a+4080, a+2992, a+2976)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
af:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = base.F64_convert_i32_u(l1)
	ay = d + l1
	aU = int64(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[116]))))
	nq = *(*float64)(unsafe.Add(b, uint32(ay)+uint32(_consts[117])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = nq
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = aU
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = g1
	z = a + 3632
	G = a + 2944
	dR = m.G0
	f = dR - 48
	m.G0 = f
	az = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if az == 6 {
		goto ag
	}
	if az != 33 {
		goto ah
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(G)+8))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(G)))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = g3
	Fn8721(m, f+32, f+16)
	b = m.M
	g4 = *(*int64)(unsafe.Add(b, uint32(f)+40))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(f)+32))
	*(*int64)(unsafe.Add(b, uint32(f))) = g5
	Fn8779(m, z, f)
	b = m.M
J:
	m.G0 = f + 48
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if 1 < uint64(aV+-1) {
		goto ai
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+3632))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto K
	}
L:
	Fn10017(m, 42, 243456)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ae:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gW
	Fn9073(m, a+6224, a+2960)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = gY
	goto af
ag:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	dS = *(*int32)(unsafe.Add(b, _consts[1]))
	nr = *(*float64)(unsafe.Add(b, uint32(G)))
	dT = *(*int32)(unsafe.Add(b, uint32(dS+base.I32_trunc_sat_f64_u(nr))))
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(dT)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_convert_i32_u(int32(uint32(dU)>>4) & 1)
	goto J
ah:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(z))) = 0
	goto J
K:
	Fn9120(m, a+4096, 4)
	b = m.M
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = g9
	Fn10157(m, a+6224, a+2912, 376, 4921080)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = aX
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aW
	Fn9306(m, a+6224, a+2896, a+2880)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = -2251799813685248
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aZ
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aZ
	Fn9895(m, l0, a+2864, a+2848, a+2832, 0, a+3624)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hf
	Fn10157(m, a+6224, a+2816, 450192, 4921152)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = hh
	aA = *(*int32)(unsafe.Add(b, _consts[6]))
	aB = aA + 7352
M:
	hi = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hj
	Fn10157(m, a+6224, a+2800, 450192, 4921296)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = a1
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = a0
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = a3
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = hk
	a4 = a3 & 4294967295
	if a4 == 72 {
		goto aj
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hm
	Fn9115(m, a+6224, a+2784)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = a5
	Fn10116(m, a+2768)
	b = m.M
aj:
	ns = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	aC = base.I32_trunc_sat_f64_u(ns)
	T = d + aC
	a7 = a4
	g = 0
ak:
	if base.I32_wrap_i64(a7) != 72 {
		goto al
	}
	aD = *(*int32)(unsafe.Add(b, uint32(T)))
	if aD <= g {
		goto g
	}
	if uint32(aD) <= uint32(g) {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(d2) <= uint32(g) {
		goto h
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(T)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+d3+g<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = l
i:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bd
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hG
	if base.I32_wrap_i64(bd) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3608)) = base.F64_convert_i32_u(aC)
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = be
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hH
	Fn9424(m, a+4032, a+2640, g)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
an:
	H = g + 1
j:
	J = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = J
	Fn10157(m, a+6224, a+2624, 622144, 4921368)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ad
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hI
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = w
	D = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	bf = ad + -1
	if 3 < uint64(bf) {
		goto k
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ao
	}
	bg = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(bg) {
		goto ap
	}
	bh = bg
aq:
	ae = bh
N:
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = ae
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hP
	Fn9927(m, a+4000, 2, aA+7374, a+2608, l1, a+2592, a+2576, 1, a+3536)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hR
	Fn9115(m, a+3984, a+2560)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hT
	Fn10116(m, a+2544)
	b = m.M
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = L
	hU = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hV
	ei = Fn9956(m, a+2528, a+2512, 0)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 0 {
		goto ar
	}
as:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hX
	Fn9957(m, a+3952, a+2496)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hZ
	el = Fn9958(m, a+2480)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto at
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = h1
	Fn9477(m, a+6224, a+2464)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = h3
at:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = h9
	Fn10157(m, a+3920, a+2448, 431352, 4921440)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = id
	Fn10157(m, a+3888, a+2432, 183536, 4921512)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ii = *(*int64)(unsafe.Add(b, uint32(l0)))
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ii
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ih
	Fn9870(m, a+6224, a+2416, a+2400, a+2384)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = N
	il = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = im
	er = Fn9956(m, a+2368, a+2352, 0)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto as
	}
ar:
	in = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if in != 0 {
		goto au
	}
	nx = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.I32_trunc_sat_f64_u(nx) == 0 {
		goto av
	}
au:
	Fn10117(m)
	b = m.M
	io = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ip
	Fn9116(m, a+6224, a+2336)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
av:
	iq = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ir
	Fn10157(m, a+6224, a+2320, 622176, 4921584)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bi
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = is
	if base.I32_wrap_i64(bi) != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	ny = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	ev = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ny))))
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(ev)
	V = a + 4000
O:
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	nA = *(*float64)(unsafe.Add(b, uint32(V)))
	dk = base.F64_add(nA, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = dk
	at = dk
ax:
	if base.F64_ge(at, float64(0)) == 0 {
		goto ay
	}
	i = at
az:
	iC = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = iD
	Fn10157(m, a+6224, a+2240, 622176, 4921656)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bl
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = i
	aF = base.I32_wrap_i64(bl)
	if aF != 72 {
		goto aA
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto P
	}
	k = base.I32_trunc_sat_f64_u(i)
aB:
	if 2147483646 < uint32(k) {
		goto Q
	}
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto Q
	}
	nB = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	aH = base.I32_trunc_sat_f64_u(nB)
	W = d + aH
	eA = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(eA) <= uint32(k) {
		goto l
	}
	eB = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(eB) <= uint32(k) {
		goto l
	}
	eC = *(*int32)(unsafe.Add(b, uint32(W)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+eC+k<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = o
m:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bn
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = iX
	if base.I32_wrap_i64(bn) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = base.F64_convert_i32_u(aH)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bo
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = iY
	Fn9424(m, a+3968, a+2128, k)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
aD:
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = i0
n:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = i4
	Fn10157(m, a+6224, a+2112, 139696, 4921728)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bp
	aI = Fn10129(m, a+2096, 142488, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 2
	if aI != 0 {
		goto aE
	}
	dl = float64(1)
aF:
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = dl
	if aI != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = i
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i6
	Fn10157(m, a+6224, a+2080, 622176, 4921800)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = br
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = i7
	if base.I32_wrap_i64(br) != 72 {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = 1
	nC = *(*float64)(unsafe.Add(b, uint32(a)+3968))
	eJ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(nC))))
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eJ)
	X = a + 3952
R:
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	nE = *(*float64)(unsafe.Add(b, uint32(X)))
	dm = base.F64_add(nE, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = dm
	dn = dm
aI:
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 2
	if base.F64_eq(i, dn) != 0 {
		goto aJ
	}
	do = float64(0)
aK:
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = do
aG:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	if 1 < uint64(bu+-1) {
		goto aL
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto S
	}
T:
	j4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = j7
	Fn10157(m, a+6224, a+1584, 660208, 4922304)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bM
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = j9
	Fn10157(m, a+6224, a+1568, 594632, 4922376)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bO
	Fn10157(m, a+6224, a+1552, 183536, 4922448)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bR
	ka = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kd = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = kd
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = kc
	Fn9870(m, a+3384, a+1536, a+1520, a+1504)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	if 1 < uint64(bS+-1) {
		goto aM
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+3384))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) != 1 {
		goto o
	}
d:
	km = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = kp
	Fn10157(m, a+6224, a+1408, 431352, 4924536)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = bW
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = kr
	Fn10157(m, a+6224, a+1392, 594632, 4924608)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bY
	Fn10157(m, a+3856, a+1376, 183536, 4924680)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kv = *(*int64)(unsafe.Add(b, uint32(l0)))
	kw = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = kx
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = kv
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ku
	Fn9870(m, a+6224, a+1360, a+1344, a+1328)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = kz
	Fn10157(m, a+6224, a+1312, 3152, 4924752)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = b0
	Fn10157(m, a+6224, a+1296, 139696, 4924824)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b2
	fl = Fn10129(m, a+1280, 595240, 10)
	b = m.M
	if fl == 0 {
		goto aN
	}
	kA = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = kB
	Fn10157(m, a+3904, a+1264, 3152, 4924896)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = kD
	Fn10157(m, a+6224, a+1248, 594632, 4924968)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b4
	Fn10157(m, a+6224, a+1232, 139696, 4925040)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b6
	fp = Fn10129(m, a+1216, 593944, 8)
	b = m.M
	if fp != 0 {
		goto p
	}
	kE = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = kH
	Fn10157(m, a+3824, a+1200, 660232, 4925112)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = kL
	Fn10157(m, a+3792, a+1184, 3152, 4925184)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = kN
	Fn10157(m, a+3776, a+1168, 594632, 4925256)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = kP
	Fn10157(m, a+3760, a+1152, 594416, 4925328)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = kR
	Fn10157(m, a+3744, a+1136, 183536, 4925400)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	kV = *(*int64)(unsafe.Add(b, uint32(l0)))
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = kX
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = kV
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = kU
	Fn9870(m, a+3368, a+1120, a+1104, a+1088)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	if 1 < uint64(b8+-1) {
		goto aO
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+3368))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto p
	}
b:
	dx = base.F64_add(i, float64(-1))
	if base.F64_ge(dx, float64(0)) != 0 {
		i = dx
		goto az
	}
ay:
	lN = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = lO
	Fn10157(m, a+6224, a+640, 623648, 4925976)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = al
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cs
	ct = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cs
	cu = al & 4294967295
	if cu == 72 {
		goto aP
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = lQ
	Fn9115(m, a+6224, a+624)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cv
	Fn10116(m, a+608)
	b = m.M
aP:
	nH = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	aJ = base.I32_trunc_sat_f64_u(nH)
	Y = d + aJ
	e = 0
c:
	if cu != 72 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(b, uint32(Y)))
	if aK <= e {
		goto q
	}
	if uint32(aK) <= uint32(e) {
		goto r
	}
	fT = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(fT) <= uint32(e) {
		goto r
	}
	fU = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fU+e<<3)))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = p
s:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cA
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = lZ
	if base.I32_wrap_i64(cA) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_u(aJ)
	cB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cB
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = l3
	Fn9424(m, a+6224, a+544, e)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = l5
aS:
	A = a + 3936
	j = e + 1
t:
	cC = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = cC
	l6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l9
	Fn10157(m, a+6224, a+528, 660208, 4926048)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cE
	ma = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = mb
	Fn10157(m, a+6224, a+512, 594416, 4926120)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cG
	Fn10157(m, a+6224, a+496, 183536, 4926192)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = cJ
	mc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = md
	me = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	mf = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = mf
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = me
	Fn9870(m, a+3248, a+480, a+464, a+448)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	if 1 < uint64(cK+-1) {
		goto aT
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		e = j
		goto c
	}
aU:
	mi = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = mj
	Fn10157(m, a+3840, a+416, 623672, 4926264)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = cM
	mk = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = mk
	cN = cM & 4294967295
	if cN == 72 {
		goto aV
	}
	ml = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = mm
	Fn9115(m, a+3808, a+400)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = mo
	Fn10116(m, a+384)
	b = m.M
aV:
	nK = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	aN = base.I32_trunc_sat_f64_u(nK)
	aa = d + aN
	h = 0
aW:
	if cN != 72 {
		goto aX
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aa)))
	if aO <= h {
		goto u
	}
	if uint32(aO) <= uint32(h) {
		goto v
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(f9) <= uint32(h) {
		goto v
	}
	ga = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+ga+h<<3)))
	if r == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = r
w:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cR
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = my
	if base.I32_wrap_i64(cR) != 0 {
		goto aZ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(aN)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cS
	mz = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = mz
	Fn9424(m, a+6224, a+320, h)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = mA
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = mB
aZ:
	B = a + 3760
	I = h + 1
x:
	cT = *(*int64)(unsafe.Add(b, uint32(B)))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cT
	am = *(*int64)(unsafe.Add(b, uint32(B)+8))
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = am
	C = base.I32_wrap_i64(am)
	if uint32(C+-80) < 12 {
		ap = an
		goto U
	}
	nN = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	cU = 0
	if C == 72 {
		S = cU
		goto V
	}
	if C == 195 {
		S = cU
		goto V
	}
	mC = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = mC
	mD = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = mD
	Fn9115(m, a+6224, a+304)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cV
	Fn10116(m, a+288)
	b = m.M
	nO = *(*float64)(unsafe.Add(b, uint32(a)+3760))
	aR = base.I32_trunc_sat_f64_u(nO)
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	cX = ao & 4294967295
	if cX != 0 {
		goto W
	}
	if aR != 0 {
		goto W
	}
	S = ao
V:
	if C != 72 {
		ap = S
		goto U
	}
	ac = base.I32_trunc_sat_f64_u(nN)
	v = d + ac
	gj = *(*int32)(unsafe.Add(b, uint32(v)))
	if gj == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if gk == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(b, uint32(v)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+gl)))
	if t == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(t) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = t
z:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c7
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = m4
	if base.I32_wrap_i64(c7) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(ac)
	c8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c8
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = m5
	Fn9424(m, a+3712, a+272, 0)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
a1:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = c9
	gu = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(gu) < 2 {
		goto e
	}
	gv = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(gv) < 2 {
		goto e
	}
	gw = *(*int32)(unsafe.Add(b, uint32(v)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+gw)+8))
	if u == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	au = base.F64_reinterpret_i64(u)
	ar = 1
X:
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = au
	as = S
Y:
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = na
	aT = 0
	dc = as
a3:
	if dc != 0 {
		goto a4
	}
	if aT == 0 {
		goto a5
	}
a4:
	Fn10117(m)
	b = m.M
	nb = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = nc
	Fn9116(m, a+6224, a+80)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
a5:
	nd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ng
	Fn10157(m, a+6224, a+64, 431352, 4926336)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = nh
	nR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = nR
	ni = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = nj
	Fn10157(m, a+3680, a+48, 183536, 4926408)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	nk = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = nk
	nl = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	nn = *(*int64)(unsafe.Add(b, uint32(l0)))
	no = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a))) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = np
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = nn
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = nm
	Fn9870(m, a+6224, a+32, a+16, a)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	h = I
	goto aW
ai:
	if aV == 0 {
		goto L
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = g7
	dV = Fn10003(m, a+2928)
	b = m.M
	if dV == 0 {
		goto L
	}
	goto K
h:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bc
	goto i
g:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	if ht != 0 {
		goto a6
	}
	nu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if base.I32_trunc_sat_f64_u(nu) == 0 {
		goto a7
	}
a6:
	Fn10117(m)
	b = m.M
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hv
	Fn9116(m, a+6224, a+2720)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
a7:
	hw = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hx
	Fn10157(m, a+6224, a+2704, 450192, 4921224)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = ba
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = hy
	if ba != 1 {
		goto Z
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if hz != 1 {
		goto Z
	}
	nv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	nw = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	if base.F64_gt(nv, nw) != 0 {
		goto aa
	}
f:
	m.G0 = a + 6240
	return
al:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ho
	Fn9207(m, a+6224, a+2752)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hq
	nt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	U = d + base.I32_trunc_sat_f64_u(nt)
	d5 = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(d5) < 3 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(d6) <= 2 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(U)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+d7)+16))
	if n == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(n) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = n
B:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	if 1 < uint64(a9+-1) {
		goto a9
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+3592))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) != 1 {
		H = g
		goto j
	}
	goto g
am:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
A:
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = a8
	goto B
a8:
	if n&4398046511104 != 0 {
		aE = a + 3592
		*(*int64)(unsafe.Add(b, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3592)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto B
a9:
	if a9 == 0 {
		H = g
		goto j
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hs
	d8 = Fn10003(m, a+2736)
	b = m.M
	if d8 == 0 {
		H = g
		goto j
	}
	goto g
aa:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	if 1 < uint64(bb+-1) {
		goto ba
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto M
	}
	goto f
Z:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hD
	eb = Fn10149(m, a+2688, a+2672)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 1 {
		goto f
	}
	goto aa
ba:
	if bb == 0 {
		goto f
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hF
	ed = Fn10003(m, a+2656)
	b = m.M
	if ed != 0 {
		goto M
	}
	goto f
k:
	ae = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto N
ao:
	if base.F64_ge(D, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto k
	}
bb:
	hJ = Fn9997(m, D)
	b = m.M
	ae = hJ
	goto N
ap:
	bh = 9221120237041090560
	goto aq
aw:
	it = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = iu
	Fn9872(m, a+6224, a+2304)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = af
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = iv
	if base.I32_wrap_i64(af) != 4 {
		goto bc
	}
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bj
	bk = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bk
	iw = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bk
	Fn9070(m, a+6224, 1, a+2272, a+2256)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = iz
	nz = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	at = nz
	goto ax
bc:
	if af == 1 {
		V = a + 4000
		goto O
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = iB
	Fn9067(m, a+6224, a+2288)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	V = a + 6224
	goto O
l:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bm
	goto m
aA:
	if aF&-129 != 67 {
		goto bd
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = iO
	Fn9060(m, a+6224, a+2192, a+2176)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = iQ
	goto n
P:
	if base.F64_gt(i, float64(0)) != 0 {
		goto be
	}
	aG = 0
bf:
	k = aG
	goto aB
be:
	aG = -1
	goto bf
Q:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = iI
	Fn9878(m, a+6224, a+2160, a+2144)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = iK
	goto n
aC:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
bd:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = iU
	Fn9878(m, a+6224, a+2224, a+2208)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = iW
	goto n
aE:
	dl = float64(0)
	goto aF
aH:
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = i9
	Fn9872(m, a+6224, a+2064)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ag
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = ja
	if base.I32_wrap_i64(ag) != 4 {
		goto bg
	}
	bs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bs
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = jc
	bt = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bs
	Fn9070(m, a+3936, 1, a+2032, a+2016)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	nD = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	dn = nD
	goto aI
bg:
	if ag == 1 {
		X = a + 3952
		goto R
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = je
	Fn9067(m, a+6224, a+2048)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	X = a + 6224
	goto R
aJ:
	do = float64(1)
	goto aK
S:
	jh = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = jk
	Fn10157(m, a+6224, a+1984, 431352, 4921872)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bv
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = jm
	Fn10157(m, a+6224, a+1968, 594632, 4921944)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bx
	Fn10157(m, a+6224, a+1952, 183536, 4922016)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bA
	jn = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	jq = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = jp
	Fn9870(m, a+6224, a+1936, a+1920, a+1904)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = js
	Fn10157(m, a+6224, a+1888, 3152, 4922088)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ah
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jt
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = x
	E = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	bB = ah + -1
	if 3 < uint64(bB) {
		goto C
	}
	switch base.I32_wrap_i64(bB) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto bh
	}
	bC = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(bC) {
		goto bi
	}
	bD = bC
bj:
	ai = bD
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ai
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = jA
	Fn9927(m, a+6224, 2, aB, a+1872, l1, a+1856, a+1840, 1, a+3416)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bE
	Fn9115(m, a+6224, a+1824)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bG
	Fn10116(m, a+1808)
	b = m.M
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = O
	jB = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = jC
	eV = Fn9956(m, a+1792, a+1776, 0)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto bk
	}
bl:
	jD = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = jE
	Fn9957(m, a+6224, a+1760)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jI
	eY = Fn9958(m, a+1744)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto bm
	}
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jK
	Fn9477(m, a+6224, a+1728)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jM
bm:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = jS
	Fn10157(m, a+6224, a+1712, 431352, 4922160)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = bI
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = jU
	Fn10157(m, a+6224, a+1696, 183536, 4922232)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bL
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	jY = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = jY
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = jX
	Fn9870(m, a+6224, a+1680, a+1664, a+1648)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = P
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = j0
	e4 = Fn9956(m, a+1632, a+1616, 0)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		goto bl
	}
bk:
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if j1 != 0 {
		goto bn
	}
	nF = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.I32_trunc_sat_f64_u(nF) == 0 {
		goto b
	}
bn:
	Fn10117(m)
	b = m.M
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = j3
	Fn9116(m, a+6224, a+1600)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto b
aL:
	if bu == 0 {
		goto T
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = jg
	eN = Fn10003(m, a+2000)
	b = m.M
	if eN == 0 {
		goto T
	}
	goto S
C:
	ai = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto ab
bh:
	if base.F64_ge(E, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto C
	}
bo:
	ju = Fn9997(m, E)
	b = m.M
	ai = ju
	goto ab
bi:
	bD = 9221120237041090560
	goto bj
o:
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = kh
	Fn10157(m, a+6224, a+1472, 3152, 4924464)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bT
	ki = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = kj
	Fn5560(m, a+6224, l1, a+1456, a+1440)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	if 1 < uint64(bV+-1) {
		goto bp
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto d
	}
	goto b
aM:
	if bS == 0 {
		goto o
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = kf
	fb = Fn10003(m, a+1488)
	b = m.M
	if fb != 0 {
		goto d
	}
	goto o
bp:
	if bV == 0 {
		goto d
	}
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = kl
	fe = Fn10003(m, a+1424)
	b = m.M
	if fe != 0 {
		goto b
	}
	goto d
aN:
	la = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = lb
	Fn10157(m, a+6224, a+944, 3152, 4925760)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = aj
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = lc
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = y
	F = *(*float64)(unsafe.Add(b, uint32(a)+3904))
	ch = aj + -1
	if 3 < uint64(ch) {
		goto D
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bq
	}
	ci = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(ci) {
		goto br
	}
	cj = ci
bs:
	ak = cj
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ak
	le = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = lj
	Fn9927(m, a+6224, 2, aB, a+928, l1, a+912, a+896, 1, a+3312)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ck
	Fn9115(m, a+6224, a+880)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cm
	Fn10116(m, a+864)
	b = m.M
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	lk = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ll
	fF = Fn9956(m, a+848, a+832, 0)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto bt
	}
bu:
	lm = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ln
	Fn9957(m, a+6224, a+816)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = lr
	fI = Fn9958(m, a+800)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto bv
	}
	ls = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = lt
	Fn9477(m, a+6224, a+784)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = lv
bv:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = lB
	Fn10157(m, a+6224, a+768, 431352, 4925832)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = co
	lC = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = lD
	Fn10157(m, a+6224, a+752, 183536, 4925904)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cr
	lE = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	lH = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = lH
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = lG
	Fn9870(m, a+6224, a+736, a+720, a+704)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	lI = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = lJ
	fO = Fn9956(m, a+688, a+672, 0)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto bu
	}
bt:
	lK = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	if lK != 0 {
		goto bw
	}
	nG = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	if base.I32_trunc_sat_f64_u(nG) == 0 {
		goto b
	}
bw:
	Fn10117(m)
	b = m.M
	lL = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = lM
	Fn9116(m, a+6224, a+656)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
p:
	k0 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = k3
	Fn10157(m, a+6224, a+1056, 431352, 4925472)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = b9
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = k5
	Fn10157(m, a+6224, a+1040, 3152, 4925544)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cb
	Fn10157(m, a+6224, a+1024, 3152, 4925616)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cd
	Fn10157(m, a+6224, a+1008, 183536, 4925688)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cg
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	k9 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = k9
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = k8
	Fn9870(m, a+6224, a+992, a+976, a+960)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto b
aO:
	if b8 == 0 {
		goto b
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = kZ
	fw = Fn10003(m, a+1072)
	b = m.M
	if fw == 0 {
		goto b
	}
	goto p
D:
	ak = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto ac
bq:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto D
	}
bx:
	ld = Fn9997(m, F)
	b = m.M
	ak = ld
	goto ac
br:
	cj = 9221120237041090560
	goto bs
r:
	cz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = cz
	goto s
q:
	lV = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if lV != 0 {
		goto by
	}
	nJ = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.I32_trunc_sat_f64_u(nJ) == 0 {
		goto bz
	}
by:
	Fn10117(m)
	b = m.M
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = lX
	Fn9116(m, a+6224, a+560)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
bz:
	lY = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))))
	a7 = lY
	g = H
	goto ak
aQ:
	lR = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = lS
	Fn9207(m, a+3728, a+592)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	nI = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	Z = d + base.I32_trunc_sat_f64_u(nI)
	fW = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(fW) < 3 {
		goto E
	}
	fX = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(fX) <= 2 {
		goto E
	}
	fY = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fY)+16))
	if q == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(q) {
		goto bA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = q
F:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if 1 < uint64(cy+-1) {
		goto bB
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) != 1 {
		A = a + 3728
		j = e
		goto t
	}
	goto q
aR:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto s
E:
	cx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cx
	goto F
bA:
	if q&4398046511104 != 0 {
		aL = a + 3264
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto F
bB:
	aM = a + 3728
	if cy == 0 {
		A = aM
		j = e
		goto t
	}
	lT = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = lU
	fZ = Fn10003(m, a+576)
	b = m.M
	if fZ == 0 {
		A = aM
		j = e
		goto t
	}
	goto q
aT:
	if cK == 0 {
		e = j
		goto c
	}
	mg = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mh
	f6 = Fn10003(m, a+432)
	b = m.M
	if f6 == 0 {
		e = j
		goto c
	}
	goto aU
v:
	cQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = cQ
	goto w
u:
	mv = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if mv != 0 {
		goto bC
	}
	nM = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	if base.I32_trunc_sat_f64_u(nM) == 0 {
		e = j
		goto c
	}
bC:
	Fn10117(m)
	b = m.M
	mw = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = mx
	Fn9116(m, a+6224, a+336)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	e = j
	goto c
aX:
	mp = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = mq
	Fn9207(m, a+6224, a+368)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ms
	nL = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	ab = d + base.I32_trunc_sat_f64_u(nL)
	gc = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(gc) < 3 {
		goto G
	}
	gd = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(gd) <= 2 {
		goto G
	}
	ge = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+ge)+16))
	if s == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(s) {
		goto bD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = s
H:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if 1 < uint64(cP+-1) {
		goto bE
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) != 1 {
		B = a + 3728
		I = h
		goto x
	}
	goto u
aY:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto w
G:
	cO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cO
	goto H
bD:
	if s&4398046511104 != 0 {
		aP = a + 3216
		*(*int64)(unsafe.Add(b, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto H
bE:
	aQ = a + 3728
	if cP == 0 {
		B = aQ
		I = h
		goto x
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = mu
	gf = Fn10003(m, a+352)
	b = m.M
	if gf == 0 {
		B = aQ
		I = h
		goto x
	}
	goto u
y:
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = c6
	goto z
ad:
	mU = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = mV
	if aS != 67 {
		goto bF
	}
	c2 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = c2
	c3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = c3
	mW = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = mX
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c3
	Fn9060(m, a+6224, a+112, a+96)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = mZ
	as = ap
	goto Y
bG:
	c0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c0
	c1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c1
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = mR
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c1
	Fn9060(m, a+6224, a+176, a+160)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = mT
	goto ad
W:
	mI = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = mJ
	Fn9207(m, a+6224, a+240)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = mN
	Fn9207(m, a+6224, a+224)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = mP
	aT = base.B2i32(cX == 0) | base.B2i32(aR != 0)
	dc = ao
	goto a3
U:
	aS = C & -129
	if aS == 67 {
		goto bG
	}
	cY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cZ
	mE = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = mE
	mF = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = mF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cZ
	Fn9878(m, a+6224, a+208, a+192)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = mH
	goto ad
a0:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto z
bF:
	c4 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c4
	c5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c5
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = m0
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = m1
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c5
	Fn9878(m, a+6224, a+144, a+128)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = m2
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = m3
	as = ap
	goto Y
e:
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(ac)
	db = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = db
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = m7
	Fn9424(m, a+6224, a+256, 1)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	nQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	au = nQ
	ar = m8
	goto X
a2:
	if u&4398046511104 == 0 {
		goto bH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	nP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	dE = nP
	aq = m6
bI:
	if base.I32_wrap_i64(aq) != 0 {
		au = dE
		ar = aq
		goto X
	}
	goto e
bH:
	dE = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	aq = int64(uint64(u)>>43) & 255
	goto bI
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fa, b, fb, fc, d, f, fd, fe, ff, fg, be, fh, fi, fj, fk, fl int32
	var fm, bf, w, bg, aA, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, aB, fA, fB, bh, fC, fD, bi, bj, g, fE, bk, fF, fG, B int32
	var Z, fH, o, bl, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bm, bn int32
	var h, bo, fS, fT, C, aa, fU, p, bp, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, aC, D, ab, bq, ac, br, bs, x, ad, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, ae, gl, gm, gn int32
	var gp, gq, bt, gr, bu, gs, gt, gu, gv, gw, bv, bw, i, gx, bx, gy int32
	var gz, E, af, gA, q, by, gB, gC, gD, gE, bz, gF, gG, gH, gI, gJ int32
	var gK, gL, bA, bB, j, gM, bC, gN, gO, F, ag, gP, r, bD, gQ, gR int32
	var gS, gT, bE, gU, gV, gW, gX, gY, bF, gZ, g0, g1, g2, g3, bG, bH int32
	var k, g4, bI, g5, g6, G, ah, g7, s, bJ, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, bK, hi, hj, hk, hl, hm, bL, bM, l, hn, bN, ho int32
	var hp, H, ai, hq, t, bO, hr, hs, ht, hu, bP, hv, hw, hx, bQ, hy int32
	var bR, bS, n, bT, hz, hA, I, aj, hB, u, bU, hC, hD, hE, hF, bV int32
	var hG, hH, hI, hJ, hK, hL, bW, z, ak, bX, al, bY, bZ, b0, v, am int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var c, hX, hY, b1, b2, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, id, ie, ig, ih, y, ii, aD, b3, ij, ik, aE, il, im int64
	var in, io, b4, ip, iq, J, ir, aF, is, it, iu, b5, b6, iv, iw, aG int64
	var ix, iy, iz, iA, iB, iC, iD, iE, b7, b8, iF, iG, iH, iI, b9, ca int64
	var cb, cc, aH, an, iJ, iK, aI, cd, iL, iM, iN, ce, cf, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, cg, iX, iY, iZ, i0, i1, i2, i3, i4, ch int64
	var ci, cj, ck, i5, aJ, cl, cm, i6, i7, i8, cn, co, i9, ja, jb, jc int64
	var jd, je, jf, cp, jg, jh, ji, jj, jk, jl, jm, jn, jo, cq, jp, jq int64
	var jr, js, jt, ju, jv, jw, cr, cs, ct, cu, jx, aK, cv, cw, jy, jz int64
	var jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int64
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, ao, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int64
	var kl, km, kn, cx, ko, kp, aL, kq, kr, ks, cy, cz, kt, ku, A, kv int64
	var kw, kx, aM, ky, kz, cA, cB, cC, cD, kA, kB, kC, kD, cE, cF, cG int64
	var cH, cI, cJ, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, aN, kT, kU, cK, cL, kV, kW, kX, cM, kY, kZ, k0, k1, k2 int64
	var cN, k3, k4, k5, k6, k7, k8, k9, la, lb, cO, lc, ld, le, lf, lg int64
	var lh, cP, cQ, li, lj, cR, cS, cT, cU, lk, aO, cV, cW, ll, lm, ln int64
	var cX, cY, lo, lp, lq, cZ, lr, ls, lt, lu, lv, c0, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, c1, lF, lG, lH, lI, lJ, lK, c2, c3, lL, lM int64
	var c4, c5, c6, c7, lN, aP, c8, c9, lO, lP, lQ, lR, da, aQ, db, dc int64
	var lS, lT, dd, lU, lV, lW, de, ap, lX, lY, aR, aS, df, dg, dh, di int64
	var aq, dj, lZ, l5, dk, l6, dl, l7, dm, dn, l8, l9, ma, mb, do, mc int64
	var md, me, mf, mg, mh, mi, mj, mk, dp, ml, mm, mn, mo, dq, dr, mp int64
	var mq, ds, dt, du, dv, mr, aT, dw, dx, ms, mt, aU, dy, dz, mu, mv int64
	var dA, mw, mx, my, dB, ar, mz, mA, aV, aW, dC, dD, dE, dF, as, dG int64
	var mB, mC, dH, mD, dI, mE, dJ, dK, mF, mG, mH, mI, mJ, mK, dL, mL int64
	var mM, mN, mO, mP, mQ, mR, mS, mT, dM, mU, mV, mW, mX, mY, mZ, dN int64
	var dO, m0, m1, dP, dQ, dR, dS, m2, aX, dT, dU, m3, m4, m5, m6, dV int64
	var aY, dW, at, m7, m8, aZ, dX, m9, na, nb, nc, nd, ne, dY, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, dZ, no, np, nq, nr, ns, nt, d0, d1 int64
	var nu, nv, d2, d3, d4, d5, nw, a0, d6, d7, nx, ny, nz, nA, nB, nC int64
	var nD, d8, d9, ea, eb, ec, ed, ee, nE, a1, ef, eg, eh, ei, nF, a2 int64
	var ej, ek, el, em, nG, a3, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int64
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, au, n3, n4, n5 int64
	var n6, n7, n8, n9, oa, ob, oc, od, oe, of, en, eo, ep, eq, er, es int64
	var et, og, a4, eu, ev, ew, ex, oh, a5, ey, ez, eA, eB, oi, a6, oj int64
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var a7, e, eC, oz, oA, oB, eD, oC, a8, oD, av, oE, eE, oF, oG, a9 float64
	var ba, oH, oI, oJ, eF, K, oK, eG, eH, oL, oM, oN, L, oO, oP, eI float64
	var eJ, eK, eL, oQ, aw, bb, oR, ax, oS, eM, oT, bc, oU, eN, eO, eP float64
	var oV, oW, eQ, N, oX, oY, eR, eS, oZ, o0, eT, O, o1, o2, eU, eV float64
	var o3, o4, eW, ay, eX, o5, eY, o6, o7, o8, o9, P, pa, eZ, e0, pb float64
	var pc, e1, az, e2, pd, e3, pe, pf, pg, ph, Q, pi, e4, e5, e6, e7 float64
	var bd, pj, pk, pl, R, pm, pn, e8, e9, po, S, T, U, pp, V, W float64
	var X, Y float64
	_ = ft
	fa = m.G0
	b = fa - 6336
	m.G0 = b
	if 33030144 <= uint32(b+4256) {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fb-(b+4256)) < 131073 {
		goto v
	}
	Fn8678(m, b+4256)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a7 = base.F64_convert_i32_u(l1)
	e = float64(0)
aw:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 72 {
		goto ax
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hY
	Fn9872(m, b+6320, b+2984)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eC
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b2
	if b1 != b2 {
		goto ay
	}
	if base.F64_lt(e, eC) != 0 {
		goto w
	}
x:
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ih
	m.G0 = b + 6336
	return
a:
	return
az:
	Fn10017(m, 42, 96824)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if b4 == 0 {
		goto y
	}
	if b4 != 7 {
		goto aA
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if base.I32_trunc_sat_f64_u(oD) == 0 {
		goto y
	}
aA:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iq
	Fn10157(m, b+4240, b+2824, 97528, 3374520)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = J
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ir
	if base.I32_wrap_i64(J) != 1 {
		Y = e
		goto e
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	ft = base.B2i32(J != 1)
	if J != 1 {
		goto aB
	}
	if base.F64_eq(av, float64(140)) != 0 {
		goto z
	}
aC:
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kn
	Fn5580(m, b+6320, b+2808)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if 1 < uint64(cx+-1) {
		goto aD
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) == 1 {
		goto A
	}
B:
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = os
	Fn5581(m, b+6320, l1, b+968)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ou
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if hU == 0 {
		goto az
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oy
	Fn9166(m, b+6320, b+952, 97528, b+936, 3376536, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	Y = e
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Y
	e = base.F64_add(Y, float64(1))
	goto aw
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto C
	}
	w = base.I32_trunc_sat_f64_u(e)
aF:
	if 2147483646 < uint32(w) {
		goto D
	}
	if base.F64_ne(e, base.F64_convert_i32_u(w)) != 0 {
		goto D
	}
	oA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = base.I32_trunc_sat_f64_u(oA)
	aA = d + bg
	fn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(fn) <= uint32(w) {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(fo) <= uint32(w) {
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+fp+w<<3)))
	if y == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(y) {
		goto aG
	}
	a8 = base.F64_reinterpret_i64(y)
	aE = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = a8
	goto b
ax:
	oz = *(*float64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(oz))))
	if base.F64_lt(e, base.F64_convert_i32_u(fm)) != 0 {
		goto aE
	}
	goto x
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e
	if be&-129 != 67 {
		goto aH
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h6
	Fn9060(m, b+6320, b+2904, b+2888)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = h8
	goto b
ay:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = h2
	fi = Fn10149(m, b+2968, b+2952)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != -1 {
		goto x
	}
	goto w
aH:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ic
	Fn9878(m, b+6320, b+2936, b+2920)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ie
	goto b
C:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aI
	}
	bf = 0
aJ:
	w = bf
	goto aF
aI:
	bf = -1
	goto aJ
D:
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = io
	Fn9878(m, b+4224, b+2872, b+2856)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(bg)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b3
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ij
	Fn9424(m, b+6320, b+2840, w)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	oC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	a8 = oC
	aE = ik
	goto E
aG:
	if y&4398046511104 == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eD = oB
	aD = ii
aL:
	if base.I32_wrap_i64(aD) != 0 {
		a8 = eD
		aE = aD
		goto E
	}
	goto c
aK:
	eD = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	aD = int64(uint64(y)>>43) & 255
	goto aL
f:
	Fn10017(m, 42, 243456)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 97192)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96968)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96968)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aF
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = is
	if aF == 0 {
		goto G
	}
	if aF != 7 {
		goto aM
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if base.I32_trunc_sat_f64_u(oE) == 0 {
		goto G
	}
aM:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iu
	Fn10157(m, b+6320, b+920, 128032, 3374592)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = b5
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iw
	Fn10157(m, b+6320, b+904, 128016, 3374664)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aG
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iz
	eE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	Fn10157(m, b+6320, b+888, 3152, 3374736)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	Fn10157(m, b+4144, b+872, 128040, 3374808)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = iE
	if aG != 1 {
		goto aN
	}
	aB = 1
	a9 = base.F64_add(eE, float64(1))
aO:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iI
	Fn10157(m, b+6320, b+824, 128016, 3374880)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = ca
	cb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	Fn5576(m, b+6320, l1, b+808, b+792)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = an
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = iJ
	if an == 0 {
		goto F
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	bh = base.I32_trunc_sat_f64_u(oH)
	if an != 7 {
		goto aP
	}
	if bh == 0 {
		goto F
	}
aP:
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aI
	oI = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = iK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = oI
	cd = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	Fn5581(m, b+6320, l1, b+776)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iM
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	Fn10157(m, b+6320, b+760, 128016, 3374952)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = ba
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ce
	eF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = eF
	bi = 6
	Fn9120(m, b+4096, bi)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	bj = base.I32_trunc_sat_f64_u(K)
	g = d + bj
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(iN)
	fE = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fE)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4682414302907334656
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = oJ
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eE
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = a9
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eF
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = ba
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bi)
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	if bk != 0 {
		goto aQ
	}
	fF = Fn10115(m, 292864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(fF)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iQ
	Fn9394(m, b+6320, b+744, 2220576, b+728)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
aR:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iS
	B = b + 3680
	Z = b + 712
	fH = m.G0
	o = fH - 48
	m.G0 = o
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bl == 6 {
		goto aS
	}
	if bl != 33 {
		goto aT
	}
	iT = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iU
	Fn8721(m, o+32, o+16)
	a = m.M
	iV = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = iW
	Fn8779(m, B, o)
	a = m.M
H:
	m.G0 = o + 48
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(cg+-1) {
		goto aU
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto I
	}
	goto f
aB:
	if base.I32_trunc_sat_f64_u(av) != 140 {
		goto aC
	}
	goto z
aN:
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = b8
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b8
	Fn9558(m, b+6320, b+856, b+840)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))))
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	aB = fz
	a9 = oG
	goto aO
aQ:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bk)
	goto aR
aS:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	oK = *(*float64)(unsafe.Add(a, uint32(Z)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(oK))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(fK)>>4) & 1)
	goto H
aT:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto H
I:
	fM = base.I32_wrap_i64(aH)
	Fn9120(m, b+4080, 8)
	a = m.M
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i0
	Fn10157(m, b+4064, b+680, 376, 3375024)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i4
	Fn9306(m, b+6320, b+664, b+648)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto h
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aV
	}
	cj = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(cj) {
		goto aW
	}
	ck = cj
aX:
	aJ = ck
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aJ
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cm
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cm
	Fn9895(m, b+4048, b+632, b+616, b+600, 1, b+3672)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = a7
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	oL = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = i8
	cn = 4638883538052055040
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	Fn5581(m, b+6320, l1, b+584)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jc
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	Fn10157(m, b+6320, b+568, 128040, 3375096)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bm = 6
	Fn9120(m, b+3984, bm)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	bn = base.I32_trunc_sat_f64_u(L)
	h = d + bn
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fM)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(jd)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(aB)
	jf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(jf)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(je)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = oF
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = oM
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = a9
	oO = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = oO
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ba
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = oN
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bm)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	if bo != 0 {
		goto aY
	}
	fS = Fn10115(m, 292928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = base.F64_convert_i32_u(fS)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cp
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ji
	Fn9394(m, b+6320, b+552, 2220648, b+536)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
aZ:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jk
	C = b + 3624
	aa = b + 520
	fU = m.G0
	p = fU - 48
	m.G0 = p
	bp = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bp == 6 {
		goto a0
	}
	if bp != 33 {
		goto a1
	}
	jl = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jm
	Fn8721(m, p+32, p+16)
	a = m.M
	jn = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = jo
	Fn8779(m, C, p)
	a = m.M
K:
	m.G0 = p + 48
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	if 1 < uint64(cq+-1) {
		goto a2
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3624))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) == 1 {
		goto L
	}
	goto g
aU:
	if cg == 0 {
		goto f
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iY
	fL = Fn10003(m, b+696)
	a = m.M
	if fL == 0 {
		goto f
	}
	goto I
h:
	aJ = ch<<43 | base.I64_extend_i32_u(bj) | -2251799813685248
	goto J
aV:
	if base.F64_ge(K, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto h
	}
a3:
	i5 = Fn9997(m, K)
	a = m.M
	aJ = i5
	goto J
aW:
	ck = 9221120237041090560
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bo)
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	oP = *(*float64)(unsafe.Add(a, uint32(aa)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+base.I32_trunc_sat_f64_u(oP))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(fX)>>4) & 1)
	goto K
a1:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto K
L:
	Fn9120(m, b+3968, 8)
	a = m.M
	jr = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = js
	Fn10157(m, b+3952, b+488, 376, 3375168)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jw
	Fn9306(m, b+6320, b+472, b+456)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto i
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto a4
	}
	ct = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(ct) {
		goto a5
	}
	cu = ct
a6:
	aK = cu
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	Fn9895(m, b+3936, b+440, b+424, b+408, 1, b+3616)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 4607182418800017408
	if base.I32_wrap_i64(an) != 72 {
		goto a7
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d+bh)+12))
	if f2 == 0 {
		goto a8
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jB
	Fn10157(m, b+3904, b+280, 262536, 3375240)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jN
	Fn9924(m, b+6320, b+264, b+248, b+232, b+216, b+200, b+184)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
N:
	Y = base.F64_add(e, float64(1))
	goto e
a2:
	if cq == 0 {
		goto g
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jq
	fY = Fn10003(m, b+504)
	a = m.M
	if fY == 0 {
		goto g
	}
	goto L
i:
	aK = cr<<43 | base.I64_extend_i32_u(bn) | -2251799813685248
	goto M
a4:
	if base.F64_ge(L, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto i
	}
a9:
	jx = Fn9997(m, L)
	a = m.M
	aK = jx
	goto M
a5:
	cu = 9221120237041090560
	goto a6
a7:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j9
	Fn10157(m, b+3776, b+392, 262536, 6204120)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kl
	Fn9924(m, b+6320, b+376, b+360, b+344, b+328, b+312, b+296)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto N
a8:
	aC = 72
	D = Fn10049(m, fe, aC)
	a = m.M
	ab = d + D
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	bq = 16
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D + bq
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	jO = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jP
	Fn10109(m, D, ac, b+168)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	br = 1
	Fn10109(m, D, br, b+152)
	a = m.M
	bs = 2
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	x = Fn10049(m, fd, aC)
	a = m.M
	ad = d + x
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = x + bq
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jT
	Fn10109(m, x, ac, b+136)
	a = m.M
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jV
	Fn10109(m, x, br, b+120)
	a = m.M
	jW = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jX
	Fn10109(m, x, bs, b+104)
	a = m.M
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jZ
	Fn10109(m, x, 3, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(D)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j7
	Fn8740(m, b+6320, b+aC, b+56, b+40, b+24, b+8)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto N
A:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = aL
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = kq
	if aL == 0 {
		goto O
	}
	if aL != 7 {
		goto ba
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.I32_trunc_sat_f64_u(oQ) == 0 {
		goto O
	}
ba:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ks
	Fn10157(m, b+6320, b+2776, 128032, 3375312)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cy
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ku
	Fn10157(m, b+6320, b+2760, 128016, 3375384)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = A
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kx
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	Fn10157(m, b+6320, b+2744, 3152, 3375456)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aM
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = bb
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kz
	Fn10157(m, b+6320, b+2728, 128040, 3375528)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cA
	if A != 1 {
		goto bb
	}
	ae = 1
	ax = base.F64_add(aw, float64(1))
bc:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kD
	Fn10157(m, b+6320, b+2680, 128016, 3375600)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = cF
	cG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cG
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cE
	Fn5576(m, b+3824, l1, b+2664, b+2648)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cI
	if base.I32_wrap_i64(A) == 4 {
		goto bd
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cJ&4294967295 != 4 {
		goto be
	}
bd:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kH
	Fn9070(m, b+6320, 1, b+2600, b+2584)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = kJ
bf:
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gr != 195 {
		goto d
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if kO != 1 {
		goto d
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if base.F64_ge(bc, float64(0)) == 0 {
		goto d
	}
	oU = *(*float64)(unsafe.Add(a, uint32(l3)))
	bu = d + base.I32_trunc_sat_f64_u(oU)
	gs = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(bc, base.F64_convert_i32_s(gs)) == 0 {
		goto d
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(bc))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 1
	eN = base.F64_convert_i32_u(gt)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = eN
	eP = eN
bg:
	if base.F64_eq(eP, float64(96)) != 0 {
		goto P
	}
Q:
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ln
	oZ = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = oZ
	cX = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cX
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cY
	Fn5581(m, b+6320, l1, b+2536)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lp
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	Fn10157(m, b+6320, b+2520, 128016, 3375816)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = cZ
	eT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = eT
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ls
	bA = 6
	Fn9120(m, b+6320, bA)
	a = m.M
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lu
	O = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	bB = base.I32_trunc_sat_f64_u(O)
	j = d + bB
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4683344489744433152
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(lq)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = o0
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = aw
	gM = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(gM)
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = ax
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = eT
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(cZ)
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(j)+64)) = o1
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(lv)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bA)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	if bC != 0 {
		goto bh
	}
	gN = Fn10115(m, 293056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = base.F64_convert_i32_u(gN)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c0
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ly
	Fn9394(m, b+6320, b+2504, 2220792, b+2488)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
bi:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lA
	F = b + 3448
	ag = b + 2472
	gP = m.G0
	r = gP - 48
	m.G0 = r
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bD == 6 {
		goto bj
	}
	if bD != 33 {
		goto bk
	}
	lB = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = lC
	Fn8721(m, r+32, r+16)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = lE
	Fn8779(m, F, r)
	a = m.M
R:
	m.G0 = r + 48
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	if 1 < uint64(c1+-1) {
		goto bl
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3448))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto S
	}
T:
	Fn10017(m, 42, 243456)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if cx == 0 {
		goto B
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kp
	ge = Fn10003(m, b+2792)
	a = m.M
	if ge == 0 {
		goto B
	}
	goto A
U:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = da
	if J != 1 {
		goto bm
	}
	if base.F64_eq(av, float64(24)) != 0 {
		goto V
	}
bn:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if base.I32_wrap_i64(aU) != 4 {
		goto bo
	}
	dy = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dy
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dz
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dz
	Fn9070(m, b+6320, 1, b+2136, b+2120)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dA
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = mw
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	az = pb
	ar = dA
bp:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mA
	Fn10157(m, b+6320, b+2104, 128040, 3376176)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aV
	dC = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aV
	Fn5576(m, b+6320, l1, b+2088, b+2072)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.I32_wrap_i64(aM) != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto W
	}
	dI = 7
	e3 = float64(0)
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a7
	mE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = mE
	pe = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = pe
	dJ = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dJ
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dK
	Fn5581(m, b+6320, l1, b+2008)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = az
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mG
	pf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	pg = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	Fn10157(m, b+6320, b+1992, 128040, 3376248)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bL = 6
	Fn9120(m, b+6320, bL)
	a = m.M
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = mK
	Q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	bM = base.I32_trunc_sat_f64_u(Q)
	l = d + bM
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(mH)
	hn = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hn)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(mI)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4687719721389260800
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = pf
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = az
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = pg
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = e2
	*(*float64)(unsafe.Add(a, uint32(l)+64)) = ph
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bL)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	if bN != 0 {
		goto br
	}
	ho = Fn10115(m, 293184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3224)) = base.F64_convert_i32_u(ho)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dL
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mN
	Fn9394(m, b+6320, b+1976, 2220936, b+1960)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
bs:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mP
	H = b + 3208
	ai = b + 1944
	hq = m.G0
	t = hq - 48
	m.G0 = t
	bO = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bO == 6 {
		goto bt
	}
	if bO != 33 {
		goto bu
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = mR
	Fn8721(m, t+32, t+16)
	a = m.M
	mS = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t))) = mT
	Fn8779(m, H, t)
	a = m.M
X:
	m.G0 = t + 48
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	if 1 < uint64(dM+-1) {
		goto bv
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+3208))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto Y
	}
Z:
	Fn10017(m, 42, 243456)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96968)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	cC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cC
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cD
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cD
	Fn9558(m, b+6320, b+2712, b+2696)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))))
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ae = gk
	ax = oR
	goto bc
be:
	if A == 1 {
		eM = aw
		goto bw
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kL
	Fn9067(m, b+6320, b+2632)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	eM = oS
bw:
	if cJ == 1 {
		bt = l4
		goto bx
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kN
	Fn9067(m, b+6304, b+2616)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	bt = b + 6304
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 1
	oT = *(*float64)(unsafe.Add(a, uint32(bt)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_sub(eM, oT)
	goto bf
P:
	kU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = kU
	oV = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = oV
	cK = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cL
	Fn5581(m, b+6320, l1, b+2344)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kW
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	Fn10157(m, b+6320, b+2328, 128016, 3375672)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = cM
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = eQ
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = kZ
	bv = 6
	Fn9120(m, b+6320, bv)
	a = m.M
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = k1
	N = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	bw = base.I32_trunc_sat_f64_u(N)
	i = d + bw
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4681425292198150144
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(kX)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = oW
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = aw
	gx = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(gx)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ax
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = eQ
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(cM)
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = oX
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(k2)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bv)
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	if bx != 0 {
		goto by
	}
	gy = Fn10115(m, 292992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(gy)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cN
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k5
	Fn9394(m, b+6320, b+2312, 2220720, b+2296)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
bz:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k7
	E = b + 3504
	af = b + 2280
	gA = m.G0
	q = gA - 48
	m.G0 = q
	by = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if by == 6 {
		goto bA
	}
	if by != 33 {
		goto bB
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = k9
	Fn8721(m, q+32, q+16)
	a = m.M
	la = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = lb
	Fn8779(m, E, q)
	a = m.M
aa:
	m.G0 = q + 48
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(cO+-1) {
		goto bC
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto ab
	}
	goto j
bD:
	if base.I32_wrap_i64(aN) != 1 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(eO) != 96 {
		goto Q
	}
	goto P
d:
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kS
	Fn9869(m, b+6320, b+2568, b+2552)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aN
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = kT
	eO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if aN != 1 {
		goto bD
	}
	eP = eO
	goto bg
by:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bx)
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	oY = *(*float64)(unsafe.Add(a, uint32(af)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+base.I32_trunc_sat_f64_u(oY))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(int32(uint32(gD)>>4) & 1)
	goto aa
bB:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	goto aa
ab:
	bz = b + 6320
	Fn9120(m, bz, 8)
	a = m.M
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lh
	Fn10157(m, bz, b+2248, 376, 3375744)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cQ
	li = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cP
	Fn9306(m, b+6320, b+2232, b+2216)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	cS = cR + -1
	if 3 < uint64(cS) {
		goto k
	}
	switch base.I32_wrap_i64(cS) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bE
	}
	cT = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(cT) {
		goto bF
	}
	cU = cT
bG:
	aO = cU
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aO
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cW
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cW
	Fn9895(m, b+3808, b+2200, b+2184, b+2168, 1, b+3496)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto U
bC:
	if cO == 0 {
		goto j
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ld
	gE = Fn10003(m, b+2264)
	a = m.M
	if gE == 0 {
		goto j
	}
	goto ab
k:
	aO = cR<<43 | base.I64_extend_i32_u(bw) | -2251799813685248
	goto ac
bE:
	if base.F64_ge(N, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto k
	}
bH:
	lk = Fn9997(m, N)
	a = m.M
	aO = lk
	goto ac
bF:
	cU = 9221120237041090560
	goto bG
bh:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bC)
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	o2 = *(*float64)(unsafe.Add(a, uint32(ag)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(o2))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(int32(uint32(gS)>>4) & 1)
	goto R
bk:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto R
S:
	bE = b + 6320
	Fn9120(m, bE, 8)
	a = m.M
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lK
	Fn10157(m, bE, b+2440, 376, 3375888)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c3
	lL = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c2
	Fn9306(m, b+6320, b+2424, b+2408)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	c5 = c4 + -1
	if 3 < uint64(c5) {
		goto l
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bI
	}
	c6 = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(c6) {
		goto bJ
	}
	c7 = c6
bK:
	aP = c7
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aP
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c9
	lO = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c9
	Fn9895(m, b+6320, b+2392, b+2376, b+2360, 1, b+3440)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lR
	goto U
bl:
	if c1 == 0 {
		goto T
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lG
	gT = Fn10003(m, b+2456)
	a = m.M
	if gT == 0 {
		goto T
	}
	goto S
l:
	aP = c4<<43 | base.I64_extend_i32_u(bB) | -2251799813685248
	goto ad
bI:
	if base.F64_ge(O, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto l
	}
bL:
	lN = Fn9997(m, O)
	a = m.M
	aP = lN
	goto ad
bJ:
	c7 = 9221120237041090560
	goto bK
ae:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = at
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = m7
	if at == 0 {
		goto af
	}
	pj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	bQ = base.I32_trunc_sat_f64_u(pj)
	if at != 7 {
		goto bM
	}
	if bQ == 0 {
		goto af
	}
bM:
	m8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aZ
	pk = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = m8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = pk
	dX = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aZ
	Fn5581(m, b+6320, l1, b+1480)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bd
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = na
	pl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bR = 6
	Fn9120(m, b+6320, bR)
	a = m.M
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nd
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	bS = base.I32_trunc_sat_f64_u(R)
	n = d + bS
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e7
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(nb)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = pl
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = ax
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = e6
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(dV)
	pm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = pm
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(ne)
	*(*uint8)(unsafe.Add(a, uint32(n)+21)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(n)+64)) = bd
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bR)
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	if bT != 0 {
		goto bN
	}
	hz = Fn10115(m, 293248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(hz)
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dY
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nh
	Fn9394(m, b+6320, b+1464, 2221008, b+1448)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
bO:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nj
	I = b + 3152
	aj = b + 1432
	hB = m.G0
	u = hB - 48
	m.G0 = u
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if bU == 6 {
		goto bP
	}
	if bU != 33 {
		goto bQ
	}
	nk = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = nl
	Fn8721(m, u+32, u+16)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u))) = nn
	Fn8779(m, I, u)
	a = m.M
ag:
	m.G0 = u + 48
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(dZ+-1) {
		goto bR
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto ah
	}
ai:
	Fn10017(m, 42, 243456)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if base.I32_wrap_i64(aQ) != 4 {
		goto bS
	}
	db = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = db
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dc
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dc
	Fn9070(m, b+6320, 1, b+1800, b+1784)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dd
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = lU
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	ay = o3
	ap = dd
bT:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lY
	Fn10157(m, b+6320, b+1768, 128040, 3375960)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aR
	df = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = df
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aR
	Fn5576(m, b+6320, l1, b+1752, b+1736)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.I32_wrap_i64(aM) != 7 {
		goto aj
	}
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto aj
	}
	dl = 7
	eY = float64(0)
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = a7
	l7 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l7
	o6 = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = o6
	dm = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dm
	dn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dn
	Fn5581(m, b+6320, l1, b+1672)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ay
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l9
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	Fn10157(m, b+6320, b+1656, 128040, 3376032)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bG = 6
	Fn9120(m, b+4128, bG)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	bH = base.I32_trunc_sat_f64_u(P)
	k = d + bH
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ma)
	g4 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(g4)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(mb)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4681425292198150144
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = o7
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = ay
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = o8
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = eX
	*(*float64)(unsafe.Add(a, uint32(k)+64)) = o9
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bG)
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	if bI != 0 {
		goto bV
	}
	g5 = Fn10115(m, 293120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(g5)
	do = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = me
	Fn9394(m, b+6320, b+1640, 2220864, b+1624)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
bW:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mg
	G = b + 3328
	ah = b + 1608
	g7 = m.G0
	s = g7 - 48
	m.G0 = s
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bJ == 6 {
		goto bX
	}
	if bJ != 33 {
		goto bY
	}
	mh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = mi
	Fn8721(m, s+32, s+16)
	a = m.M
	mj = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = mk
	Fn8779(m, G, s)
	a = m.M
ak:
	m.G0 = s + 48
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(dp+-1) {
		goto bZ
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto al
	}
am:
	Fn10017(m, 42, 243456)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if base.I32_trunc_sat_f64_u(av) != 24 {
		goto bn
	}
	goto V
bS:
	if aQ == 1 {
		bF = b + 3840
		goto b0
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lW
	Fn9067(m, b+6320, b+1816)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bF = b + 6320
b0:
	de = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = de
	o4 = *(*float64)(unsafe.Add(a, uint32(bF)))
	eW = base.F64_add(o4, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = eW
	ay = eW
	ap = de
	goto bT
aj:
	di = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = di
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aq
	dj = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aq
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aq
	Fn9874(m, b+6320, b+1720, b+1704, b+1688)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dk
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l6
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	dl = dk
	eY = o5
	goto bU
bV:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bI)
	goto bW
bX:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	pa = *(*float64)(unsafe.Add(a, uint32(ah)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(pa))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(int32(uint32(ha)>>4) & 1)
	goto ak
bY:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto ak
al:
	Fn9120(m, b+4112, 8)
	a = m.M
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mo
	Fn10157(m, b+6320, b+1576, 376, 3376104)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dr
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dq
	Fn9306(m, b+6320, b+1560, b+1544)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	dt = ds + -1
	if 3 < uint64(dt) {
		goto m
	}
	switch base.I32_wrap_i64(dt) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto b1
	}
	du = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(du) {
		goto b2
	}
	dv = du
b3:
	aT = dv
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aT
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dx
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dx
	Fn9895(m, b+3792, b+1528, b+1512, b+1496, 1, b+3320)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	e6 = ay
	dV = ap
	aY = dh
	dW = dl
	e7 = eY
	bd = eX
	goto ae
bZ:
	if dp == 0 {
		goto am
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mm
	hb = Fn10003(m, b+1592)
	a = m.M
	if hb == 0 {
		goto am
	}
	goto al
m:
	aT = ds<<43 | base.I64_extend_i32_u(bH) | -2251799813685248
	goto an
b1:
	if base.F64_ge(P, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto m
	}
b4:
	mr = Fn9997(m, P)
	a = m.M
	aT = mr
	goto an
b2:
	dv = 9221120237041090560
	goto b3
bo:
	if aU == 1 {
		bK = b + 3840
		goto b5
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = my
	Fn9067(m, b+6320, b+2152)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	bK = b + 6320
b5:
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dB
	pc = *(*float64)(unsafe.Add(a, uint32(bK)))
	e1 = base.F64_add(pc, float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = e1
	az = e1
	ar = dB
	goto bp
W:
	dF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dF
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = as
	dG = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = as
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = as
	Fn9874(m, b+6320, b+2056, b+2040, b+2024)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dH
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = mD
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	dI = dH
	e3 = pd
	goto bq
br:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bN)
	goto bs
bt:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	hr = *(*int32)(unsafe.Add(a, _consts[1]))
	pi = *(*float64)(unsafe.Add(a, uint32(ai)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+base.I32_trunc_sat_f64_u(pi))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(int32(uint32(ht)>>4) & 1)
	goto X
bu:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	goto X
Y:
	bP = b + 6320
	Fn9120(m, bP, 8)
	a = m.M
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = mZ
	Fn10157(m, bP, b+1912, 376, 3376320)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dO
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dN
	Fn9306(m, b+6320, b+1896, b+1880)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	dQ = dP + -1
	if 3 < uint64(dQ) {
		goto n
	}
	switch base.I32_wrap_i64(dQ) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto b6
	}
	dR = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(dR) {
		goto b7
	}
	dS = dR
b8:
	aX = dS
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aX
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dU
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dU
	Fn9895(m, b+6320, b+1864, b+1848, b+1832, 1, b+3200)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = m6
	e6 = az
	dV = ar
	aY = dE
	dW = dI
	e7 = e3
	bd = e2
	goto ae
bv:
	if dM == 0 {
		goto Z
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = mV
	hu = Fn10003(m, b+1928)
	a = m.M
	if hu == 0 {
		goto Z
	}
	goto Y
n:
	aX = dP<<43 | base.I64_extend_i32_u(bM) | -2251799813685248
	goto ao
b6:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto n
	}
b9:
	m2 = Fn9997(m, Q)
	a = m.M
	aX = m2
	goto ao
b7:
	dS = 9221120237041090560
	goto b8
af:
	Fn10017(m, 42, 97192)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bT)
	goto bO
bP:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	pn = *(*float64)(unsafe.Add(a, uint32(aj)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+base.I32_trunc_sat_f64_u(pn))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(int32(uint32(hE)>>4) & 1)
	goto ag
bQ:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	goto ag
ah:
	bV = b + 6320
	Fn9120(m, bV, 8)
	a = m.M
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nt
	Fn10157(m, bV, b+1400, 376, 3376392)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d1
	nu = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d0
	Fn9306(m, b+6320, b+1384, b+1368)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	d3 = d2 + -1
	if 3 < uint64(d3) {
		goto o
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto ca
	}
	d4 = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(d4) {
		goto cb
	}
	d5 = d4
cc:
	a0 = d5
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a0
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d7
	nx = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d7
	Fn9895(m, b+6320, b+1352, b+1336, b+1320, 1, b+3144)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4607182418800017408
	if base.I32_wrap_i64(at) != 72 {
		goto cd
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(d+bQ)+12))
	if hJ == 0 {
		goto ce
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nC
	Fn10157(m, b+6320, b+1240, 262536, 3376464)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = nD
	po = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = po
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 4607182418800017408
	d9 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(d9) {
		goto cf
	}
	ea = d9
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ea
	S = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	ec = eb + -1
	if 3 < uint64(ec) {
		goto p
	}
	switch base.I32_wrap_i64(ec) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto ch
	}
	ed = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(ed) {
		goto ci
	}
	ee = ed
cj:
	a1 = ee
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a1
	T = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	eg = ef + -1
	if 3 < uint64(eg) {
		goto q
	}
	switch base.I32_wrap_i64(eg) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ck
	}
	eh = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(eh) {
		goto cl
	}
	ei = eh
cm:
	a2 = ei
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a2
	U = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	ek = ej + -1
	if 3 < uint64(ek) {
		goto r
	}
	switch base.I32_wrap_i64(ek) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cn
	}
	el = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(el) {
		goto co
	}
	em = el
cp:
	a3 = em
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = a3
	nH = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nM
	Fn9895(m, b+6320, b+1224, b+1208, b+1192, 5, b+3088)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
cq:
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ob
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = pp
cr:
	Y = base.F64_add(e, float64(2))
	goto e
bR:
	if dZ == 0 {
		goto ai
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = np
	hF = Fn10003(m, b+1416)
	a = m.M
	if hF == 0 {
		goto ai
	}
	goto ah
o:
	a0 = d2<<43 | base.I64_extend_i32_u(bS) | -2251799813685248
	goto ap
ca:
	if base.F64_ge(R, float64(0)) == 0 {
		goto cs
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto o
	}
cs:
	nw = Fn9997(m, R)
	a = m.M
	a0 = nw
	goto ap
cb:
	d5 = 9221120237041090560
	goto cc
cd:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = od
	Fn10157(m, b+6320, b+1304, 262536, 6204192)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = of
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4607182418800017408
	eo = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(eo) {
		goto ct
	}
	ep = eo
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ep
	V = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	er = eq + -1
	if 3 < uint64(er) {
		goto s
	}
	switch base.I32_wrap_i64(er) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cv
	}
	es = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(es) {
		goto cw
	}
	et = es
cx:
	a4 = et
at:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a4
	W = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	ev = eu + -1
	if 3 < uint64(ev) {
		goto t
	}
	switch base.I32_wrap_i64(ev) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cy
	}
	ew = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(ew) {
		goto cz
	}
	ex = ew
cA:
	a5 = ex
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a5
	X = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	ez = ey + -1
	if 3 < uint64(ez) {
		goto u
	}
	switch base.I32_wrap_i64(ez) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cB
	}
	eA = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(eA) {
		goto cC
	}
	eB = eA
cD:
	a6 = eB
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a6
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oo
	Fn9895(m, b+4016, b+1288, b+1272, b+1256, 5, b+3000)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto cr
ce:
	bW = 72
	z = Fn10049(m, fg, bW)
	a = m.M
	ak = d + z
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 3
	bX = 16
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = z + bX
	al = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nO
	Fn10109(m, z, al, b+1176)
	a = m.M
	nP = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nQ
	bY = 1
	Fn10109(m, z, bY, b+1160)
	a = m.M
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nS
	bZ = 2
	Fn10109(m, z, bZ, b+1144)
	a = m.M
	b0 = 3
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	v = Fn10049(m, ff, bW)
	a = m.M
	am = d + v
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v + bX
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nU
	Fn10109(m, v, al, b+1128)
	a = m.M
	nV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nW
	Fn10109(m, v, bY, b+1112)
	a = m.M
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nY
	Fn10109(m, v, bZ, b+1096)
	a = m.M
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n0
	Fn10109(m, v, b0, b+1080)
	a = m.M
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n2
	Fn10109(m, v, 4, b+1064)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(z)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = au
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oa
	Fn8740(m, b+6320, b+1048, b+1032, b+1016, b+1000, b+984)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto cq
cf:
	ea = 9221120237041090560
	goto cg
p:
	a1 = eb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto aq
ch:
	if base.F64_ge(S, float64(0)) == 0 {
		goto cE
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto p
	}
cE:
	nE = Fn9997(m, S)
	a = m.M
	a1 = nE
	goto aq
ci:
	ee = 9221120237041090560
	goto cj
q:
	a2 = ef<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto ar
ck:
	if base.F64_ge(T, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto q
	}
cF:
	nF = Fn9997(m, T)
	a = m.M
	a2 = nF
	goto ar
cl:
	ei = 9221120237041090560
	goto cm
r:
	a3 = ej<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto as
cn:
	if base.F64_ge(U, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto r
	}
cG:
	nG = Fn9997(m, U)
	a = m.M
	a3 = nG
	goto as
co:
	em = 9221120237041090560
	goto cp
ct:
	ep = 9221120237041090560
	goto cu
s:
	a4 = eq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto at
cv:
	if base.F64_ge(V, float64(0)) == 0 {
		goto cH
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto s
	}
cH:
	og = Fn9997(m, V)
	a = m.M
	a4 = og
	goto at
cw:
	et = 9221120237041090560
	goto cx
t:
	a5 = eu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto au
cy:
	if base.F64_ge(W, float64(0)) == 0 {
		goto cI
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto t
	}
cI:
	oh = Fn9997(m, W)
	a = m.M
	a5 = oh
	goto au
cz:
	ex = 9221120237041090560
	goto cA
u:
	a6 = ey<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto av
cB:
	if base.F64_ge(X, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto u
	}
cJ:
	oi = Fn9997(m, X)
	a = m.M
	a6 = oi
	goto av
cC:
	eB = 9221120237041090560
	goto cD
}
