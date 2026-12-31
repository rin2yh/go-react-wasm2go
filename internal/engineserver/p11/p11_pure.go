package p11

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p10"
	"math"
	"unsafe"
)

func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ee, b, ef, eg, eh, ei, ej, ek, el, em, en, a2, eo, c, l, ep int32
	var eq, er, es, et, eu, ev, ew, am, ex, ey, ez, E, a3, eA, eB, eC int32
	var eD, eE, a4, a5, a6, an, F, eF, eG, eH, z, G, a7, eI, a8, eJ int32
	var ao, a9, ba, eK, eL, bb, eM, eN, eO, eP, bc, bd, be, ap, H, eQ int32
	var eR, eS, I, J, eT, eU, eV, eW, eX, eY, bf, bg, bh, aq, K, eZ int32
	var e0, e1, A, L, bi, e2, bj, e3, ar, bk, bl, e4, e5, bm, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, as, fh, fi, fj, N, fk, fl int32
	var fm, bn, bo, bp, at, O, fn, fo, fp, P, Q, fq, fr, fs, y, n int32
	var ft, fu, fv, fw, fx, au, fy, fz, bq, o, br, av, fA, fB, fC, fD int32
	var fE, fF, fG, fH, bs, p, bt, aw, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, bu, bv, ax, R, fY, fZ, f0, B int32
	var S, bw, f1, bx, f2, ay, by, bz, f3, f4, bA, f5, f6, f7, f8, f9 int32
	var bB, bC, az, T, ga, gb, gc, C, U, bD, gd, bE, ge, aA, bF, bG int32
	var gf, gg, bH, gh, gi, gj, gk, bI, bJ, aB, V, gl, gm, gn, W, X int32
	var gp, gq, gr, gs, bK, bL, bM, aC, Y, gt, gu, gv, Z, aa, gw, gx int32
	var gy, ab, q, gz, gA, gB, gC, gD, gE, gF, gG, bN, r, bO, aD, gH int32
	var gI, gJ, gK, gL, gM, bP, s, bQ, aE, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, bR, bS, aF, ac, gX, gY, gZ, D, ad, bT, g0, bU, g1 int32
	var aG, bV, bW, g2, g3, bX, g4, g5, g6, g7, g8, g9, bY, bZ, aH, ae int32
	var ha, hb, hc, af, ag, hd, he, hf, b0, hg, hh, hi, b1, hj, hk, hl int32
	var hm int32
	var d, hn, ho, hp, hq, hr, hs, ht, hu, b2, b3, hv, hw, hx, hy, hz int64
	var hA, b4, b5, b6, hB, hC, hD, hE, hF, b7, b8, hG, hH, b9, ca, hI int64
	var hJ, cb, cc, hK, hL, hM, hN, cd, hO, hP, aI, t, hQ, hR, hS, hT int64
	var hU, hV, ce, hW, hX, hY, hZ, h0, h1, h2, cf, h3, h4, h5, cg, ch int64
	var ci, cj, ck, ah, cl, cm, h6, h7, h8, h9, ia, ib, ic, id, aJ, aK int64
	var cn, co, ie, ig, cp, ih, ii, ij, ik, il, im, in, io, cq, cr, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, cs, ct, cu, cv, cw int64
	var ai, cx, cy, iB, iC, iD, iE, iF, iG, iH, cz, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, cA, cB, cC, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, cD, jd, je int64
	var jf, jg, cE, jh, ji, aL, jj, jk, jl, jm, aM, aN, cF, cG, jn, jo int64
	var jp, jq, cH, jr, js, jt, ju, jv, jw, jx, jy, jz, cI, cJ, cK, jA int64
	var jB, jC, jD, jE, cL, jF, jG, jH, jI, jJ, jK, jL, jM, jN, u, jO int64
	var aO, cM, jP, jQ, aP, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int64
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, v, kf, kg int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int64
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, cN, cO, kG, kH, kI, kJ, kK int64
	var kL, kM, kN, kO, kP, cP, cQ, cR, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, cS, cT, kZ, k0, k1, k2, cU, cV, k3, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, le, lf, lg, cW, cX, cY, cZ, c0, aj, c1, c2, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, c3, c4, lv int64
	var lw, lx, ly, c5, c6, lz, c7, lA, lB, lC, lD, lE, lF, lG, c8, c9 int64
	var da, db, dc, ak, dd, de, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, aQ, aR, df, dg, lS, lT, lU, lV, dh, lW, lX, lY, lZ, l5, l6 int64
	var l7, l8, l9, ma, mb, mc, md, aS, aT, di, dj, me, mf, dk, mg, mh int64
	var mi, mj, mk, ml, mm, dl, dm, dn, mn, mo, mp, do, mq, mr, ms, mt int64
	var aU, mu, mv, mw, mx, my, mz, mA, mB, dp, dq, w, mC, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, x, mU int64
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dr, ds, nl, nm, nn, no int64
	var dt, du, np, dv, nq, nr, ns, nt, nu, nv, nw, dw, dx, dy, dz, dA int64
	var al, dB, dC, nx, ny, nz, nA, nB, dD, dE, nC, dF, nD, nE, nF, nG int64
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, aV int64
	var aW, dG, dH, nW, nX, dI, nY, nZ, n0, n1, n2, n3, n4, dJ, dK, dL int64
	var n5, n6, n7, dM, n8, dN, dO, n9, oa, ob, oc, dP, dQ, dR, dS, dT int64
	var od, dU, oe, dV, dW, of, og, dX, dY, dZ, d0, d1, oh, oi, oj, d2 int64
	var d3, ok, ol, d4, d5, d6, d7, aX, aY, om, on, oo, g, op, oq, or float64
	var h, os, ot, ou, ov, ow, ox, d8, d9, ea, eb, aZ, oy, oz, f, oA float64
	var oB, oC, oD, oE, ec, oF, a0, oG, oH, oI, oJ, i, oK, j, oL, oM float64
	var ed, oN, oO, e, oP, oQ, a1, oR, oS, oT, oU, k, oV, oW, oX, oY float64
	var oZ float64
	_, _, _, _ = ft, fu, gz, gA
	ee = m.G0
	b = ee - 5728
	m.G0 = b
	if 33030144 <= uint32(b+3648) {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ef-(b+3648)) < 131073 {
		goto v
	}
	Fn390(m, b+3648)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
v:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d
	hn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ho
	Fn1867(m, b+3632, b+2896, 82560, 1090920)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	switch ei + -11 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hu
	Fn1867(m, b+5712, b+2848, 80968, 1090992)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d3
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b2
	if b2 != b3 {
		goto ac
	}
	a2 = base.F64_gt(d3, float64(0))
ad:
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hA
	Fn1867(m, b+5712, b+2800, 82560, 1091064)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b5
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	l = c + l1
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+576)))
	ok = *(*float64)(unsafe.Add(a, uint32(l)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b6
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hD
	Fn1180(m, b+5712, b+2784, b+2768, b+2752)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hF
	Fn1867(m, b+5712, b+2736, 82560, 1091424)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b7
	Fn1181(m, b+5712, b+2720)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hH
	Fn1867(m, b+5712, b+2704, 82592, 1091496)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = b9
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hJ
	Fn1867(m, b+5712, b+2688, 82608, 1091568)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cb
	if a2 == 0 {
		goto h
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if eu != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	ol = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ev = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ol))))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(ev)
af:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(cd+-1) {
		goto ag
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto h
	}
b:
	hm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hm == 0 {
		goto ah
	}
	oi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oj
ai:
	m.G0 = b + 5728
	return
a:
	return
aa:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hs
	Fn963(m, b+5712, b+2880)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto w
ab:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hq
	Fn913(m, b+5712, b+2864)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto w
ac:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hy
	em = Fn1862(m, b+2832, b+2816)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a2 = base.B2i32(em == -1)
	goto ad
h:
	aY = base.F64_convert_i32_u(l1)
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if t != 72 {
		goto aj
	}
	om = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = c + base.I32_trunc_sat_f64_u(om)
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if eA == 0 {
		goto ak
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	Fn1867(m, b+3568, b+2416, 68168, 1091640)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = aY
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = hV
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l)+480)))
	on = *(*float64)(unsafe.Add(a, uint32(l)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ce
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hW
	Fn1867(m, b+3504, b+2400, 82624, 1091712)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hZ
	Fn1159(m, b+5712, b+2384, b+2368, b+2352)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
al:
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h9
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = op
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if eN == 0 {
		goto am
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = id
	Fn1867(m, b+5712, b+2272, 68168, 1091856)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aJ
	cn = 4680415940523851776
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aJ
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ie
	Fn1159(m, b+5712, b+2256, b+2240, b+2224)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
an:
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ik
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = oq
	or = *(*float64)(unsafe.Add(a, uint32(l3)))
	eU = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(or))+12))
	if eU == 0 {
		goto ao
	}
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = io
	Fn1867(m, b+5712, b+2176, 68168, 1091928)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cq
	ip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iq
	Fn1867(m, b+3536, b+2160, 71312, 1092000)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = it
	Fn1159(m, b+5712, b+2144, b+2128, b+2112)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
ap:
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iE
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = os
aq:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3592)))
	if cD != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	ox = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ff = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ox))))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(ff)
as:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(cE+-1) {
		goto at
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto x
	}
y:
	if t != 72 {
		goto z
	}
A:
	oN = *(*float64)(unsafe.Add(a, uint32(l3)))
	gq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oN))+12))
	if gq == 0 {
		goto au
	}
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = md
	Fn1867(m, b+5712, b+880, 68168, 1092432)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aS
	di = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = me
	Fn1159(m, b+5712, b+864, b+848, b+832)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
B:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	q = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	gz = base.B2i32(q != 72)
	gA = base.B2i32(q&-129 != 67)
	e = float64(0)
av:
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	do = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = do
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mq
	if q != 72 {
		goto aw
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	gB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oP))))
	aU = 1
	a1 = base.F64_convert_i32_u(gB)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aU
	if aU != 1 {
		goto ay
	}
	if base.F64_lt(e, a1) != 0 {
		goto C
	}
az:
	if t != 72 {
		goto aA
	}
	oW = *(*float64)(unsafe.Add(a, uint32(l3)))
	g7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oW))+12))
	if g7 == 0 {
		goto aB
	}
	nS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nV
	Fn1867(m, b+5712, b+672, 68168, 1092576)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aV
	dG = 4680419788814548992
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aV
	nW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nW
	Fn1159(m, b+5712, b+656, b+640, b+624)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
D:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dM
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = n8
	b0 = base.I32_wrap_i64(dM)
	if b0 == 72 {
		goto aC
	}
	if b0 == 0 {
		goto aD
	}
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dN
	dO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dO
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dO
	Fn529(m, b+5712, b+528, 304, b+512, 1092648, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = oc
aE:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dU
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = oe
	b1 = base.I32_wrap_i64(dU)
	if b1 == 72 {
		goto aF
	}
	if b1 == 0 {
		goto aG
	}
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dW
	of = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	Fn529(m, b+5712, b+448, 304, b+432, 1092720, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b
ae:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hL
	Fn1167(m, b+5712, b+2672)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hN
	goto af
ag:
	if cd == 0 {
		goto b
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hP
	am = b + 2656
	aI = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aI != 1 {
		goto aH
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(am)))
	d7 = float64(0)
	E = base.F64_gt(d6, d7) | base.F64_lt(d6, d7)
i:
	if E == 0 {
		goto b
	}
	goto h
aH:
	aX = *(*float64)(unsafe.Add(a, uint32(am)))
	if aI&-129 == 67 {
		ex = 0
		ey = *(*int32)(unsafe.Add(a, _consts[5]))
		ez = *(*int32)(unsafe.Add(a, uint32(ey+base.I32_trunc_sat_f64_u(aX))))
		E = base.B2i32(ez != ex)
		goto i
	}
	if aI == 4 {
		E = base.F64_ne(aX, float64(0))
		goto i
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aX) != 0)
	goto i
aj:
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iG
	Fn1867(m, b+5712, b+2640, 68168, 1257960)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	ou = *(*float64)(unsafe.Add(a, uint32(l)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ou
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iH
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ot
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(l)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cz
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iI
	Fn1867(m, b+3424, b+2624, 82624, 1258032)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iL
	Fn1159(m, b+5712, b+2608, b+2592, b+2576)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iS
	Fn1867(m, b+5712, b+2560, 68168, 1258104)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ov = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ov
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cB
	cC = 4680415940523851776
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cA
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iU
	Fn1159(m, b+5712, b+2544, b+2528, b+2512)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i1
	Fn1867(m, b+5712, b+2496, 68168, 1258176)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = i2
	ow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ow
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i4
	Fn1867(m, b+3456, b+2480, 71312, 1258248)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = i7
	Fn1159(m, b+5712, b+2464, b+2448, b+2432)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jc
	goto aq
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = aY
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(l)+480)))
	oo = *(*float64)(unsafe.Add(a, uint32(l)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cf
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h3
	Fn1867(m, b+3552, b+2336, 82624, 1091784)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	a5 = 72
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[7]))))
	an = a4 * 12
	F = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	eF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	if uint32(eF) <= uint32(F) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8]))) = F + a6
	eG = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(F)>>4)))) = uint8(a5)
	z = F
aJ:
	G = c + z
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h5
	a7 = b + 2320
	g = *(*float64)(unsafe.Add(a, uint32(a7)))
	cg = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto j
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aK
	}
	ci = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ci) {
		goto aL
	}
	cj = ci
aM:
	ah = cj
E:
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = eL + z
	*(*int32)(unsafe.Add(a, uint32(bb))) = 1
	if ah == 0 {
		goto aN
	}
	cl = ah
aO:
	*(*int64)(unsafe.Add(a, uint32(bb+eK)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(z)
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h6
	Fn804(m, b+5712, b+2304, b+2288)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto al
aI:
	eH = Fn1760(m, a6, a5)
	a = m.M
	z = eH
	goto aJ
j:
	ah = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto E
aK:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aP:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	ba = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aQ:
	ah = base.I64_extend_i32_u(ba) | -2212217395085312
	goto E
aL:
	cj = 9221120237041090560
	goto aM
F:
	eI = 0
	a8 = Fn1738(m, eI, 4)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = a8 + eJ
	ck = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(g, float64(0))
	if uint64(ck) < 4294967296 {
		goto aR
	}
	a9 = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a9
	ba = a8
	goto aQ
aR:
	a9 = 1
	goto aS
aN:
	cl = -2243003720663040
	goto aO
am:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bd = 72
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[7]))))
	ap = bc * 12
	H = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	if uint32(eQ) <= uint32(H) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8]))) = H + be
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(H)>>4)))) = uint8(bd)
	I = H
aU:
	J = c + I
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = -536561674272040
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(I)
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ih
	Fn804(m, b+5712, b+2208, b+2192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto an
aT:
	eS = Fn1760(m, be, bd)
	a = m.M
	I = eS
	goto aU
ao:
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iy
	Fn1867(m, b+3616, b+2096, 71312, 1092072)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bg = 72
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[7]))))
	aq = bf * 12
	K = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[9])))
	if uint32(eZ) <= uint32(K) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8]))) = K + bh
	e0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(K)>>4)))) = uint8(bg)
	A = K
aW:
	L = c + A
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iA
	bi = b + 2080
	h = *(*float64)(unsafe.Add(a, uint32(bi)))
	cs = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto k
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aX
	}
	cu = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cu) {
		goto aY
	}
	cv = cu
aZ:
	ai = cv
G:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = e5 + A
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if ai == 0 {
		goto a0
	}
	cx = ai
a1:
	*(*int64)(unsafe.Add(a, uint32(bm+e4)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(A)
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iB
	Fn804(m, b+5712, b+2064, b+2048)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto ap
aV:
	e1 = Fn1760(m, bh, bg)
	a = m.M
	A = e1
	goto aW
k:
	ai = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto G
aX:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
a2:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a3:
	ai = base.I64_extend_i32_u(bl) | -2212217395085312
	goto G
aY:
	cv = 9221120237041090560
	goto aZ
H:
	e2 = 0
	bj = Fn1738(m, e2, 4)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = bj + e3
	cw = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(h, float64(0))
	if uint64(cw) < 4294967296 {
		goto a4
	}
	bk = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bk
	bl = bj
	goto a3
a4:
	bk = 1
	goto a5
a0:
	cx = -2243003720663040
	goto a1
ar:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = je
	Fn1167(m, b+5712, b+2032)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jg
	goto as
z:
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mm
	Fn1867(m, b+5712, b+944, 68168, 1258608)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oO
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dm
	dn = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mo
	Fn1159(m, b+5712, b+928, b+912, b+896)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto B
x:
	if t != 72 {
		goto a6
	}
	oy = *(*float64)(unsafe.Add(a, uint32(l3)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oy))+12))
	if fk == 0 {
		goto a7
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jm
	Fn1867(m, b+5712, b+1936, 68168, 1092144)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aM
	cF = 4680417589791293440
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aM
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jn
	Fn1159(m, b+5712, b+1920, b+1904, b+1888)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jq
I:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	n = base.I32_wrap_i64(cD)
	ft = base.B2i32(n != 72)
	fu = base.B2i32(n&-129 != 67)
	f = float64(0)
a8:
	if n != 72 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	oA = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	fv = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oA))))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(fv)
	au = b + 3616
J:
	oB = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(f, base.F64_add(oB, float64(-1))) == 0 {
		goto ba
	}
	if t != 72 {
		goto bb
	}
	oC = *(*float64)(unsafe.Add(a, uint32(l3)))
	fy = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oC))+12))
	if fy == 0 {
		goto bc
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jL
	Fn1867(m, b+3520, b+1648, 68168, 1092216)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jN
	if n != 72 {
		goto bd
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto K
	}
	o = base.I32_trunc_sat_f64_u(f)
be:
	if 2147483646 < uint32(o) {
		goto L
	}
	if base.F64_ne(f, base.F64_convert_i32_u(o)) != 0 {
		goto L
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	br = base.I32_trunc_sat_f64_u(oD)
	av = c + br
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(fA) <= uint32(o) {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(fB) <= uint32(o) {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+fC+o<<3)))
	if u == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(u) {
		goto bf
	}
	aP = 1
	a0 = base.F64_reinterpret_i64(u)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = a0
l:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j9
	Fn1159(m, b+5712, b+1520, b+1504, b+1488)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ke
bg:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lN
	oL = *(*float64)(unsafe.Add(a, uint32(l3)))
	gi = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oL))+12))
	if gi == 0 {
		goto bh
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lR
	Fn1867(m, b+5712, b+1312, 68168, 1092288)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aQ
	df = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aQ
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lS
	Fn1159(m, b+5712, b+1296, b+1280, b+1264)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lV
bi:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = l7
bj:
	l8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = l9
	oM = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	ed = base.F64_add(oM, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = l8
	f = ed
	goto a8
at:
	if cE == 0 {
		goto y
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ji
	as = b + 2016
	aL = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if aL != 1 {
		goto bk
	}
	ea = *(*float64)(unsafe.Add(a, uint32(as)))
	eb = float64(0)
	N = base.F64_gt(ea, eb) | base.F64_lt(ea, eb)
m:
	if N == 0 {
		goto y
	}
	goto x
bk:
	aZ = *(*float64)(unsafe.Add(a, uint32(as)))
	if aL&-129 == 67 {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[5]))
		fj = *(*int32)(unsafe.Add(a, uint32(fi+base.I32_trunc_sat_f64_u(aZ))))
		N = base.B2i32(fj != fh)
		goto m
	}
	if aL == 4 {
		N = base.F64_ne(aZ, float64(0))
		goto m
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto m
a6:
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jz
	Fn1867(m, b+5712, b+2000, 68168, 1258320)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oz
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cJ
	cK = 4680417589791293440
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cI
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jB
	Fn1159(m, b+5712, b+1984, b+1968, b+1952)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto I
a7:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bo = 72
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[7]))))
	at = bn * 12
	O = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	fn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[9])))
	if uint32(fn) <= uint32(O) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8]))) = O + bp
	fo = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(fo+int32(uint32(O)>>4)))) = uint8(bo)
	P = O
bm:
	Q = c + P
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = -536561674272016
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(P)
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jr
	Fn804(m, b+5712, b+1872, b+1856)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jv
	goto I
bl:
	fp = Fn1760(m, bp, bo)
	a = m.M
	P = fp
	goto bm
a9:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jE
	Fn1167(m, b+5712, b+1840)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cL
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jF
	if cL == 1 {
		au = b + 3616
		goto J
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jH
	Fn489(m, b+5712, b+1824)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	au = b + 5712
	goto J
d:
	bB = 72
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	az = y * 12
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	if uint32(ga) <= uint32(T) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8]))) = T + bC
	gb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(T)>>4)))) = uint8(bB)
	C = T
bo:
	U = c + C
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lG
	bD = b + 1360
	j = *(*float64)(unsafe.Add(a, uint32(bD)))
	c8 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto n
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bp
	}
	da = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(da) {
		goto bq
	}
	db = da
br:
	ak = db
N:
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = gg + C
	*(*int32)(unsafe.Add(a, uint32(bH))) = 1
	if ak == 0 {
		goto bs
	}
	dd = ak
bt:
	*(*int64)(unsafe.Add(a, uint32(bH+gf)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	de = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = de
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(C)
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lH
	Fn804(m, b+5712, b+1344, b+1328)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lL
	goto bg
e:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c6
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lz
	if base.I32_wrap_i64(c6) != 0 {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(bt)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c7
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lA
	Fn1040(m, b+5712, b+1376, p)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lC
bu:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lE
	goto d
o:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c5
	goto e
ba:
	if t != 72 {
		goto bv
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	fT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oJ))+12))
	if fT == 0 {
		goto bw
	}
	kV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kY
	Fn1867(m, b+5712, b+1120, 68168, 1092360)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cS
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k2
	Fn1160(m, b+5712, b+1104, b+1088)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cV
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k5
	Fn1159(m, b+5712, b+1072, b+1056, b+1040)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = k8
	goto A
bb:
	kx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kA
	Fn1867(m, b+5712, b+1808, 68168, 1258392)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kB
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oH
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kF
	Fn1160(m, b+5712, b+1792, b+1776)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cO
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kI
	Fn1159(m, b+5712, b+1760, b+1744, b+1728)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kP
	Fn1867(m, b+5712, b+1712, 68168, 1258464)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	oI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cQ
	cR = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kR
	Fn1159(m, b+5712, b+1696, b+1680, b+1664)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kU
	goto bj
bc:
	if n != 72 {
		goto bx
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto O
	}
	p = base.I32_trunc_sat_f64_u(f)
by:
	if 2147483646 < uint32(p) {
		goto P
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto P
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	bt = base.I32_trunc_sat_f64_u(oG)
	aw = c + bt
	fI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(fI) <= uint32(p) {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(fJ) <= uint32(p) {
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+fK+p<<3)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	goto e
bd:
	if n&-129 != 67 {
		goto bA
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jY
	Fn584(m, b+5712, b+1600, b+1584)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = j0
	goto l
K:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bB
	}
	bq = 0
bC:
	o = bq
	goto be
bB:
	bq = -1
	goto bC
L:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jU
	Fn1160(m, b+3488, b+1568, b+1552)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto l
c:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(br)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cM
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jP
	Fn1040(m, b+5712, b+1536, o)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aP = jQ
	a0 = oF
	goto M
bf:
	if u&4398046511104 == 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aO = jO
	ec = oE
bE:
	if base.I32_wrap_i64(aO) != 0 {
		aP = aO
		a0 = ec
		goto M
	}
	goto c
bD:
	aO = int64(uint64(u)>>43) & 255
	ec = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto bE
bA:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j4
	Fn1160(m, b+5712, b+1632, b+1616)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = j6
	goto l
bx:
	if n&-129 != 67 {
		goto bF
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ko
	Fn584(m, b+5712, b+1440, b+1424)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kq
	goto d
O:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bG
	}
	bs = 0
bH:
	p = bs
	goto by
bG:
	bs = -1
	goto bH
P:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ki
	Fn1160(m, b+5712, b+1408, b+1392)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kk
	goto d
bz:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto e
bF:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ku
	Fn1160(m, b+5712, b+1472, b+1456)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kw
	goto d
bv:
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lp
	Fn1867(m, b+5712, b+1216, 68168, 1258536)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = lq
	oK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oK
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lu
	Fn1160(m, b+5712, b+1200, b+1184)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c4
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ly = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lx
	Fn1159(m, b+5712, b+1168, b+1152, b+1136)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto z
bw:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lc
	Fn1160(m, b+5712, b+1024, b+1008)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = le
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	ax = y * 12
	R = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	fY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	if uint32(fY) <= uint32(R) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8]))) = R + bv
	fZ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(R)>>4)))) = uint8(bu)
	B = R
bJ:
	S = c + B
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lg
	bw = b + 992
	i = *(*float64)(unsafe.Add(a, uint32(bw)))
	cW = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto p
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bK
	}
	cY = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cY) {
		goto bL
	}
	cZ = cY
bM:
	aj = cZ
Q:
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = f4 + B
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if aj == 0 {
		goto bN
	}
	c1 = aj
bO:
	*(*int64)(unsafe.Add(a, uint32(bA+f3)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(B)
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lh
	Fn804(m, b+5712, b+976, b+960)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ll
	goto A
bI:
	f0 = Fn1760(m, bv, bu)
	a = m.M
	B = f0
	goto bJ
p:
	aj = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto Q
bK:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto p
	}
bP:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bQ:
	aj = base.I64_extend_i32_u(bz) | -2212217395085312
	goto Q
bL:
	cZ = 9221120237041090560
	goto bM
R:
	f1 = 0
	bx = Fn1738(m, f1, 4)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = bx + f2
	c0 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(i, float64(0))
	if uint64(c0) < 4294967296 {
		goto bR
	}
	by = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = by
	bz = bx
	goto bQ
bR:
	by = 1
	goto bS
bN:
	c1 = -2243003720663040
	goto bO
bn:
	gc = Fn1760(m, bC, bB)
	a = m.M
	C = gc
	goto bo
n:
	ak = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto N
bp:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto n
	}
bT:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bU:
	ak = base.I64_extend_i32_u(bG) | -2212217395085312
	goto N
bq:
	db = 9221120237041090560
	goto br
S:
	gd = 0
	bE = Fn1738(m, gd, 4)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = bE + ge
	dc = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(j, float64(0))
	if uint64(dc) < 4294967296 {
		goto bV
	}
	bF = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bF
	bG = bE
	goto bU
bV:
	bF = 1
	goto bW
bs:
	dd = -2243003720663040
	goto bt
bh:
	bI = 72
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	aB = y * 12
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[8])))
	gl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9])))
	if uint32(gl) <= uint32(V) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[8]))) = V + bJ
	gm = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(gm+int32(uint32(V)>>4)))) = uint8(bI)
	W = V
bY:
	X = c + W
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = -536561674281192
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(W)
	lW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lX = *(*int64)(unsafe.Add(a, uint32(l3)))
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lW
	Fn804(m, b+5712, b+1248, b+1232)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = l5
	goto bi
bX:
	gn = Fn1760(m, bJ, bI)
	a = m.M
	W = gn
	goto bY
au:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bL = 72
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[7]))))
	aC = bK * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	gt = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
	if uint32(gt) <= uint32(Y) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8]))) = Y + bM
	gu = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(gu+int32(uint32(Y)>>4)))) = uint8(bL)
	Z = Y
b0:
	aa = c + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = -536561674271992
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	dk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dk
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(Z)
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mg
	Fn804(m, b+5712, b+816, b+800)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto B
bZ:
	gv = Fn1760(m, bM, bL)
	a = m.M
	Z = gv
	goto b0
aw:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ms
	Fn1167(m, b+5712, b+784)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aU = mt
	a1 = oQ
	goto ax
C:
	if t != 72 {
		goto b1
	}
	oR = *(*float64)(unsafe.Add(a, uint32(l3)))
	gF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oR))+12))
	if gF == 0 {
		goto b2
	}
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mB
	Fn1867(m, b+5712, b+320, 68168, 1092504)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dp
	if q != 72 {
		goto b3
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto T
	}
	r = base.I32_trunc_sat_f64_u(e)
b4:
	if 2147483646 < uint32(r) {
		goto U
	}
	if base.F64_ne(e, base.F64_convert_i32_u(r)) != 0 {
		goto U
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	bO = base.I32_trunc_sat_f64_u(oS)
	aD = c + bO
	gH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(gH) <= uint32(r) {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(gI) <= uint32(r) {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+gJ+r<<3)))
	if w == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(w) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = w
r:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dE
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nC
	if base.I32_wrap_i64(dE) != 0 {
		goto b6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bO)
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nD
	Fn1040(m, b+5712, b+208, r)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nF
b6:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = nH
s:
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nL = *(*int64)(unsafe.Add(a, uint32(l3)))
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nK
	Fn1159(m, b+5712, b+192, b+176, b+160)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nP
V:
	nQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nR
	oV = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	e = base.F64_add(oV, float64(1))
	goto av
ay:
	mu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mx
	gD = Fn1862(m, b+768, b+752)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD != -1 {
		goto az
	}
	goto C
q:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dD
	goto r
f:
	bR = 72
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[7]))))
	aF = ab * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	gX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	if uint32(gX) <= uint32(ac) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8]))) = ac + bS
	gY = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(ac)>>4)))) = uint8(bR)
	D = ac
b8:
	ad = c + D
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nw
	bT = b + 32
	k = *(*float64)(unsafe.Add(a, uint32(bT)))
	dw = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	dx = dw + -1
	if 3 < uint64(dx) {
		goto t
	}
	switch base.I32_wrap_i64(dx) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto b9
	}
	dy = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dy) {
		goto ca
	}
	dz = dy
cb:
	al = dz
W:
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[5]))
	bX = g3 + D
	*(*int32)(unsafe.Add(a, uint32(bX))) = 1
	if al == 0 {
		goto cc
	}
	dB = al
cd:
	*(*int64)(unsafe.Add(a, uint32(bX+g2)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	dC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(D)
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ny = *(*int64)(unsafe.Add(a, uint32(l3)))
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nx
	Fn804(m, b+5712, b+16, b)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nB
	goto V
g:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = du
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = np
	if base.I32_wrap_i64(du) != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(bQ)
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nq
	Fn1040(m, b+5712, b+48, s)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ns
ce:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nu
	goto f
u:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dt
	goto g
b1:
	nc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nf
	Fn1867(m, b+5712, b+416, 68168, 1258680)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ng
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oU
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nk
	Fn1160(m, b+5712, b+400, b+384)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ds
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	no = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nn
	Fn1159(m, b+5712, b+368, b+352, b+336)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto V
b2:
	if q != 72 {
		goto cf
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto X
	}
	s = base.I32_trunc_sat_f64_u(e)
cg:
	if 2147483646 < uint32(s) {
		goto Y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(s)) != 0 {
		goto Y
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	bQ = base.I32_trunc_sat_f64_u(oT)
	aE = c + bQ
	gN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(gN) <= uint32(s) {
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(gO) <= uint32(s) {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+gP+s<<3)))
	if x == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(x) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	goto g
b3:
	if q&-129 != 67 {
		goto ci
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mL
	Fn584(m, b+5712, b+272, b+256)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mN
	goto s
T:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cj
	}
	bN = 0
ck:
	r = bN
	goto b4
cj:
	bN = -1
	goto ck
U:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mF
	Fn1160(m, b+5712, b+240, b+224)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mH
	goto s
b5:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto r
ci:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mR
	Fn1160(m, b+5712, b+304, b+288)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mT
	goto s
cf:
	if q&-129 != 67 {
		goto cl
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m3
	Fn584(m, b+5712, b+112, b+96)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = m5
	goto f
X:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cm
	}
	bP = 0
cn:
	s = bP
	goto cg
cm:
	bP = -1
	goto cn
Y:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mX
	Fn1160(m, b+5712, b+80, b+64)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mZ
	goto f
ch:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto g
cl:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m9
	Fn1160(m, b+5712, b+144, b+128)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nb
	goto f
b7:
	gZ = Fn1760(m, bS, bR)
	a = m.M
	D = gZ
	goto b8
t:
	al = dw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto W
b9:
	if base.F64_ge(k, float64(0)) == 0 {
		goto co
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto t
	}
co:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bW = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cp:
	al = base.I64_extend_i32_u(bW) | -2212217395085312
	goto W
ca:
	dz = 9221120237041090560
	goto cb
Z:
	g0 = 0
	bU = Fn1738(m, g0, 4)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = bU + g1
	dA = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(k, float64(0))
	if uint64(dA) < 4294967296 {
		goto cq
	}
	bV = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bV
	bW = bU
	goto cp
cq:
	bV = 1
	goto cr
cc:
	dB = -2243003720663040
	goto cd
aA:
	n1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n4
	Fn1867(m, b+5712, b+736, 68168, 1258752)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = oX
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dJ
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dK
	dL = 4680419788814548992
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dJ
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n6
	Fn1159(m, b+5712, b+720, b+704, b+688)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto D
aB:
	bY = 72
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[7]))))
	aH = ab * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	ha = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
	if uint32(ha) <= uint32(ae) {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8]))) = ae + bZ
	hb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(hb+int32(uint32(ae)>>4)))) = uint8(bY)
	af = ae
ct:
	ag = c + af
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = -536561674271984
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dI
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(af)
	nY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nY
	Fn804(m, b+5712, b+608, b+592)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto D
cs:
	hc = Fn1760(m, bZ, bY)
	a = m.M
	af = hc
	goto ct
aD:
	Fn1758(m, 42, 67216)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(oY))
	dP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dP
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dQ
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dR
	dS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dS
	dT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dT
	od = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = od
	Fn610(m, b+5712, b+576, b+560, b+544)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto aE
aG:
	Fn1758(m, 42, 67216)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(oZ))
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dX
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dY
	dZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dZ
	d0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d0
	d1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d1
	oh = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oh
	Fn610(m, b+5712, b+496, b+480, b+464)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b
ah:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(l0))) = d2
	goto ai
}
func Fn394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, ed, b, n, bw, d, e, f, c, bx, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, R, by, bz, aO, au, en, eo, ep, ah, eq, S, av, bA int32
	var er, bB, es, aP, bC, bD, et, eu, bE, ev, ew, bF, bG, aQ, aw, ex int32
	var ey, ez, ai, ax, bH, eA, bI, eB, aR, bJ, bK, eC, eD, bL, eE, eF int32
	var bM, bN, aS, ay, eG, eH, eI, aj, az, bO, eJ, bP, eK, aT, bQ, bR int32
	var eL, eM, bS, eN, eO, eP, eQ, bT, eR, bU, eS, eT, bV, eU, bW, eV int32
	var eW, bX, eX, bY, eY, eZ, e0, e1, e2, e3, aU, bZ, e4, e5, b0, e6 int32
	var aV, b1, b2, e7, e8, e9, fa, fb, fc, b3, b4, fd, fe, b5, aW, aX int32
	var ak, b6, ff, fg, b7, fh, b8, fi, b9, ca, cb, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aY, cc, ft, fu, cd, fv, aZ, ce, cf, fw, fx int32
	var fy, fz, fA, cg, aA, aB, fB, k, fC, fD, fE, fF, ch, ci, a0, aC int32
	var fG, fH, fI, al, aD, cj, fJ, ck, fK, a1, cl, cm, fL, fM, cn, fN int32
	var a2, F, T, co, a3, fO, fP, fQ, cp, fR, fS, fT, fU, am, fV, fW int32
	var fX, fY, o, cq, aE, cr, cs, a4, ct, U, r, cu, fZ, f0, cv, f1 int32
	var a5, V, G, f2, f3, f4, cw, f5, f6, f7, f8, W, f9, cx, cy, g int32
	var ga, gb, gc, gd, an, X, ge, z, cz, cA, gf, aF, gg, gh, A, gi int32
	var ao, aG, cB, a6, gj, gk, gl, a7, a8, a9, gm, gn, cC, cD, aH, cE int32
	var Y, s, j, cF, gp, gq, cG, gr, ap, gs, ba, Z, H, cH, bb, gt int32
	var gu, gv, cI, gw, gx, gy, gz, l, aq, cJ, aa, gA, gB, i, cK, bc int32
	var gC, gD, gE, cL, cM, cN, cO, bd, gF, be, bf, gG, gH, ar, bg, ab int32
	var I, cP, bh, gI, gJ, gK, cQ, gL, gM, gN, gO, as, gP, bi, cR, cS int32
	var ac, ad, ae, af, gQ, gR, bj, bk, bl, bm, gS, gT, gU, cT, cU, bn int32
	var cV, cW, gV, bo, gW, gX, gY, gZ, g0, g1 int32
	var h, g2, g3, cX, g4, g5, g6, g7, g8, g9, ha, cY, hb, hc, hd, he int64
	var cZ, c0, c1, c2, c3, aI, c4, B, c5, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, c6, c7, c8, c9, da, aJ, db, C, dc, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, dd, de, df, dg, dh, aK, di, D, dj, hz int64
	var hA, hB, hC, hD, hE, dk, dl, dm, dn, do, bp, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, bq, hN, hO, hP, hQ, hR, hS, hT, dp, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, dq, dr, ds, dt, du, br, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, dv int64
	var dw, dx, dy, dz, aL, dA, E, dB, io, ip, iq, J, ir, is, it, iu int64
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, dC, dD, iH, dE int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, dF, dG, iR, iS, K, dH, dI int64
	var iT, dJ, iU, aM, dK, iV, iW, L, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, dL, dM, jd, dN, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, dO, dP, jr, js, dQ, jt, ju int64
	var jv, jw, jx, dR, dS, jy, N, dT, dU, jz, dV, jA, jB, jC, aN, jD int64
	var O, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, dW, dX, jU, dY, jV, jW, jX, jY, jZ, j0, j1, dZ, P, d0, d1 int64
	var j2, j3, j4, j5, j6, d2, j7, j8, j9, ka, kb, kc, kd, ke, Q, kf int64
	var bs, d3, kg, kh, bt, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, d4 int64
	var d5, kP, d6, t, kQ, u, kR, v, kS, kT, d7, kU, w, kV, d8, kW float64
	var kX, kY, d9, kZ, x, k0, p, k1, k2, k3, y, k4, k5, k6, at, k7 float64
	var k8, k9, la, lb, ea, q, lc, ld, le, lf, eb, bu, lg, lh, ec, li float64
	var bv float64
	_, _, _, _, _, _, _, _, _ = e7, fe, ff, fk, fw, fB, fW, gs, gQ
	ag = 0
	ed = m.G0
	b = ed - 23056
	m.G0 = b
	n = 33030144
	bw = -1
	d = ag
	e = ag
	f = ag
	c = ag
	bx = ag
ar:
	if bw == 1 {
		cb = bx
		goto D
	}
	if uint32(n) <= uint32(b+2560) {
		goto E
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ee-(b+2560)) < 131073 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+2560)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
E:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g3
	eh = *(*int32)(unsafe.Add(a, _consts[15]))
	if eh != 0 {
		d5 = float64(57232)
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	ei = Fn645(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	d5 = base.F64_convert_i32_u(ei)
as:
	cX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cX
	Fn527(m, b+2312, b+1392, b+1376)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	if base.F64_eq(kP, float64(0)) != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	g7 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ha
	Fn1157(m, b+2280, b+1360, b+1344)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2280))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_wrap_i64(cY) != 0 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto av
	}
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*float64)(unsafe.Add(a, uint32(l0))) = d6
f:
	m.G0 = b + 23056
	return
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if g1 != 2 {
		goto ay
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kO
	goto f
a:
	gU = int32(m.ExcTag)
	kM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gU == 0 {
		goto az
	}
	m.ExcPending = 1
aA:
	return
D:
	if cb != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hQ = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hQ
	hR = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hT
	Fn1157(m, b+2008, b+976, b+960)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d8
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dp
	if base.I32_wrap_i64(dp) != 0 {
		goto aC
	}
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto aD
	}
aC:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = fl + -1
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = kW
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bj = d
	bk = e
	bl = f
	bm = c
F:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[18])) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[19])) = kJ
	gS = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if gS != 1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bm
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kL
	Fn1756(m, b+240)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto aw
at:
	bq = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bq
	hN = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hN
	if bq == 0 {
		goto aE
	}
	if bq != 7 {
		goto G
	}
	kV = *(*float64)(unsafe.Add(a, _consts[19]))
	if base.I32_trunc_sat_f64_u(kV) != 0 {
		goto G
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn389(m, b+2024)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, _consts[18])) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, _consts[19])) = hP
G:
	fc = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = fc
	fd = *(*int32)(unsafe.Add(a, _consts[21]))
	if b3 < fd {
		b8 = b4
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	fe = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	if b5 <= aW {
		b6 = aW
		goto aF
	}
	aX = aW
aG:
	if aX != 0 {
		goto aH
	}
	ak = 8
aI:
	if ak < b5 {
		aX = ak
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ak
	b6 = ak
aF:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[22]))
	b7 = Fn386(m, fg, b6*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[22])) = b7
	if b7 != 0 {
		goto aJ
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hc
	Fn1867(m, b+2528, b+1328, 320, 1050448)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	R = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	by = 72
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[7]))))
	aO = R * 12
	au = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	en = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	if uint32(en) <= uint32(au) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8]))) = au + bz
	eo = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(au)>>4)))) = uint8(by)
	ah = au
aL:
	eq = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	av = S + ah
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ah + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = he
	bA = b + 1312
	t = *(*float64)(unsafe.Add(a, uint32(bA)))
	cZ = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto g
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aM
	}
	c1 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(c1) {
		goto aN
	}
	c2 = c1
aO:
	aI = c2
I:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = eu + ah
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1
	if aI == 0 {
		goto aP
	}
	c4 = aI
aQ:
	*(*int64)(unsafe.Add(a, uint32(bE+et)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = B
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	Fn579(m, b+2264, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2272)))
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hk
	Fn1867(m, b+2200, b+1232, 344, 1050520)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	bF = 72
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[7]))))
	aQ = R * 12
	aw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[9])))
	if uint32(ex) <= uint32(aw) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8]))) = aw + bG
	ey = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(aw)>>4)))) = uint8(bF)
	ai = aw
aS:
	ax = S + ai
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ho
	bH = b + 1216
	u = *(*float64)(unsafe.Add(a, uint32(bH)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto h
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aT
	}
	c8 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(c8) {
		goto aU
	}
	c9 = c8
aV:
	aJ = c9
J:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = eD + ai
	*(*int32)(unsafe.Add(a, uint32(bL))) = 1
	if aJ == 0 {
		goto aW
	}
	db = aJ
aX:
	*(*int64)(unsafe.Add(a, uint32(bL+eC)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = C
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dc
	Fn579(m, b+2184, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2192)))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hu
	Fn1867(m, b+2120, b+1136, 63864, 1050592)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[7]))))
	aS = R * 12
	ay = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	eG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	if uint32(eG) <= uint32(ay) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8]))) = ay + bN
	eH = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(ay)>>4)))) = uint8(bM)
	aj = ay
aZ:
	az = S + aj
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hy
	bO = b + 1120
	v = *(*float64)(unsafe.Add(a, uint32(bO)))
	dd = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto i
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto a0
	}
	df = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(df) {
		goto a1
	}
	dg = df
a2:
	aK = dg
K:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[5]))
	bS = eM + aj
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if aK == 0 {
		goto a3
	}
	di = aK
a4:
	*(*int64)(unsafe.Add(a, uint32(bS+eL)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = D
	dj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2056)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dj
	Fn579(m, b+2104, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2112)))
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2104))
	if uint32(n) <= uint32(b+4608) {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eO-(b+4608)) < 131073 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+4608)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
L:
	eQ = 4
	bT = S + base.I32_trunc_sat_f64_u(kQ)
	eR = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, _consts[23])) = eR
	if hi == 195 {
		goto a5
	}
	bU = 5
a6:
	*(*int32)(unsafe.Add(a, _consts[24])) = bU
	*(*float64)(unsafe.Add(a, _consts[25])) = base.F64_convert_i32_u(bT + 4)
	if uint32(n) <= uint32(b+6656) {
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eS-(b+6656)) < 131073 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+6656)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
M:
	bV = S + base.I32_trunc_sat_f64_u(kR)
	eU = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, _consts[26])) = eU
	if hs == 195 {
		goto a7
	}
	bW = 5
a8:
	*(*int32)(unsafe.Add(a, _consts[27])) = bW
	*(*float64)(unsafe.Add(a, _consts[28])) = base.F64_convert_i32_u(bV + 4)
	if uint32(n) <= uint32(b+8704) {
		goto N
	}
	eV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eV-(b+8704)) < 131073 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+8704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
N:
	bX = S + base.I32_trunc_sat_f64_u(kS)
	eX = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, _consts[29])) = eX
	if hC == 195 {
		goto a9
	}
	bY = 5
ba:
	*(*int32)(unsafe.Add(a, _consts[30])) = bY
	*(*float64)(unsafe.Add(a, _consts[31])) = base.F64_convert_i32_u(bX + 4)
	kT = *(*float64)(unsafe.Add(a, _consts[32]))
	if uint32(n) <= uint32(b+10752) {
		goto O
	}
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eY-(b+10752)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+10752)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kT), int32(3))
	a = m.M
	if uint32(n) <= uint32(b+12800) {
		goto P
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e0-(b+12800)) < 131073 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+12800)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	d7 = *(*float64)(unsafe.Add(a, _consts[25]))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = d7
	kU = *(*float64)(unsafe.Add(a, _consts[33]))
	if uint32(n) <= uint32(b+14848) {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e2-(b+14848)) < 131073 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+14848)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hE
	aU = base.I32_trunc_sat_f64_u(d7)
	bZ = b + 1040
	e4 = base.I32_trunc_sat_f64_u(kU)
	Fn1883(m, aU)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(bZ)))
	dk = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto j
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bb
	}
	dm = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(dm) {
		goto bc
	}
	dn = dm
bd:
	bp = dn
R:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(e8+aU<<3))) = bp
	e9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*uint8)(unsafe.Add(a, uint32(e9+aU))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hF = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hF
	hG = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hI = *(*int64)(unsafe.Add(a, uint32(l1)))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hH
	Fn1164(m, b+2040, b+1024, b+1008, b+992)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
	goto f
aK:
	ep = Fn1760(m, bz, by)
	a = m.M
	ah = ep
	goto aL
g:
	aI = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto I
aM:
	if base.F64_ge(t, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto g
	}
be:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bD = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bf:
	aI = base.I64_extend_i32_u(bD) | -2212217395085312
	goto I
aN:
	c2 = 9221120237041090560
	goto aO
S:
	er = 0
	bB = Fn1738(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = bB + es
	c3 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(t, float64(0))
	if uint64(c3) < 4294967296 {
		goto bg
	}
	bC = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bC
	bD = bB
	goto bf
bg:
	bC = 1
	goto bh
aP:
	c4 = -2243003720663040
	goto aQ
aR:
	ez = Fn1760(m, bG, bF)
	a = m.M
	ai = ez
	goto aS
h:
	aJ = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto J
aT:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto h
	}
bi:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bK = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
bj:
	aJ = base.I64_extend_i32_u(bK) | -2212217395085312
	goto J
aU:
	c9 = 9221120237041090560
	goto aV
T:
	eA = 0
	bI = Fn1738(m, eA, 4)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = bI + eB
	da = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(u, float64(0))
	if uint64(da) < 4294967296 {
		goto bk
	}
	bJ = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bJ
	bK = bI
	goto bj
bk:
	bJ = 1
	goto bl
aW:
	db = -2243003720663040
	goto aX
aY:
	eI = Fn1760(m, bN, bM)
	a = m.M
	aj = eI
	goto aZ
i:
	aK = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto K
a0:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto i
	}
bm:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
bn:
	aK = base.I64_extend_i32_u(bR) | -2212217395085312
	goto K
a1:
	dg = 9221120237041090560
	goto a2
U:
	eJ = 0
	bP = Fn1738(m, eJ, 4)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = bP + eK
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(v, float64(0))
	if uint64(dh) < 4294967296 {
		goto bo
	}
	bQ = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bQ
	bR = bP
	goto bn
bo:
	bQ = 1
	goto bp
a3:
	di = -2243003720663040
	goto a4
a5:
	bU = eQ
	goto a6
a7:
	bW = 4
	goto a8
a9:
	bY = 4
	goto ba
j:
	bp = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto R
bb:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto j
	}
bq:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
br:
	bp = base.I64_extend_i32_u(b2) | -2212217395085312
	goto R
bc:
	dn = 9221120237041090560
	goto bd
V:
	e5 = 0
	b0 = Fn1738(m, e5, 4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = b0 + e6
	do = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(w, float64(0))
	if uint64(do) < 4294967296 {
		goto bs
	}
	b1 = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b1
	b2 = b0
	goto br
bs:
	b1 = 1
	goto bt
H:
	fi = *(*int32)(unsafe.Add(a, _consts[22]))
	b9 = fi + b8*164 + -164
	ca = b + 1412
	if ca == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	goto D
aJ:
	fh = *(*int32)(unsafe.Add(a, _consts[20]))
	b8 = fh
	goto H
aH:
	ak = aX << 1
	goto aI
bu:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = gR + -1
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bj = ac
	bk = ad
	bl = ae
	bm = af
	goto F
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iS
	Fn930(m, b+2544, b+848)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cq = base.I32_trunc_sat_f64_u(k5)
	aE = o + cq
	cr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cr < 1 {
		g = f
		goto bw
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cs = base.I32_trunc_sat_f64_u(k6)
	a4 = o + cs
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 0
	r = f
	cu = cr
bx:
	if uint32(cu) <= uint32(U) {
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(fZ) <= uint32(U) {
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	K = *(*int64)(unsafe.Add(a, uint32(o+f0+U<<3)))
	if K == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(K) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = K
l:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dI
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iT
	if base.I32_wrap_i64(dI) != 0 {
		goto bz
	}
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = base.F64_convert_i32_u(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dJ
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iU
	Fn1040(m, b+2424, b+832, U)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
bz:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aM
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dK
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aM
	if ct != 72 {
		goto bA
	}
	if aM != 1 {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	if base.F64_gt(at, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(at, float64(4.294967296e+09)) == 0 {
		goto W
	}
	V = r
	G = base.I32_trunc_sat_f64_u(at)
bB:
	if 2147483646 < uint32(G) {
		goto X
	}
	if base.F64_ne(at, base.F64_convert_i32_u(G)) != 0 {
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(f2) <= uint32(G) {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(f3) <= uint32(G) {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	L = *(*int64)(unsafe.Add(a, uint32(o+f4+G<<3)))
	if L == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(L) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
o:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dM
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jd
	if base.I32_wrap_i64(dM) != 0 {
		goto bD
	}
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dN
	je = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = je
	Fn1040(m, b+1768, b+720, G)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jg
bD:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ji
	W = V
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jo
	Fn395(m, b+1704, b+704, b+688, b+672)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cx = U + 1
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cx < cy {
		U = cx
		r = W
		cu = cy
		goto bx
	}
	g = W
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jq
	Fn741(m, b+2328, b+656)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	gb = Fn663(m)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	if gd != 7 {
		goto bE
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2328))
	if gb == base.I32_trunc_sat_f64_u(k7) {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
bE:
	dO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dO
	an = b + 640
	X = b + 624
	ge = m.G0
	z = ge - 32
	m.G0 = z
	dQ = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if dQ != 1 {
		goto bF
	}
	jt = *(*int64)(unsafe.Add(a, uint32(X)+8))
	k8 = *(*float64)(unsafe.Add(a, uint32(an)))
	k9 = *(*float64)(unsafe.Add(a, uint32(X)))
	aF = base.B2i32(jt == 1) & base.F64_eq(k8, k9)
q:
	m.G0 = z + 32
	if aF != 0 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	gg = 0
	gh = m.G0
	A = gh - 32
	m.G0 = A
	gi = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[36])))
	aG = Fn1828(m, ao, ao)
	a = m.M
	cB = ao << 3
	if cB == gg {
		goto bG
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	gj = *(*int32)(unsafe.Add(a, uint32(a6+aG)+4))
	base.MemoryCopy(m, a6+gj, a6+63896, cB)
bG:
	if ao < 1 {
		goto bH
	}
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = 63896
	a8 = gk
	a9 = gl
bI:
	dR = *(*int64)(unsafe.Add(a, uint32(a9+a7)))
	if dR&-8796093022208 != -1618481116086272 {
		cC = a9
		goto bJ
	}
	gm = Fn1837(m, base.I32_wrap_i64(dR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(gm)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dS
	jy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = jy
	Fn1834(m, aG, a8, A)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = gn
bJ:
	cD = a8 + 1
	if ao != cD {
		a7 = a7 + 8
		a8 = cD
		a9 = cC
		goto bI
	}
bH:
	m.G0 = A + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 72
	ea = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ea
	aH = o + aG
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE < 1 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	Y = 0
	s = d
	j = e
	cF = cE
bK:
	if uint32(cF) <= uint32(Y) {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(gp) <= uint32(Y) {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = *(*int64)(unsafe.Add(a, uint32(o+gq+Y<<3)))
	if N == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(N) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N
s:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dU
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jz
	if base.I32_wrap_i64(dU) != 0 {
		goto bM
	}
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dV
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jA
	Fn1040(m, b+1656, b+608, Y)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jC
bM:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aN
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jD
	q = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = base.B2i32(ap != 72)
	if ap != 72 {
		goto bN
	}
	if aN != 1 {
		goto t
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	Z = s
	H = base.I32_trunc_sat_f64_u(q)
bO:
	if 2147483646 < uint32(H) {
		goto Z
	}
	if base.F64_ne(q, base.F64_convert_i32_u(H)) != 0 {
		goto Z
	}
	lc = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = base.I32_trunc_sat_f64_u(lc)
	bb = o + cH
	gt = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(gt) <= uint32(H) {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(gu) <= uint32(H) {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	O = *(*int64)(unsafe.Add(a, uint32(o+gv+H<<3)))
	if O == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(O) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = O
v:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dX
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jU
	if base.I32_wrap_i64(dX) != 0 {
		goto bQ
	}
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dY
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jV
	Fn1040(m, b+1608, b+496, H)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jX
bQ:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jZ
	l = Z
	aq = 1
w:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+2416))
	if cJ != 33 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j1
	aa = b + 1544
	gA = 0
	gB = m.G0
	i = gB - 48
	m.G0 = i
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	ld = *(*float64)(unsafe.Add(a, uint32(b+480)))
	bc = cK + base.I32_trunc_sat_f64_u(ld)
	gC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if gC == gA {
		goto bS
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if gD != 0 {
		goto bT
	}
bS:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dZ
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dZ
c:
	d1 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d1
	j2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j2
	cL = base.I32_wrap_i64(d1)
	if cL == 33 {
		goto bU
	}
	if cL != 6 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665131079630323712
aa:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j6
	cM = b + 464
	cN = 63936
	cO = 8
	d2 = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	if d2&-129 == 67 {
		goto bW
	}
	ar = 0
d:
	bu = base.F64_convert_i32_s(ar)
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2392)) = bu
	if base.F64_eq(bu, float64(0)) != 0 {
		bi = j
		goto bY
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ke
	if ap != 72 {
		goto bZ
	}
	if aq == 0 {
		goto ab
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	ab = j
	I = base.I32_trunc_sat_f64_u(q)
b0:
	if 2147483646 < uint32(I) {
		goto ad
	}
	if base.F64_ne(q, base.F64_convert_i32_u(I)) != 0 {
		goto ad
	}
	lg = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = base.I32_trunc_sat_f64_u(lg)
	bh = o + cP
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(gI) <= uint32(I) {
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(gJ) <= uint32(I) {
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(o+gK+I<<3)))
	if Q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(Q) {
		goto b1
	}
	bv = base.F64_reinterpret_i64(Q)
	bt = 1
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+2344)) = bv
	as = ab
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kF
	Fn395(m, b+1432, b+336, b+320, b+304)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bi = as
bY:
	cR = Y + 1
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cR < cS {
		Y = cR
		s = l
		j = bi
		cF = cS
		goto bK
	}
	ac = l
	ad = bi
	ae = g
	af = c
	goto b
aB:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = fX + -1
	dF = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 1
	bj = d
	bk = e
	bl = f
	bm = c
	goto F
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hW
	Fn737(m, b+1992, b+944)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	if base.F64_eq(kX, float64(0)) != 0 {
		goto b2
	}
	hX = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hY
b3:
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if uint32(n) <= uint32(b+16896) {
		goto af
	}
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fn-(b+16896)) < 131073 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+16896)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kY), int32(0))
	a = m.M
	if uint32(n) <= uint32(b+18944) {
		goto ag
	}
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fp-(b+18944)) < 131073 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+18944)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 1
	d9 = *(*float64)(unsafe.Add(a, _consts[25]))
	*(*float64)(unsafe.Add(a, uint32(b)+2440)) = d9
	kZ = *(*float64)(unsafe.Add(a, _consts[33]))
	if uint32(n) <= uint32(b+20992) {
		goto ah
	}
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fr-(b+20992)) < 131073 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	Fn390(m, b+20992)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h2
	aY = base.I32_trunc_sat_f64_u(d9)
	cc = b + 928
	ft = base.I32_trunc_sat_f64_u(kZ)
	Fn1883(m, aY)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(cc)))
	dq = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto y
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto b4
	}
	ds = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ds) {
		goto b5
	}
	dt = ds
b6:
	br = dt
ai:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(fx+aY<<3))) = br
	fy = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*uint8)(unsafe.Add(a, uint32(fy+aY))) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	h3 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h5
	Fn1164(m, b+1976, b+912, b+896, b+880)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ia
	Fn737(m, b+1960, b+864)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	if base.F64_eq(k0, float64(0)) != 0 {
		goto bv
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fB = base.B2i32(aB != 72)
	k = c
	p = float64(0)
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = p
	if aB != 72 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	k1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	fC = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(k1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(fC)
b9:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if id != 1 {
		goto aj
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if ie != 1 {
		goto aj
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_lt(k2, k3) != 0 {
		goto ak
	}
	ac = d
	ad = e
	ae = f
	af = k
	goto b
b2:
	hZ = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hZ
	h0 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h0
	goto b3
y:
	br = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ai
b4:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto y
	}
ca:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	cf = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
cb:
	br = base.I64_extend_i32_u(cf) | -2212217395085312
	goto ai
b5:
	dt = 9221120237041090560
	goto b6
al:
	fu = 0
	cd = Fn1738(m, fu, 4)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = cd + fv
	du = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(x, float64(0))
	if uint64(du) < 4294967296 {
		goto cc
	}
	ce = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ce
	cf = cd
	goto cb
cc:
	ce = 1
	goto cd
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	ib = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ic
	Fn1167(m, b+2528, b+288)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto b9
ak:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	ch = 72
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[7]))))
	a0 = cg * 12
	aC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	fG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	if uint32(fG) <= uint32(aC) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8]))) = aC + ci
	fH = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(aC)>>4)))) = uint8(ch)
	al = aC
cf:
	aD = aA + al
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = al + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	im = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	cj = b + 224
	y = *(*float64)(unsafe.Add(a, uint32(cj)))
	dv = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	dw = dv + -1
	if 3 < uint64(dw) {
		goto z
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cg
	}
	dx = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(dx) {
		goto ch
	}
	dy = dx
ci:
	aL = dy
am:
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[5]))
	cn = fM + al
	*(*int32)(unsafe.Add(a, uint32(cn))) = 1
	if aL == 0 {
		goto cj
	}
	dA = aL
ck:
	*(*int64)(unsafe.Add(a, uint32(cn+fL)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = E
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	io = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	Fn579(m, b+2392, b+208, b+192, b+176, b+160)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2376)) = p
	if aB != 72 {
		goto cl
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto an
	}
	F = base.I32_trunc_sat_f64_u(p)
	T = k
cm:
	if 2147483646 < uint32(F) {
		goto ao
	}
	if base.F64_ne(p, base.F64_convert_i32_u(F)) != 0 {
		goto ao
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = base.I32_trunc_sat_f64_u(k4)
	a3 = aA + co
	fO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fO) <= uint32(F) {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(fP) <= uint32(F) {
		goto A
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	J = *(*int64)(unsafe.Add(a, uint32(aA+fQ+F<<3)))
	if J == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(J) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
B:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dD
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iH
	if base.I32_wrap_i64(dD) != 0 {
		goto co
	}
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(co)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iI
	Fn1040(m, b+2344, b+48, F)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
co:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iK
	am = T
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = am
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iQ
	Fn395(m, b+1832, b+32, b+16, b)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k = am
	p = base.F64_add(p, float64(1))
	goto b7
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ij
	fE = Fn1862(m, b+272, b+256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != -1 {
		ac = d
		ad = e
		ae = f
		af = k
		goto b
	}
	goto ak
ce:
	fI = Fn1760(m, ci, ch)
	a = m.M
	al = fI
	goto cf
z:
	aL = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto am
cg:
	if base.F64_ge(y, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto z
	}
cp:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
cq:
	aL = base.I64_extend_i32_u(cm) | -2212217395085312
	goto am
ch:
	dy = 9221120237041090560
	goto ci
ap:
	fJ = 0
	ck = Fn1738(m, fJ, 4)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = ck + fK
	dz = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(y, float64(0))
	if uint64(dz) < 4294967296 {
		goto cr
	}
	cl = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cl
	cm = ck
	goto cq
cr:
	cl = 1
	goto cs
cj:
	dA = -2243003720663040
	goto ck
A:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dC
	goto B
cl:
	if aB&-129 != 67 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	iv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	Fn584(m, b+1864, b+112, b+96)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iA
	am = k
	goto C
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	if base.F64_gt(p, float64(0)) != 0 {
		goto cu
	}
	a2 = 0
cv:
	F = a2
	T = a2
	goto cm
cu:
	a2 = -1
	goto cv
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = T
	ir = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iu
	Fn1160(m, b+2360, b+80, b+64)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	am = T
	goto C
cn:
	if J&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = T
		cp = b + 1896
		*(*int64)(unsafe.Add(a, uint32(cp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto B
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = k
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iE
	Fn1160(m, b+1848, b+144, b+128)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iG
	am = k
	goto C
k:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dH
	goto l
by:
	if K&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
		cv = b + 1816
		*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto l
n:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dL
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ja
	Fn1160(m, b+1720, b+784, b+768)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jc
	W = r
	goto p
bA:
	if ct&-129 != 67 {
		goto m
	}
	if aM != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	i1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i4
	Fn584(m, b+1736, b+816, b+800)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i6
	W = r
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	if base.F64_gt(at, float64(0)) != 0 {
		goto cw
	}
	a5 = 0
cx:
	V = a5
	G = a5
	goto bB
cw:
	a5 = -1
	goto cx
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	iX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i0
	Fn1160(m, b+2376, b+752, b+736)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	W = V
	goto p
bC:
	if L&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
		cw = b + 1784
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto o
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cA = base.I32_wrap_i64(dQ)
	if cA&-129 != 67 {
		goto cy
	}
	if cz&-129 == 67 {
		ju = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = ju
		jv = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(z))) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = jx
		gf = Fn1850(m, z+16, z)
		a = m.M
		aF = gf
		goto q
	}
cy:
	if cA != cz {
		aF = 0
		goto q
	}
	la = *(*float64)(unsafe.Add(a, uint32(an)))
	lb = *(*float64)(unsafe.Add(a, uint32(X)))
	aF = base.B2i32(base.I32_trunc_sat_f64_u(la) == base.I32_trunc_sat_f64_u(lb))
	goto q
r:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dT
	goto s
bL:
	if N&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
		cG = b + 1672
		*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto s
u:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dW
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jR
	Fn1160(m, b+1560, b+560, b+544)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jT
	l = s
	aq = base.B2i32(aN == 1)
	goto w
bN:
	if ap&-129 != 67 {
		goto t
	}
	if aN != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jL
	Fn584(m, b+1576, b+592, b+576)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jN
	l = s
	aq = 1
	goto w
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cz
	}
	ba = 0
cA:
	Z = ba
	H = ba
	goto bO
cz:
	ba = -1
	goto cA
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jH
	Fn1160(m, b+2408, b+528, b+512)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	l = Z
	aq = 1
	goto w
bP:
	if O&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
		cI = b + 1624
		*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto v
bR:
	if cJ == 6 {
		goto cB
	}
	eb = float64(0)
cC:
	bu = eb
	goto bX
bT:
	gE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	P = *(*int64)(unsafe.Add(a, uint32(cK+gE)))
	if P == 0 {
		d0 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = d0
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = d0
		goto c
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = P
		goto c
	}
	if P&4398046511104 != 0 {
		Fn1739(m, i+32, P)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto c
bV:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665148671816368128
	goto aa
bU:
	j3 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j4
	Fn732(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	le = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(le))
	goto aa
bW:
	lf = *(*float64)(unsafe.Add(a, uint32(cM)))
	bd = base.I32_trunc_sat_f64_u(lf)
	if cN == bd {
		ar = 1
		goto d
	}
	gF = 0
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = be + bd
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gG != cO {
		goto cD
	}
	if d2 == 195 {
		goto cE
	}
	gH = Fn1848(m, cN, bd, cO)
	a = m.M
	ar = gH
	goto d
cD:
	ar = gF
	goto d
cE:
	j7 = *(*int64)(unsafe.Add(a, uint32(bf+4)))
	j8 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bf+4)))
	ka = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	ar = base.B2i32(j7 == j8) & base.B2i32(j9 == ka)
	goto d
cB:
	eb = float64(1)
	goto cC
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	ku = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kx
	Fn1160(m, b+1448, b+416, b+400)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kz
	as = j
	goto x
bZ:
	if base.B2i32(ap&-129 == 67)&aq != 1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	ko = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kr
	Fn584(m, b+1464, b+448, b+432)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kt
	as = j
	goto x
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cF
	}
	bg = 0
cG:
	ab = bg
	I = bg
	goto b0
cF:
	bg = -1
	goto cG
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kl
	Fn1160(m, b+1480, b+384, b+368)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kn
	as = ab
	goto x
e:
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = base.F64_convert_i32_u(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kg
	Fn1040(m, b+1512, b+352, I)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	li = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	bv = li
	bt = kh
	goto ae
b1:
	if Q&4398046511104 == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	cQ = b + 1528
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	lh = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	ec = lh
	bs = kf
cI:
	if base.I32_wrap_i64(bs) != 0 {
		bv = ec
		bt = bs
		goto ae
	}
	goto e
cH:
	ec = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	bs = int64(uint64(Q)>>43) & 255
	goto cI
az:
	cT = int32(kM)
	m.G0 = b
	cU = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = b + 1412
	cW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cW == 0 {
		goto aq
	}
	if cV == 0 {
		goto aq
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gV == cV {
		goto cJ
	}
	bo = 0
cK:
	if bo != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		gX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		bw = bo
		d = gY
		e = gZ
		f = gX
		c = gW
		bx = cU
		goto ar
	}
	Fn22(m, bn, cU)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	bo = cW
	goto cK
ay:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int64)(unsafe.Add(a, uint32(l0))) = d4
	goto f
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, l, n, o, p, q, r, s, t, u, d, v, e, w int32
	var x, y, z int32
	var A, B, C, D, E, f, g, F, G, h, i, j int64
	var H, I, J float64
	_ = r
	k = m.G0
	b = k - 4192
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+96) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+96)) < 131073 {
		goto b
	}
	Fn390(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn396(m, b+2144, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2144) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2144)) < 131073 {
		goto c
	}
	Fn390(m, b+2144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[25])) = H
	*(*int64)(unsafe.Add(a, _consts[24])) = 6
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.B2i32(33030144 <= uint32(b+2144))
	if 33030144 <= uint32(b+2144) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2144)) < 131073 {
		goto d
	}
	Fn390(m, b+2144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	d = u + base.I32_trunc_sat_f64_u(I)
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[26])) = v
	if E == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[27])) = e
	*(*float64)(unsafe.Add(a, _consts[28])) = base.F64_convert_i32_u(d + 4)
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn397(m, b+2144, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, _consts[44]))
	if 33030144 <= uint32(b+2144) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+2144)) < 131073 {
		goto e
	}
	Fn390(m, b+2144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(3))
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn398(m, b+2144, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 4192
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, l, e, ah, ai, c, w, n, aj, ak, al, x, y int32
	var z, A, o, am, p, q, an, ao, ap, aq, ar, as, g, B, C, at int32
	var au, r, av, aw, ax, h, ay, D, az, E, F, s, i, aA, aB, aC int32
	var aD, j, aE, aF, k, G, H, I, aG, aH, aI int32
	var f, J, aJ, aK, K, d, L, N, aL, aM, aN, aO, aP, O, P, Q int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, R, aY, aZ, t, a0, a1, S, T int64
	var U, V, a2, a3, a4, a5, W, X, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, u, Y, Z, aa, ab, ac, ad, v float64
	ae = m.G0
	b = ae - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+384)) < 131073 {
		goto g
	}
	Fn390(m, b+384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if J != 7 {
		goto j
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto a
	}
j:
	l = base.I32_wrap_i64(J)
	if l != 33 {
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	e = b + 320
	ah = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = *(*float64)(unsafe.Add(a, uint32(b+224)))
	n = w + base.I32_trunc_sat_f64_u(bd)
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj == ah {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ak != 0 {
		goto m
	}
l:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
c:
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	x = base.I32_wrap_i64(N)
	if x == 33 {
		goto n
	}
	if x != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	y = b + 208
	z = 7664
	A = 6
	O = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if O&-129 == 67 {
		goto p
	}
	g = 0
d:
	u = base.F64_convert_i32_s(g)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	if base.F64_eq(u, float64(0)) != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, _consts[45]))
	Z = *(*float64)(unsafe.Add(a, _consts[46]))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q != 1 {
		goto r
	}
	if P != 1 {
		goto e
	}
	if base.F64_eq(Y, Z) != 0 {
		goto a
	}
e:
	aU = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	Fn1163(m, b+304, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(R+-1) {
		goto s
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto a
	}
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn394(m, b+368, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	D = b + 352
	az = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[7]))))
	s = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(aA) <= uint32(i) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = i + F
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(i)>>4)))) = uint8(aC)
	j = i
u:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(j)
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	k = aF + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	G = j + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto v
	}
	I = H
w:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn807(m, b+288, b+96, b+80, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn816(m, b+256, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	W = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1191(m, l0, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
x:
	m.G0 = b + 2432
	return
b:
	return
a:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto x
k:
	u = base.F64_convert_i32_u(base.B2i32(2 < uint32(l&-5)) & base.B2i32(l&-129 != 67))
	goto q
m:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(w+al)))
	if d == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
n:
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	be = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(be))
	goto h
p:
	bf = *(*float64)(unsafe.Add(a, uint32(y)))
	o = base.I32_trunc_sat_f64_u(bf)
	if z == o {
		g = 1
		goto d
	}
	am = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = p + o
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an != A {
		goto y
	}
	if O == 195 {
		goto z
	}
	ao = Fn1848(m, z, o, A)
	a = m.M
	g = ao
	goto d
y:
	g = am
	goto d
z:
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	ar = *(*int32)(unsafe.Add(a, uint32(q+6)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	g = base.B2i32(ap == aq) & base.B2i32(ar == as)
	goto d
r:
	B = base.I32_wrap_i64(P)
	C = base.I32_wrap_i64(Q)
	if C&-129 != 67 {
		goto A
	}
	if B&-129 == 67 {
		goto B
	}
A:
	if C != B {
		goto e
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto e
	}
	goto a
B:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	at = Fn1850(m, b+192, b+176)
	a = m.M
	if at != 0 {
		goto a
	}
	goto e
s:
	if R == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	r = b + 128
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto C
	}
	ac = *(*float64)(unsafe.Add(a, uint32(r)))
	ad = float64(0)
	h = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
f:
	if h != 0 {
		goto a
	}
	goto i
C:
	v = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[5]))
		ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(v))))
		h = base.B2i32(ax != av)
		goto f
	}
	if t == 4 {
		h = base.F64_ne(v, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
t:
	aD = Fn1760(m, F, 7)
	a = m.M
	j = aD
	goto u
v:
	I = G
	goto w
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, aP, dp, iI, iJ, dq, iK, iL, dr, iM, iN, iO, iP, ds, iQ int64
	var iR, iS, iT, ai, dt, iU, iV, iW, du, dv, iX, iY, iZ, i0, dw, dx int64
	var i1, i2, dy, i3, i4, dz, i5, i6, i7, i8, aj, dA, i9, ja, jb, dB int64
	var dC, dD, jc, jd, ak, je, jf, jg, jh, dE, dF, ji, jj, jk, jl, dG int64
	var dH, jm, jn, jo, jp, jq, jr, js, B, dI, dJ, jt, ju, al, jv, jw int64
	var jx, jy, jz, jA, jB, dK, jC, jD, aQ, jE, jF, jG, dL, C, dM, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, dN, jR, jS, jT, dO, D, dP int64
	var jU, jV, dQ, jW, jX, jY, jZ, j0, j1, j2, dR, dS, j3, j4, dT, j5 int64
	var j6, dU, dV, dW, j7, j8, dX, dY, j9, ka, dZ, kb, kc, d0, d1, d2 int64
	var kd, ke, kf, kg, aR, kh, w, d3, ki, kj, kk, kl, d4, d5, km, kn int64
	var d6, ko, kp, d7, kq, kr, ks, kt, ku, d8, kv, kw, bJ, d9, kx, ky int64
	var kz, kA, kB, kC, kD, bK, kE, kF, ea, am, eb, ec, kG, kH, ed, kI int64
	var kJ, bL, kK, kL, kM, ee, E, ef, eg, kN, kO, kP, kQ, kR, kS, kT int64
	var eh, ei, kU, kV, kW, bM, kX, ej, kY, kZ, ek, el, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, bN, k8, bO, x, em, k9, la, lb, lc, en, eo, ld int64
	var le, ep, lf, lg, eq, lh, li, lj, lk, ll, er, lm, ln, bP, lo, lp int64
	var lq, bQ, lr, ls, lt, lu, lv, lw, es, et, lx, ly, eu, lz, lA, lB int64
	var lC, an, ev, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT int64
	var lU, b, aS, j, e, r, ew, P, c, bR, ex, ey, ez, eA, eB, bS int32
	var bT, ao, eC, eD, eE, eF, bU, aT, ap, eG, eH, eI, bV, bW, eJ, eK int32
	var eL, eM, eN, bX, aU, eO, eP, lV, eQ, aV, bY, lW, eR, F, eS, eT int32
	var k, s, eU, bZ, aq, eV, eW, ar, b0, lX, eX, lY, eY, b1, b2, aW int32
	var eZ, e0, e1, aX, b3, aY, lZ, e2, as, e3, e4, l3, e5, e6, l4, e7 int32
	var b4, l5, l6, e8, b5, e9, fa, at, fb, l7, l8, b6, b7, b8, l9, fc int32
	var ma, au, mb, fd, fe, ff, fg, aZ, mc, b9, ca, md, fh, fi, me, a0 int32
	var fj, mf, fk, fl, mg, fm, fn, cb, cc, G, a1, fo, fp, fq, cd, mh int32
	var mi, mj, mk, ml, mm, fr, fs, ft, mn, mo, fu, fv, fw, mp, ce, mq int32
	var av, fx, a2, fy, mr, fz, aw, cf, ms, fA, mt, fB, fC, mu, fD, a3 int32
	var mv, cg, ch, a4, fE, fF, mw, a5, ci, a6, mx, fG, ax, fH, fI, my int32
	var fJ, fK, mz, fL, cj, mA, mB, fM, ck, fN, fO, ay, fP, mC, mD, cl int32
	var cm, cn, mE, fQ, mF, az, mG, fR, fS, fT, fU, a7, mH, co, cp, mI int32
	var fV, fW, mJ, a8, fX, mK, fY, fZ, mL, f0, f1, cq, cr, H, mM, mN int32
	var a9, f2, cs, ct, mO, mP, mQ, mR, mS, mT, f3, f4, f5, mU, mV, g int32
	var mW, f6, mX, f7, f8, mY, mZ, m0, m1, m2, m3, m4, f9, m5, m6, m7 int32
	var ga, m8, m9, na, nb, nc, nd, gb, ne, nf, ng, nh, gc, ba, ni, bb int32
	var bc, gd, ge, gf, aA, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm, Q int32
	var t, gn, cx, nj, nk, nl, nm, nn, I, no, cy, R, np, nq, nr, gp int32
	var S, ns, nt, nu, gq, nv, nw, T, bd, nx, o, ny, nz, nA, nB, nC int32
	var nD, gr, gs, cz, nE, nF, nG, nH, nI, nJ, gt, cA, gu, U, be, cB int32
	var gv, gw, gx, gy, gz, cC, aB, cD, gA, gB, gC, gD, cE, bf, aC, gE int32
	var gF, gG, cF, cG, gH, gI, gJ, gK, gL, cH, bg, gM, gN, nK, gO, bh int32
	var cI, nL, gP, cJ, gQ, gR, aD, gS, gT, h, cK, gU, l, V, bi, nM int32
	var cL, aE, gV, gW, gX, gY, bj, gZ, nN, nO, g0, g1, aF, cM, nP, g2 int32
	var nQ, g3, g4, nR, g5, bk, nS, cN, cO, bl, g6, g7, nT, bm, cP, bn int32
	var nU, g8, aG, g9, ha, nV, hb, hc, nW, hd, cQ, nX, nY, he, cR, hf int32
	var hg, aH, hh, nZ, n0, cS, cT, cU, n1, hi, n2, W, n3, hj, n4, n5 int32
	var n6, bo, cV, n7, n8, hk, hl, hm, hn, ho, bp, n9, cW, cX, oa, hp int32
	var hq, ob, hr, bq, oc, hs, ht, od, hu, hv, cY, hw, oe, of, og, oh int32
	var hx, oi, oj, ok, ol, hy, om, on, oo, op, hz, oq, or, os, f, br int32
	var J, ot, cZ, c0, ou, ov, ow, hA, X, u, hB, c1, ox, oy, oz, oA int32
	var oB, Y, bs, oC, p, oD, oE, oF, oG, oH, hC, hD, c2, oI, oJ, oK int32
	var c3, oL, oM, oN, c4, Z, bt, oO, c5, aI, hE, hF, hG, hH, bu, hI int32
	var oP, oQ, hJ, hK, aJ, c6, oR, hL, oS, hM, hN, oT, hO, bv, oU, c7 int32
	var c8, bw, hP, hQ, oV, bx, c9, by, oW, hR, aK, hS, hT, oX, hU, hV int32
	var oY, hW, da, oZ, o0, hX, db, hY, hZ, aL, h0, o1, o2, dc, dd, de int32
	var o3, h1, o4, aa, o5, h2, o6, o7, o8, bz, df, o9, pa, h3, h4, h5 int32
	var h6, h7, bA, pb, dg, dh, pc, h8, h9, pd, ia, bB, pe, ib, ic, pf int32
	var id, ie, di, ig, pg, ph, pi, ih, pj, pk, ii, pl, pm, pn, ij, y int32
	var K, ab, bC, ik, dj, dk, po, pp, pq, pr, ps, pt, il, im, in, pu int32
	var pv, i, pw, io, px, ip, iq, py, pz int32
	var bD, L, N, ac, pA, ir, pB, is, pC, aM, ad, it, pD, bE, pE, bF float64
	var pF, iu, bG, pG, bH, v, pH, O, bI, ae, q, dl, pI, iv, pJ, iw float64
	var ix, iy, pK, iz, z, pL, aN, af, pM, pN, pO, pP, iA, iB, ag, dm float64
	var pQ, iC, pR, iD, pS, iE, pT, iF, pU, dn, A, pV, aO, ah, pW, pX float64
	var pY, iG, do, pZ, iH, p0 float64
	n = 0
	lU = m.G0
	b = lU - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = base.I32_wrap_i64(d)
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(bD)
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(aP)
	if e != 7 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if aS&-129 != 67 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(L)
	ew = 2147483647
	if uint32(r) < uint32(ew) {
		goto aJ
	}
	P = ew
aK:
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if aS != 67 {
		goto aL
	}
	ex = 1
	ey = bR << (uint(ex) % 32)
	if ex <= ey {
		goto aM
	}
	F = 374761393
k:
	eS = (int32(uint32(F)>>15) ^ F) * -2048144777
	eT = (int32(uint32(eS)>>13) ^ eS) * -1028477379
	k = int32(uint32(eT)>>16) ^ eT
	s = c + j
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	switch eU {
	case 0:
		goto aN
	case 1:
		goto e
	default:
	}
	fd = *(*int32)(unsafe.Add(a, _consts[52]))
	fe = eU * 24
	ff = fd + fe
	fg = c + ff
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if 11 < uint32(aZ) {
		goto aO
	}
	if aZ == 0 {
		goto e
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	b9 = 0
	ca = c + mc + 8
aP:
	md = *(*int32)(unsafe.Add(a, uint32(ca)))
	if md == k {
		goto aQ
	}
	fh = b9 + 1
	if aZ == fh {
		goto e
	}
	b9 = fh
	ca = ca + 12
	goto aP
b:
	m.G0 = b + 1712
	return
i:
	if e == 9 {
		goto aR
	}
	if e != 33 {
		goto aS
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		ak = d
		bF = bE
		goto G
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		ak = d
		bF = bE
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	dC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dD
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jc
	Fn795(m, b+1664, b+1104, b+1088)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	ak = jd
	bF = pE
G:
	f9 = base.I32_wrap_i64(ak)
	if f9 != 5 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bF
H:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dF
	ji = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dE
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jl
	Fn796(m, l0, b+1056, b+1040, b+1024)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto b
aJ:
	P = r
	goto aK
aL:
	bX = P + bR
	if bR < 4 {
		aV = P
		bY = 374761393
		goto aU
	}
	aU = P
	eO = 374761393
aV:
	eP = aU + 4
	lV = *(*int32)(unsafe.Add(a, uint32(c+4+aU)))
	eQ = base.I32_rotl(lV*-1028477379+eO, int32(17)) * 668265263
	if aU+8 <= bX {
		aU = eP
		eO = eQ
		goto aV
	}
	aV = eP
	bY = eQ
aU:
	if bX == aV {
		F = bY
		goto k
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+aV)+4))
	eR = -1
	F = base.I32_rotl(lW&int32(int64(eR<<(uint((bX-aV)<<3)%32))^int64(eR))*-1028477379+bY, int32(17)) * 668265263
	goto k
aM:
	ez = ey + P
	eA = 0
	eB = eA
	bS = eA
	bT = 374761393
	ao = P + 2
aW:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao+2))))
	eD = int32(int64(eC&255<<(uint(bS)%32)) | int64(eB))
	eE = bS + 8
	if eE != 32 {
		bU = eD
		aT = eE
		ap = bT
		goto aX
	}
	eF = 0
	bU = eF
	aT = eF
	ap = base.I32_rotl(eD*-1028477379+bT, int32(17)) * 668265263
aX:
	eG = int32(uint32(eC) >> 8)
	if eG == 0 {
		bV = bU
		bW = aT
		goto aY
	}
	eH = int32(int64(eG<<(uint(aT)%32)) | int64(bU))
	eI = aT + 8
	if eI == 32 {
		goto aZ
	}
	bV = eH
	bW = eI
aY:
	if ez <= ao {
		goto a0
	}
	eL = bV
	eM = bW
	eN = ap
a1:
	eB = eL
	bS = eM
	bT = eN
	ao = ao + 2
	goto aW
a0:
	if bW == 0 {
		F = ap
		goto k
	}
	F = base.I32_rotl(bV*-1028477379+ap, int32(17)) * 668265263
	goto k
aZ:
	eJ = base.I32_rotl(eH*-1028477379+ap, int32(17)) * 668265263
	eK = 0
	if ao < ez {
		eL = eK
		eM = eK
		eN = eJ
		goto a1
	}
	F = eJ
	goto k
e:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fw != 7 {
		goto a2
	}
	mp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mp != 0 {
		goto i
	}
	du = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
v:
	iO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iP
	G = cc + -1
	pA = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a1 = c + base.I32_trunc_sat_f64_u(pA)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if fo != 0 {
		goto a3
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fq = G * 20
	cd = c + fp + fq
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(cd+16))))
	if mh&1 == 0 {
		goto a4
	}
	fr = fp
	fs = fq + 8
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	ft = *(*int32)(unsafe.Add(a, uint32(c+fs+fr)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ft)
	if ft != 0 {
		goto a6
	}
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
I:
	if cb == 0 {
		goto e
	}
	cc = cb
	goto v
J:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto a7
	}
	fm = 2147483647
a8:
	if base.F64_ne(ac, ac) != 0 {
		goto a9
	}
	fn = fm
ba:
	cb = fn
	goto I
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if eV&8 != 0 {
		goto bb
	}
	eW = bZ * 20
	if eW < 1 {
		goto e
	}
	ar = aq
bc:
	b0 = c + ar
	lX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lX != k {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if eX == r {
		au = ar
		goto p
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(b0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dp
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	lY = Fn1850(m, b+1392, b+1376)
	a = m.M
	if lY != 0 {
		au = ar
		goto p
	}
bd:
	eY = ar + 20
	if eY < eW+aq {
		ar = eY
		goto bc
	}
	goto e
p:
	if au == 0 {
		goto e
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = base.F64_add(base.F64_div(base.F64_convert_i32_s(au-mb), float64(20)), float64(1))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cb = base.I32_trunc_sat_f64_s(ac)
	goto I
bb:
	if eV&32 == 0 {
		goto be
	}
	b1 = c + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	aW = b2 & 31
	eZ = int32(1) << (uint(b2) % 32)
	if eZ < 16 {
		aX = 0
		goto K
	}
	if 15 < uint32(aW) {
		goto bf
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
bg:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aX = base.I32_trunc_sat_f64_s(N)
K:
	b3 = int32(int64(b1) + int64(int32(20)<<(uint(b2)%32)))
	if aX == 0 {
		goto bh
	}
	base.MemoryFill(m, b3, int32(0), aX)
bh:
	if bZ < 1 {
		goto bi
	}
	aY = 0
bj:
	lZ = *(*int32)(unsafe.Add(a, uint32(b1+aY*20)))
	e2 = lZ
bk:
	as = e2 & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if eZ < 32769 {
		goto bl
	}
	e3 = 2
	e4 = b3 + int32(uint32(as)>>(uint(e3)%32))*20 + as<<(uint(e3)%32)&12
	l3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if l3 != 0 {
		goto M
	}
	e5 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	b4 = e5
bm:
	if b4 != bZ {
		aY = b4
		goto bj
	}
bi:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	l6 = l5 & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(l6)
be:
	e8 = c + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+19)))
	e9 = int32(int64(e8) + int64(int32(20)<<(uint(b5)%32)))
	fa = k
bn:
	at = fa & int32(int64(int32(2)<<(uint(b5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b5)%32) < 32769 {
		goto bo
	}
	fb = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(e9+int32(uint32(at)>>(uint(fb)%32))*20+at<<(uint(fb)%32)&12)))
	b6 = l7
bp:
	if b6 == 0 {
		goto e
	}
	b7 = aq + -20 + b6*20
	b8 = c + b7
	l9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if l9 != k {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if fc == r {
		au = b7
		goto p
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iL
	ma = Fn1850(m, b+1424, b+1408)
	a = m.M
	if ma != 0 {
		au = b7
		goto p
	}
bq:
	fa = at + 1
	goto bn
L:
	if base.F64_lt(N, float64(0)) != 0 {
		goto br
	}
	e0 = 2147483647
bs:
	if base.F64_ne(N, N) != 0 {
		goto bt
	}
	e1 = e0
bu:
	aX = e1
	goto K
bf:
	N = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto bg
br:
	e0 = -2147483648
	goto bs
bt:
	e1 = 0
	goto bu
bv:
	e7 = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(e7)
	b4 = e7
	goto bm
M:
	e2 = as + 1
	goto bk
bl:
	e6 = b3 + as>>3*20 + as<<1&14
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if l4 == 0 {
		goto bv
	}
	goto M
bo:
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+at>>3*20+at<<1&14))))
	b6 = l8
	goto bp
N:
	mf = *(*int32)(unsafe.Add(a, uint32(c+fj+fe)+8))
	fk = c + mf + a0*12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == r {
		cc = a0
		goto v
	}
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(fk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fl)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dr
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iN
	mg = Fn1850(m, b+1360, b+1344)
	a = m.M
	if mg == 0 {
		goto e
	}
	cc = a0
	goto v
aQ:
	a0 = b9 + 1
	fj = fd
	goto N
aO:
	fi = Fn942(m, ff, aZ, k)
	a = m.M
	if fi == 0 {
		goto e
	}
	me = *(*int32)(unsafe.Add(a, _consts[52]))
	a0 = fi
	fj = me
	goto N
a7:
	fm = -2147483648
	goto a8
a9:
	fn = 0
	goto ba
bw:
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fu = c + mo
	fv = G << 3
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(fu+G+fv&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iW
	pB = *(*float64)(unsafe.Add(a, uint32(fu+fv+G&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pB
	goto b
a4:
	ir = *(*float64)(unsafe.Add(a, uint32(cd)+8))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+17)))
	if ai != 58 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dt
	Fn1847(m, b+1696, b+1296)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
a3:
	mi = 0
	mj = *(*int32)(unsafe.Add(a, _consts[52]))
	mk = *(*int32)(unsafe.Add(a, uint32(c+mj+fo*24)+8))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c+mk+G*12+16))))
	if ml&1 == mi {
		goto bw
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	fr = mm
	fs = G<<3 + G&-8 + 8
	goto a5
a6:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iT
	Fn1170(m, l0, b+1328, b+1312)
	a = m.M
	mn = m.ExcPending
	if mn == 0 {
		goto b
	}
a:
	return
bx:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l0))) = ir
	goto b
a2:
	if k == 212292208 {
		goto i
	}
	if fw != 0 {
		goto i
	}
	ce = Fn663(m)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	is = base.F64_convert_i32_u(ce)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = is
	if ce == 0 {
		goto f
	}
	av = c + ce
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	switch fx {
	case 0:
		goto by
	case 1:
		goto f
	default:
	}
	fR = *(*int32)(unsafe.Add(a, _consts[52]))
	fS = fx * 24
	fT = fR + fS
	fU = c + fT
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if 11 < uint32(a7) {
		goto bz
	}
	if a7 == 0 {
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	co = 0
	cp = c + mH + 8
bA:
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mI == k {
		goto bB
	}
	fV = co + 1
	if a7 != fV {
		co = fV
		cp = cp + 12
		goto bA
	}
f:
	mY = Fn663(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+mY)+5)))
	m1 = Fn663(m)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if m0 == 0 {
		goto bC
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c+m1)+8))
	if m3 != 0 {
		goto i
	}
bC:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	goto b
w:
	H = cr + -1
	mM = Fn663(m)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	a9 = c + mM
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+6)))
	if f2 != 0 {
		goto bD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ct = H * 20
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cs+ct+16))))
	if mO&1 == 0 {
		goto bE
	}
	f3 = cs
	f4 = ct + 8
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(c+f4+f3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(f5)
	if f5 != 0 {
		goto bG
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto b
O:
	if cq == 0 {
		goto f
	}
	cr = cq
	goto w
P:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bH
	}
	f0 = 2147483647
bI:
	if base.F64_ne(ad, ad) != 0 {
		goto bJ
	}
	f1 = f0
bK:
	cq = f1
	goto O
by:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = is
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if fy&8 != 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	fz = mr * 20
	if fz < 1 {
		goto f
	}
	aw = a2
bM:
	cf = c + aw
	ms = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ms != k {
		goto bN
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	if fA == r {
		az = aw
		goto q
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(cf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iY
	mt = Fn1850(m, b+1232, b+1216)
	a = m.M
	if mt != 0 {
		az = aw
		goto q
	}
bN:
	fB = aw + 20
	if fB < fz+a2 {
		aw = fB
		goto bM
	}
	goto f
q:
	if az == 0 {
		goto f
	}
	mG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ad = base.F64_add(base.F64_div(base.F64_convert_i32_s(az-mG), float64(20)), float64(1))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto P
	}
	cq = base.I32_trunc_sat_f64_s(ad)
	goto O
bL:
	if fy&32 == 0 {
		goto bO
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i0
	fC = b + 1696
	mu = 0
	fD = *(*int32)(unsafe.Add(a, _consts[5]))
	pC = *(*float64)(unsafe.Add(a, uint32(b+1280)))
	a3 = fD + base.I32_trunc_sat_f64_u(pC)
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cg = fD + mv
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	a4 = ch & 31
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	fF = int32(1) << (uint(ch) % 32)
	if fF < 16 {
		a5 = mu
		goto Q
	}
	if 15 < uint32(a4) {
		goto bP
	}
	aM = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
bQ:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto R
	}
	a5 = base.I32_trunc_sat_f64_s(aM)
Q:
	ci = int32(int64(cg) + int64(int32(20)<<(uint(ch)%32)))
	if a5 == 0 {
		goto bR
	}
	base.MemoryFill(m, ci, int32(0), a5)
bR:
	if fE < 1 {
		goto bS
	}
	a6 = 0
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(cg+a6*20)))
	fG = mx
bU:
	ax = fG & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if fF < 32769 {
		goto bV
	}
	fH = 2
	fI = ci + int32(uint32(ax)>>(uint(fH)%32))*20 + ax<<(uint(fH)%32)&12
	my = *(*int32)(unsafe.Add(a, uint32(fI)))
	if my != 0 {
		goto S
	}
	fJ = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	cj = fJ
bW:
	if cj != fE {
		a6 = cj
		goto bT
	}
bS:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(fC))) = dw
	*(*int64)(unsafe.Add(a, uint32(fC)+8)) = dw
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	mB = mA & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(mB)
bO:
	fM = c + a2
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+19)))
	fN = int32(int64(fM) + int64(int32(20)<<(uint(ck)%32)))
	fO = k
bX:
	ay = fO & int32(int64(int32(2)<<(uint(ck)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ck)%32) < 32769 {
		goto bY
	}
	fP = 2
	mC = *(*int32)(unsafe.Add(a, uint32(fN+int32(uint32(ay)>>(uint(fP)%32))*20+ay<<(uint(fP)%32)&12)))
	cl = mC
bZ:
	if cl == 0 {
		goto f
	}
	cm = a2 + -20 + cl*20
	cn = c + cm
	mE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if mE != k {
		goto b0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fQ == r {
		az = cm
		goto q
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dx
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i2
	mF = Fn1850(m, b+1264, b+1248)
	a = m.M
	if mF != 0 {
		az = cm
		goto q
	}
b0:
	fO = ay + 1
	goto bX
R:
	mw = Fn1747(m, aM)
	a = m.M
	a5 = mw
	goto Q
bP:
	aM = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto bQ
b1:
	fL = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	cj = fL
	goto bW
S:
	fG = ax + 1
	goto bU
bV:
	fK = ci + ax>>3*20 + ax<<1&14
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if mz == 0 {
		goto b1
	}
	goto S
bY:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(fN+ay>>3*20+ay<<1&14))))
	cl = mD
	goto bZ
T:
	mK = *(*int32)(unsafe.Add(a, uint32(c+fX+fS)+8))
	fY = c + mK + a8*12
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == r {
		cr = a8
		goto w
	}
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(fY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i4
	mL = Fn1850(m, b+1200, b+1184)
	a = m.M
	if mL == 0 {
		goto f
	}
	cr = a8
	goto w
bB:
	a8 = co + 1
	fX = fR
	goto T
bz:
	fW = Fn942(m, fT, a7, k)
	a = m.M
	if fW == 0 {
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[52]))
	a8 = fW
	fX = mJ
	goto T
bH:
	f0 = -2147483648
	goto bI
bJ:
	f1 = 0
	goto bK
b2:
	mX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f7 = c + mX
	f8 = H << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(f7+H+f8&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
	pD = *(*float64)(unsafe.Add(a, uint32(f7+f8+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = pD
	goto b
bE:
	mV = m.G0
	g = mV - 48
	m.G0 = g
	mW = *(*int32)(unsafe.Add(a, _consts[5]))
	f6 = mW + (cs + ct)
	it = *(*float64)(unsafe.Add(a, uint32(f6)+8))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f6)+17)))
	if aj != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = it
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aj
	dA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dA
	*(*int64)(unsafe.Add(a, uint32(g))) = dA
	Fn1847(m, g+32, g)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
b4:
	m.G0 = g + 48
	goto b
bD:
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[52]))
	mR = *(*int32)(unsafe.Add(a, uint32(c+mQ+f2*24)+8))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c+mR+H*12+16))))
	if mS&1 == mP {
		goto b2
	}
	mT = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	f3 = mT
	f4 = H<<3 + H&-8 + 8
	goto bF
bG:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i8
	Fn1170(m, l0, b+1168, b+1152)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto b
b3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = it
	goto b4
U:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lT
	goto b
x:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lR
	goto U
V:
	lM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lP
	Fn584(m, b+1472, b+80, b+64)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto x
g:
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gt == 5 {
		h = 0
		goto W
	}
	pK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = base.I32_trunc_sat_f64_u(pK)
	gu = 2147483647
	if uint32(cA) < uint32(gu) {
		goto b5
	}
	U = gu
b6:
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = *(*int32)(unsafe.Add(a, uint32(be+cA)))
	if gt != 67 {
		goto b7
	}
	gv = 1
	gw = cB << (uint(gv) % 32)
	if gv <= gw {
		goto b8
	}
	aD = 374761393
y:
	gS = (int32(uint32(aD)>>15) ^ aD) * -2048144777
	gT = (int32(uint32(gS)>>13) ^ gS) * -1028477379
	h = int32(uint32(gT)>>16) ^ gT
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = B
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kg
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aR
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = B
	cK = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(B) != 7 {
		goto c
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	gU = base.I32_trunc_sat_f64_u(iz)
	if gU == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	V = l + gU
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	if bi != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = iz
	nM = *(*int32)(unsafe.Add(a, uint32(V)))
	cL = nM * 20
	aE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gV = cL + aE
	if base.I32_wrap_i64(w) != 5 {
		goto ca
	}
	if cL < 1 {
		goto c
	}
	gW = base.I32_trunc_sat_f64_u(z)
	gX = 2147483647
	if uint32(gW) < uint32(gX) {
		goto cb
	}
	gY = gX
cc:
	bj = aE
cd:
	gZ = l + bj
	nN = *(*int32)(unsafe.Add(a, uint32(gZ+4)))
	if nN != gY {
		goto ce
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+18))))
	if nO&255 == 5 {
		W = bj
		goto l
	}
ce:
	g0 = bj + 20
	if g0 < gV {
		bj = g0
		goto cd
	}
c:
	if cK != 7 {
		goto cf
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kq
	hw = base.I32_wrap_i64(d7)
	if hw == 7 {
		goto X
	}
	if hw != 33 {
		goto cg
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ks
	Fn799(m, b+1680, b+592)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
Y:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kw
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bJ
	if base.I32_wrap_i64(bJ) != 0 {
		am = bJ
		goto Z
	}
	oj = Fn663(m)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(oj)
	am = 7
Z:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if am != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(iB) != 0 {
		goto aa
	}
ch:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	goto b
ci:
	Fn1758(m, 42, 2872)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aS != 7 {
		al = d
		bH = bG
		goto ac
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		al = d
		bH = bG
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	dI = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dJ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jt
	Fn795(m, b+1664, b+976, b+960)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	al = ju
	bH = pG
ac:
	gb = base.I32_wrap_i64(al)
	if gb != 5 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bH
ad:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jA
	if 11 < uint32(e+-80) {
		goto ck
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB&4294967167 == 67 {
		goto cl
	}
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dK
cm:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jE
	if base.I32_wrap_i64(aQ) != 1 {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	if aQ == 1 {
		O = v
		goto cn
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	Fn489(m, b+1696, b+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	pH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	O = pH
cn:
	if base.F64_gt(O, float64(0)) == 0 {
		goto ae
	}
	if base.F64_le(O, float64(2.147483647e+09)) == 0 {
		goto ae
	}
	if base.F64_eq(O, base.F64_trunc(O)) != 0 {
		goto co
	}
ae:
	if base.F64_ne(base.F64_sub(O, base.F64_trunc(O)), float64(0)) != 0 {
		goto z
	}
co:
	bI = float64(0)
	nh = 0
	gc = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = gc + j
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(gc+(ni-bb)+-4)))
	if bc < nh {
		q = bI
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if -1 < gd {
		cw = gd
		goto af
	}
	if 83 <= uint32(e) {
		goto cp
	}
	aA = 1
A:
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if -1 < cu {
		goto cq
	}
	if bc < bb {
		q = bI
		goto r
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bc-bb), base.F64_convert_i32_u(aA)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	cv = base.I32_trunc_sat_f64_s(ae)
cr:
	if cv < 0 {
		q = bI
		goto r
	}
	cw = cv
af:
	q = base.F64_convert_i32_u(cw)
r:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	gk = base.I32_trunc_sat_f64_s(q)
cs:
	if base.F64_ge(v, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(v, base.F64_convert_i32_s(gk)) == 0 {
		goto z
	}
	gl = e & 255
	switch gl + -67 {
	case 0:
		goto V
	case 1, 2, 3, 4:
		goto ct
	case 5:
		goto cu
	default:
	}
	if gl == 195 {
		goto V
	}
ct:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn789(m, b+1472, b+16, b)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto x
ai:
	pF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	js = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	iu = pF
	B = js
	goto ab
cv:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jr
	Fn993(m, b+1680, b+1008)
	a = m.M
	goto ai
B:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	Fn797(m, b+1680, b+992)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto ai
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	goto B
aS:
	if e != 7 {
		goto cw
	}
	if j != 0 {
		iu = bD
		B = aP
		goto ab
	}
	Fn1758(m, 42, 2872)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if d&4294967167 != 67 {
		goto C
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ga = m7 + j
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+20)))
	if m8&255 != 0 {
		goto C
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dG
	dH = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dH
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	m9 = Fn1850(m, b+1136, b+1120)
	a = m.M
	if m9 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	na = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(na)
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bF
	if f9&-129 == 67 {
		je = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jf
		goto H
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jh
	Fn694(m, b+1680, b+1072)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto H
cw:
	if e == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bD
	if uint32(e+-38) < 11 {
		goto B
	}
	switch e + -6 {
	case 0, 3:
		goto B
	default:
		goto cv
	}
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bH
	if gb&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jw
		goto ad
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jy
	Fn694(m, b+1680, b+944)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto ad
ck:
	switch e + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto cx
	default:
	}
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	goto g
cl:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jD
	Fn1071(m, b+1696, b+752)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto cm
z:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dN
	goto U
cp:
	if !(85 <= uint32(e)) {
		aA = 2
		goto A
	}
	if !(87 <= uint32(e)) {
		aA = 4
		goto A
	}
	if e == 90 {
		goto cy
	}
	ge = 8
cz:
	if e == 89 {
		goto cA
	}
	gf = ge
cB:
	aA = gf
	goto A
cy:
	ge = 4
	goto cz
cA:
	gf = 2
	goto cB
ag:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto cC
	}
	gg = 2147483647
cD:
	if base.F64_ne(ae, ae) != 0 {
		goto cE
	}
	gh = gg
cF:
	cv = gh
	goto cr
cq:
	if cu*aA+bb <= bc {
		cw = cu
		goto af
	}
	q = bI
	goto r
cC:
	gg = -2147483648
	goto cD
cE:
	gh = 0
	goto cF
ah:
	if base.F64_lt(q, float64(0)) != 0 {
		goto cG
	}
	gi = 2147483647
cH:
	if base.F64_ne(q, q) != 0 {
		goto cI
	}
	gj = gi
cJ:
	gk = gj
	goto cs
cG:
	gi = -2147483648
	goto cH
cI:
	gj = 0
	goto cJ
cu:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	Q = base.I32_trunc_sat_f64_u(v)
cK:
	if 2147483646 < uint32(Q) {
		goto ak
	}
	if base.F64_ne(v, base.F64_convert_i32_u(Q)) != 0 {
		goto ak
	}
	t = b + 1456
	gn = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = gn + j
	nj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(nj) <= uint32(Q) {
		goto cL
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(Q) < uint32(nk) {
		goto cM
	}
cL:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(t))) = dL
m:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jM
	goto x
aj:
	if base.F64_gt(v, float64(0)) != 0 {
		goto cN
	}
	gm = 0
cO:
	Q = gm
	goto cK
cN:
	gm = -1
	goto cO
ak:
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	Fn789(m, b+1456, b+48, b+32)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto m
cM:
	nl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	C = *(*int64)(unsafe.Add(a, uint32(gn+nl+Q<<3)))
	if C == 0 {
		dM = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dM
		*(*int64)(unsafe.Add(a, uint32(t))) = dM
		goto m
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = C
		goto m
	}
	if C&4398046511104 != 0 {
		Fn1739(m, t, C)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
D:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+j)))
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j6
	cz = Fn609(m, b+928)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if cz == -1 {
		goto cP
	}
	if cz < gs {
		goto cQ
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dU
s:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(d2) != 0 {
		goto cR
	}
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto g
	}
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*float64)(unsafe.Add(a, uint32(l0))) = iy
	goto b
cx:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jS
	I = Fn609(m, b+816)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if I == -1 {
		goto cS
	}
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	R = cy + j
	np = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(np) <= uint32(I) {
		goto g
	}
	nq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(nq) <= uint32(I) {
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jT = *(*int64)(unsafe.Add(a, uint32(cy+nr+I<<3)))
	if jT == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(j)
	dl = base.F64_convert_i32_s(I)
	if -1 < I {
		S = I
		goto cT
	}
	if base.F64_gt(dl, float64(0)) != 0 {
		goto cU
	}
	gp = 0
cV:
	S = gp
cT:
	if 2147483646 < uint32(S) {
		goto al
	}
	if base.F64_ne(dl, base.F64_convert_i32_u(S)) != 0 {
		goto al
	}
	ns = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ns) <= uint32(S) {
		goto cW
	}
	nt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(S) < uint32(nt) {
		goto cX
	}
cW:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
t:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jV
cY:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	goto b
cS:
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nw != 195 {
		goto g
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j2
	T = b + 1696
	bd = b + 768
	nx = m.G0
	o = nx - 48
	m.G0 = o
	ny = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if ny == 195 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
am:
	m.G0 = o + 48
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pJ, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nC = *(*int32)(unsafe.Add(a, _consts[5]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(nD)
	goto b
cU:
	gp = -1
	goto cV
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dl
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	Fn789(m, b+1504, b+800, b+784)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto cY
cX:
	nu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cy+nu+S<<3)))
	if D == 0 {
		dP = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dP
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dP
		goto t
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = D
		goto t
	}
	if D&4398046511104 != 0 {
		gq = b + 1696
		*(*int64)(unsafe.Add(a, uint32(gq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto t
cZ:
	nz = *(*int32)(unsafe.Add(a, _consts[5]))
	pI = *(*float64)(unsafe.Add(a, uint32(bd)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+base.I32_trunc_sat_f64_u(pI))))
	if nA != 6 {
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(T))) = 0
		goto am
	}
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = dR
	dS = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = dS
	j3 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = j4
	*(*int64)(unsafe.Add(a, uint32(o))) = dS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dR
	nB = Fn1850(m, o+16, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	if nB != 0 {
		goto c0
	}
	iv = float64(0)
c1:
	*(*float64)(unsafe.Add(a, uint32(T))) = iv
	goto am
c0:
	iv = float64(1)
	goto c1
cP:
	if base.I32_wrap_i64(dT) != 195 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iw
	nH = *(*int32)(unsafe.Add(a, uint32(gr+base.I32_trunc_sat_f64_u(iw))))
	if nH != 6 {
		goto E
	}
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kc
	d0 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	nI = Fn1850(m, b+848, b+832)
	a = m.M
	if nI == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(gs)
	goto s
cQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(j)
	ix = base.F64_convert_i32_s(cz)
	if e != 195 {
		goto c2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dW
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j8
	Fn584(m, b+1680, b+880, b+864)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto s
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ix
	dX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dX
	dY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dY
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ka
	Fn584(m, b+1680, b+912, b+896)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto s
E:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d1
	goto s
b5:
	U = cA
	goto b6
b7:
	cH = U + cB
	if cB < 4 {
		bh = U
		cI = 374761393
		goto c3
	}
	bg = U
	gM = 374761393
c4:
	gN = bg + 4
	nK = *(*int32)(unsafe.Add(a, uint32(be+4+bg)))
	gO = base.I32_rotl(nK*-1028477379+gM, int32(17)) * 668265263
	if bg+8 <= cH {
		bg = gN
		gM = gO
		goto c4
	}
	bh = gN
	cI = gO
c3:
	if cH == bh {
		cJ = cI
		goto c5
	}
	nL = *(*int32)(unsafe.Add(a, uint32(be+bh)+4))
	gP = -1
	cJ = base.I32_rotl(nL&int32(int64(gP<<(uint((cH-bh)<<3)%32))^int64(gP))*-1028477379+cI, int32(17)) * 668265263
c5:
	gQ = (int32(uint32(cJ)>>15) ^ cJ) * -2048144777
	gR = (int32(uint32(gQ)>>13) ^ gQ) * -1028477379
	h = int32(uint32(gR)>>16) ^ gR
	goto W
b8:
	gx = gw + U
	gy = 0
	gz = gy
	cC = gy
	aB = U + 2
	cD = 374761393
c6:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(be+aB+2))))
	gB = int32(int64(gA&255<<(uint(cC)%32)) | int64(gz))
	gC = cC + 8
	if gC != 32 {
		cE = gB
		bf = gC
		aC = cD
		goto c7
	}
	gD = 0
	cE = gD
	bf = gD
	aC = base.I32_rotl(gB*-1028477379+cD, int32(17)) * 668265263
c7:
	gE = int32(uint32(gA) >> 8)
	if gE == 0 {
		cF = cE
		cG = bf
		goto c8
	}
	gF = int32(int64(gE<<(uint(bf)%32)) | int64(cE))
	gG = bf + 8
	if gG == 32 {
		goto c9
	}
	cF = gF
	cG = gG
c8:
	if gx <= aB {
		goto da
	}
	gJ = cF
	gK = cG
	gL = aC
db:
	gz = gJ
	cC = gK
	aB = aB + 2
	cD = gL
	goto c6
da:
	if cG == 0 {
		aD = aC
		goto y
	}
	aD = base.I32_rotl(cF*-1028477379+aC, int32(17)) * 668265263
	goto y
c9:
	gH = base.I32_rotl(gF*-1028477379+aC, int32(17)) * 668265263
	gI = 0
	if aB < gx {
		gJ = gI
		gK = gI
		gL = gH
		goto db
	}
	aD = gH
	goto y
dc:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lL
	Fn796(m, l0, b+144, b+128, b+112)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto b
h:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ly
	K = y + -1
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	pZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bC = ab + base.I32_trunc_sat_f64_u(pZ)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if ik != 0 {
		goto dd
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dk = K * 20
	po = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dj+dk+16))))
	if po&1 == 0 {
		goto de
	}
	il = dk + 8
	im = dj
df:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 6
	in = *(*int32)(unsafe.Add(a, uint32(ab+il+im)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(in)
	if in != 0 {
		goto dg
	}
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto b
dh:
	y = cV + 1
	goto h
an:
	if cY != 0 {
		y = cY
		goto h
	}
	goto c
ao:
	if base.F64_lt(af, float64(0)) != 0 {
		goto di
	}
	hu = 2147483647
dj:
	if base.F64_ne(af, af) != 0 {
		goto dk
	}
	hv = hu
dl:
	cY = hv
	goto an
b9:
	if base.I32_wrap_i64(w) != 5 {
		goto dm
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if hj == 0 {
		goto c
	}
	n4 = 0
	n5 = *(*int32)(unsafe.Add(a, _consts[52]))
	n6 = *(*int32)(unsafe.Add(a, uint32(l+n5+bi*24)+8))
	bo = n6 + l + 17
	cV = n4
dn:
	n7 = *(*int32)(unsafe.Add(a, uint32(bo+-5)))
	if n7 != base.I32_trunc_sat_f64_u(z) {
		goto do
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if n8&255 == 5 {
		goto dh
	}
do:
	hk = cV + 1
	if hj != hk {
		bo = bo + 12
		cV = hk
		goto dn
	}
	goto c
l:
	if W == 0 {
		goto c
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(W-n3), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	cY = base.I32_trunc_sat_f64_s(af)
	goto an
ca:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if g1&8 != 0 {
		goto dp
	}
	if cL < 1 {
		goto c
	}
	aF = aE
dq:
	cM = l + aF
	nP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if nP != h {
		goto dr
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	if g2 == base.I32_trunc_sat_f64_u(z) {
		W = aF
		goto l
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(g2)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d3
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kj
	nQ = Fn1850(m, b+656, b+640)
	a = m.M
	if nQ != 0 {
		W = aF
		goto l
	}
dr:
	g3 = aF + 20
	if g3 < gV {
		aF = g3
		goto dq
	}
	goto c
cb:
	gY = gW
	goto cc
dp:
	if g1&32 == 0 {
		goto ds
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kl
	g4 = b + 1696
	nR = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	pL = *(*float64)(unsafe.Add(a, uint32(b+704)))
	bk = g5 + base.I32_trunc_sat_f64_u(pL)
	nS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = g5 + nS
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+19)))
	bl = cO & 31
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	g7 = int32(1) << (uint(cO) % 32)
	if g7 < 16 {
		bm = nR
		goto ap
	}
	if 15 < uint32(bl) {
		goto dt
	}
	aN = base.F64_convert_i32_u(int32(5) << (uint(bl) % 32))
du:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bm = base.I32_trunc_sat_f64_s(aN)
ap:
	cP = int32(int64(cN) + int64(int32(20)<<(uint(cO)%32)))
	if bm == 0 {
		goto dv
	}
	base.MemoryFill(m, cP, int32(0), bm)
dv:
	if g6 < 1 {
		goto dw
	}
	bn = 0
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(cN+bn*20)))
	g8 = nU
dy:
	aG = g8 & int32(int64(int32(2)<<(uint(bl)%32))+int64(int32(-1)))
	if g7 < 32769 {
		goto dz
	}
	g9 = 2
	ha = cP + int32(uint32(aG)>>(uint(g9)%32))*20 + aG<<(uint(g9)%32)&12
	nV = *(*int32)(unsafe.Add(a, uint32(ha)))
	if nV != 0 {
		goto ar
	}
	hb = bn + 1
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	cQ = hb
dA:
	if cQ != g6 {
		bn = cQ
		goto dx
	}
dw:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(g4))) = d4
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = d4
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	nY = nX & 223
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(nY)
ds:
	he = l + aE
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(he)+19)))
	hf = int32(int64(he) + int64(int32(20)<<(uint(cR)%32)))
	hg = h
dB:
	aH = hg & int32(int64(int32(2)<<(uint(cR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cR)%32) < 32769 {
		goto dC
	}
	hh = 2
	nZ = *(*int32)(unsafe.Add(a, uint32(hf+int32(uint32(aH)>>(uint(hh)%32))*20+aH<<(uint(hh)%32)&12)))
	cS = nZ
dD:
	if cS == 0 {
		goto c
	}
	cT = aE + -20 + cS*20
	cU = l + cT
	n1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if n1 != h {
		goto dE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hi == base.I32_trunc_sat_f64_u(z) {
		W = cT
		goto l
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d5
	km = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kn
	n2 = Fn1850(m, b+688, b+672)
	a = m.M
	if n2 != 0 {
		W = cT
		goto l
	}
dE:
	hg = aH + 1
	goto dB
aq:
	nT = Fn1747(m, aN)
	a = m.M
	bm = nT
	goto ap
dt:
	aN = base.F64_convert_i32_s(int32(10) << (uint(bl) % 32))
	goto du
dF:
	hd = bn + 1
	*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(hd)
	cQ = hd
	goto dA
ar:
	g8 = aG + 1
	goto dy
dz:
	hc = cP + aG>>3*20 + aG<<1&14
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	if nW == 0 {
		goto dF
	}
	goto ar
dC:
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(hf+aH>>3*20+aH<<1&14))))
	cS = n0
	goto dD
dm:
	if bi == 1 {
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[52]))
	hm = bi * 24
	hn = hl + hm
	ho = l + hn
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ho)+6)))
	if 11 < uint32(bp) {
		goto dG
	}
	if bp == 0 {
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	cW = l + n9 + 8
	cX = 0
dH:
	oa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if oa == h {
		goto dI
	}
	hp = cX + 1
	if bp != hp {
		cW = cW + 12
		cX = hp
		goto dH
	}
	goto c
as:
	oc = *(*int32)(unsafe.Add(a, uint32(l+hr+hm)+8))
	hs = l + oc + bq*12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht == base.I32_trunc_sat_f64_u(z) {
		y = bq
		goto h
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(hs+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ht)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d6
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kp
	od = Fn1850(m, b+736, b+720)
	a = m.M
	if od == 0 {
		goto c
	}
	y = bq
	goto h
dI:
	hr = hl
	bq = cX + 1
	goto as
dG:
	hq = Fn942(m, hn, bp, h)
	a = m.M
	if hq == 0 {
		goto c
	}
	ob = *(*int32)(unsafe.Add(a, _consts[52]))
	hr = ob
	bq = hq
	goto as
di:
	hu = -2147483648
	goto dj
dk:
	hv = 0
	goto dl
aa:
	if h != 212292208 {
		goto at
	}
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ec
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kH
	ed = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	os = Fn1850(m, b+560, b+544)
	a = m.M
	if os == 0 {
		goto at
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
cf:
	if B == 0 {
		goto dJ
	}
	if B != 7 {
		goto au
	}
	pN = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(pN) != 0 {
		goto au
	}
dJ:
	Fn714(m, b+1616, cK)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
dK:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if ea == 0 {
		goto ch
	}
	am = ea
	goto Z
X:
	oh = *(*int32)(unsafe.Add(a, _consts[5]))
	pM = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hx = oh + base.I32_trunc_sat_f64_u(pM)
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(hx)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kv
	oi = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(oi)
	goto Y
cg:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ku
	Fn797(m, b+1696, b+576)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if og == 7 {
		goto X
	}
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d8
	goto Y
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d9
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kx
	hy = base.I32_wrap_i64(d9)
	if hy == 7 {
		goto av
	}
	if hy != 33 {
		goto dL
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kz
	Fn799(m, b+1680, b+624)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	pO = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bK = kA
	iA = pO
dM:
	if base.I32_wrap_i64(bK) == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = iA
dN:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kF
	goto dK
aw:
	Fn714(m, b+1696, cK)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto dN
av:
	op = *(*int32)(unsafe.Add(a, _consts[5]))
	pP = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hz = op + base.I32_trunc_sat_f64_u(pP)
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+5)))
	oq = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	bK = kD
	iA = base.F64_convert_i32_s(oq)
	goto dM
dL:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kC
	Fn797(m, b+1696, b+608)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if oo != 7 {
		goto aw
	}
	goto av
at:
	if base.I32_wrap_i64(am) == 33 {
		goto dc
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = am
	ag = iB
dO:
	br = base.I32_wrap_i64(bL)
	if br == 7 {
		bO = bL
		dn = ag
		goto ax
	}
	if br == 36 {
		goto dP
	}
	if br != 72 {
		goto j
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kL
	J = Fn609(m, b+448)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if J == -1 {
		goto dQ
	}
	cZ = base.I32_trunc_sat_f64_u(ag)
	c0 = f + cZ
	ou = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(ou) <= uint32(J) {
		goto j
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if uint32(ov) <= uint32(J) {
		goto j
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kM = *(*int64)(unsafe.Add(a, uint32(f+ow+J<<3)))
	if kM == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cZ)
	dm = base.F64_convert_i32_s(J)
	if -1 < J {
		X = J
		goto dR
	}
	if base.F64_gt(dm, float64(0)) != 0 {
		goto dS
	}
	hA = 0
dT:
	X = hA
dR:
	if 2147483646 < uint32(X) {
		goto ay
	}
	if base.F64_ne(dm, base.F64_convert_i32_u(X)) != 0 {
		goto ay
	}
	u = b + 1584
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	c1 = hB + cZ
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(ox) <= uint32(X) {
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if uint32(X) < uint32(oy) {
		goto dV
	}
dU:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(u))) = ee
n:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kR
	goto b
dW:
	y = df + 1
	goto h
F:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
ax:
	c4 = base.I32_trunc_sat_f64_u(dn)
	if bO != 7 {
		goto dX
	}
	if c4 == 0 {
		goto F
	}
dX:
	if c4 == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	Z = f + c4
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bt != 0 {
		goto dY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = dn
	oO = *(*int32)(unsafe.Add(a, uint32(Z)))
	c5 = oO * 20
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hE = c5 + aI
	if base.I32_wrap_i64(x) != 5 {
		goto dZ
	}
	if c5 < 1 {
		goto d
	}
	hF = base.I32_trunc_sat_f64_u(A)
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto d0
	}
	hH = hG
d1:
	bu = aI
d2:
	hI = f + bu
	oP = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	if oP != hH {
		goto d3
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+18))))
	if oQ&255 == 5 {
		aa = bu
		goto o
	}
d3:
	hJ = bu + 20
	if hJ < hE {
		bu = hJ
		goto d2
	}
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lh
	ig = base.I32_wrap_i64(eq)
	if ig == 7 {
		goto az
	}
	if ig != 33 {
		goto d4
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lj
	Fn799(m, b+1680, b+224)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
aA:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ln
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bP
	if base.I32_wrap_i64(bP) != 0 {
		bQ = bP
		goto d5
	}
	Fn714(m, b+1696, br)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lp
	pX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ii = base.I32_trunc_sat_f64_u(ag)
	if base.I32_trunc_sat_f64_u(pX) == ii {
		goto d6
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	bQ = lq
d5:
	if base.I32_wrap_i64(bQ) == 33 {
		goto d7
	}
	pY = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	es = bQ
	do = pY
	ij = base.I32_trunc_sat_f64_u(ag)
d8:
	if ij != base.I32_trunc_sat_f64_u(do) {
		bL = es
		ag = do
		goto dO
	}
	goto F
j:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k7
	Fn797(m, b+1696, b+384)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bN
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k8
	if bN == 0 {
		goto F
	}
	pU = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bO = bN
	dn = pU
	goto ax
dP:
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1624)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	pS = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 0
	hC = base.I32_trunc_sat_f64_u(pS)
	hD = *(*int32)(unsafe.Add(a, uint32(f+hC)))
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	c2 = Fn609(m, b+528)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if c2 == -1 {
		goto d9
	}
	if hD <= c2 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(hC)
	iE = base.F64_convert_i32_s(c2)
	if kW != 195 {
		goto ea
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 195
	c3 = b + 1648
eb:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k3
	Fn584(m, b+1552, b+512, b+496)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if oM != 0 {
		goto aB
	}
	pT = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	iF = pT
ec:
	if base.I32_trunc_sat_f64_u(iF) == 0 {
		goto j
	}
aB:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto b
dQ:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if oB != 195 {
		goto j
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	Y = b + 1696
	bs = b + 400
	oC = m.G0
	p = oC - 48
	m.G0 = p
	oD = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if oD == 195 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
aC:
	m.G0 = p + 48
	pR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(pR, float64(0)) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	oH = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(oH)
	goto b
dS:
	hA = -1
	goto dT
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dm
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kP
	Fn789(m, b+1584, b+432, b+416)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto n
dV:
	oz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	E = *(*int64)(unsafe.Add(a, uint32(hB+oz+X<<3)))
	if E == 0 {
		ef = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = ef
		*(*int64)(unsafe.Add(a, uint32(u))) = ef
		goto n
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = E
		goto n
	}
	if E&4398046511104 != 0 {
		Fn1739(m, u, E)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto n
ed:
	oE = *(*int32)(unsafe.Add(a, _consts[5]))
	pQ = *(*float64)(unsafe.Add(a, uint32(bs)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+base.I32_trunc_sat_f64_u(pQ))))
	if oF != 6 {
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		goto aC
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = eh
	ei = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ei
	kU = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(p))) = ei
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eh
	oG = Fn1850(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	if oG != 0 {
		goto ee
	}
	iC = float64(0)
ef:
	*(*float64)(unsafe.Add(a, uint32(Y))) = iC
	goto aC
ee:
	iC = float64(1)
	goto ef
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 67
	c3 = b + 1632
	goto eb
u:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	iF = float64(0)
	goto ec
d9:
	if base.I32_wrap_i64(bM) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iD
	oJ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iD))))
	if oJ != 6 {
		goto u
	}
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kZ
	ek = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	oK = Fn1850(m, b+480, b+464)
	a = m.M
	if oK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(hD)
	goto aB
aD:
	if di != 0 {
		y = di
		goto h
	}
	goto d
aE:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto eg
	}
	id = 2147483647
eh:
	if base.F64_ne(ah, ah) != 0 {
		goto ei
	}
	ie = id
ej:
	di = ie
	goto aD
dY:
	if base.I32_wrap_i64(x) != 5 {
		goto ek
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if h2 == 0 {
		goto d
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[52]))
	o8 = *(*int32)(unsafe.Add(a, uint32(f+o7+bt*24)+8))
	bz = f + 17 + o8
	df = o6
el:
	o9 = *(*int32)(unsafe.Add(a, uint32(bz+-5)))
	if o9 != base.I32_trunc_sat_f64_u(A) {
		goto em
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if pa&255 == 5 {
		goto dW
	}
em:
	h3 = df + 1
	if h2 != h3 {
		bz = bz + 12
		df = h3
		goto el
	}
	goto d
o:
	if aa == 0 {
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ah = base.F64_add(base.F64_div(base.F64_convert_i32_s(aa-o5), float64(20)), float64(1))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	di = base.I32_trunc_sat_f64_s(ah)
	goto aD
dZ:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hK&8 != 0 {
		goto en
	}
	if c5 < 1 {
		goto d
	}
	aJ = aI
eo:
	c6 = f + aJ
	oR = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oR != h {
		goto ep
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	if hL == base.I32_trunc_sat_f64_u(A) {
		aa = aJ
		goto o
	}
	em = int64(*(*uint8)(unsafe.Add(a, uint32(c6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = la
	oS = Fn1850(m, b+288, b+272)
	a = m.M
	if oS != 0 {
		aa = aJ
		goto o
	}
ep:
	hM = aJ + 20
	if hM < hE {
		aJ = hM
		goto eo
	}
	goto d
d0:
	hH = hF
	goto d1
en:
	if hK&32 == 0 {
		goto eq
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lc
	hN = b + 1696
	oT = 0
	hO = *(*int32)(unsafe.Add(a, _consts[5]))
	pV = *(*float64)(unsafe.Add(a, uint32(b+336)))
	bv = hO + base.I32_trunc_sat_f64_u(pV)
	oU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c7 = hO + oU
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+19)))
	bw = c8 & 31
	hP = *(*int32)(unsafe.Add(a, uint32(bv)))
	hQ = int32(1) << (uint(c8) % 32)
	if hQ < 16 {
		bx = oT
		goto aF
	}
	if 15 < uint32(bw) {
		goto er
	}
	aO = base.F64_convert_i32_u(int32(5) << (uint(bw) % 32))
es:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	bx = base.I32_trunc_sat_f64_s(aO)
aF:
	c9 = int32(int64(c7) + int64(int32(20)<<(uint(c8)%32)))
	if bx == 0 {
		goto et
	}
	base.MemoryFill(m, c9, int32(0), bx)
et:
	if hP < 1 {
		goto eu
	}
	by = 0
ev:
	oW = *(*int32)(unsafe.Add(a, uint32(c7+by*20)))
	hR = oW
ew:
	aK = hR & int32(int64(int32(2)<<(uint(bw)%32))+int64(int32(-1)))
	if hQ < 32769 {
		goto ex
	}
	hS = 2
	hT = c9 + int32(uint32(aK)>>(uint(hS)%32))*20 + aK<<(uint(hS)%32)&12
	oX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oX != 0 {
		goto aH
	}
	hU = by + 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	da = hU
ey:
	if da != hP {
		by = da
		goto ev
	}
eu:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(hN))) = en
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = en
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	o0 = oZ & 223
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(o0)
eq:
	hX = f + aI
	db = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+19)))
	hY = int32(int64(hX) + int64(int32(20)<<(uint(db)%32)))
	hZ = h
ez:
	aL = hZ & int32(int64(int32(2)<<(uint(db)%32))+int64(int32(-1)))
	if int32(1)<<(uint(db)%32) < 32769 {
		goto eA
	}
	h0 = 2
	o1 = *(*int32)(unsafe.Add(a, uint32(hY+int32(uint32(aL)>>(uint(h0)%32))*20+aL<<(uint(h0)%32)&12)))
	dc = o1
eB:
	if dc == 0 {
		goto d
	}
	dd = aI + -20 + dc*20
	de = f + dd
	o3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if o3 != h {
		goto eC
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if h1 == base.I32_trunc_sat_f64_u(A) {
		aa = dd
		goto o
	}
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(de)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(h1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eo
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = le
	o4 = Fn1850(m, b+320, b+304)
	a = m.M
	if o4 != 0 {
		aa = dd
		goto o
	}
eC:
	hZ = aL + 1
	goto ez
aG:
	oV = Fn1747(m, aO)
	a = m.M
	bx = oV
	goto aF
er:
	aO = base.F64_convert_i32_s(int32(10) << (uint(bw) % 32))
	goto es
eD:
	hW = by + 1
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(hW)
	da = hW
	goto ey
aH:
	hR = aK + 1
	goto ew
ex:
	hV = c9 + aK>>3*20 + aK<<1&14
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	if oY == 0 {
		goto eD
	}
	goto aH
eA:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(hY+aL>>3*20+aL<<1&14))))
	dc = o2
	goto eB
ek:
	if bt == 1 {
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[52]))
	h5 = bt * 24
	h6 = h4 + h5
	h7 = f + h6
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(h7)+6)))
	if 11 < uint32(bA) {
		goto eE
	}
	if bA == 0 {
		goto d
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	dg = f + pb + 8
	dh = 0
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if pc == h {
		goto eG
	}
	h8 = dh + 1
	if bA != h8 {
		dg = dg + 12
		dh = h8
		goto eF
	}
	goto d
aI:
	pe = *(*int32)(unsafe.Add(a, uint32(f+ia+h5)+8))
	ib = f + pe + bB*12
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic == base.I32_trunc_sat_f64_u(A) {
		y = bB
		goto h
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(ib+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ic)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ep
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lg
	pf = Fn1850(m, b+368, b+352)
	a = m.M
	if pf == 0 {
		goto d
	}
	y = bB
	goto h
eG:
	ia = h4
	bB = dh + 1
	goto aI
eE:
	h9 = Fn942(m, h6, bA, h)
	a = m.M
	if h9 == 0 {
		goto d
	}
	pd = *(*int32)(unsafe.Add(a, _consts[52]))
	ia = pd
	bB = h9
	goto aI
eg:
	id = -2147483648
	goto eh
ei:
	ie = 0
	goto ej
az:
	pW = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ih = f + base.I32_trunc_sat_f64_u(pW)
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(ih)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lm
	pj = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(pj)
	goto aA
d4:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ll
	Fn797(m, b+1696, b+208)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if pi == 7 {
		goto az
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = er
	goto aA
d6:
	pm = Fn663(m)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 7
	iG = base.F64_convert_i32_u(pm)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = iG
	es = 7
	do = iG
	ij = ii
	goto d8
d7:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lw
	Fn796(m, l0, b+192, b+176, b+160)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto b
eH:
	px = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ip = ab + px
	iq = K << 3
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(ip+K+iq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	p0 = *(*float64)(unsafe.Add(a, uint32(ip+iq+K&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = p0
	goto b
de:
	pv = m.G0
	i = pv - 48
	m.G0 = i
	pw = *(*int32)(unsafe.Add(a, _consts[5]))
	io = pw + (dj + dk)
	iH = *(*float64)(unsafe.Add(a, uint32(io)+8))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(io)+17)))
	if an != 58 {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = iH
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(i))) = ev
	Fn1847(m, i+32, i)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
eJ:
	m.G0 = i + 48
	goto b
dd:
	pp = 0
	pq = *(*int32)(unsafe.Add(a, _consts[52]))
	pr = *(*int32)(unsafe.Add(a, uint32(ab+pq+ik*24)+8))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ab+pr+K*12+16))))
	if ps&1 == pp {
		goto eH
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	il = K<<3 + K&-8 + 8
	im = pt
	goto df
dg:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lC
	Fn1170(m, l0, b+256, b+240)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto b
eI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l0))) = iH
	goto eJ
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, e, dv, ji, jj, dw, jk, jl, dx, jm, jn, jo, jp, jq, jr, bH int64
	var js, jt, ju, jv, dy, dz, jw, jx, Z, jy, jz, jA, jB, dA, dB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, bI, jK, dC, dD, jL, jM, aa, jN, jO int64
	var jP, jQ, aI, jR, jS, jT, bJ, jU, jV, jW, jX, jY, jZ, j0, dE, dF int64
	var j1, j2, j3, j4, p, j5, j6, dG, j7, j8, J, bK, dH, dI, j9, ka int64
	var ab, kb, kc, kd, ke, kf, kg, bL, kh, dJ, dK, dL, ki, kj, dM, kk int64
	var kl, dN, dO, aJ, bM, y, dP, km, kn, dQ, dR, dS, dT, ko, kp, kq int64
	var kr, ks, k, kt, ku, dU, kv, kw, kx, ky, dV, dW, kz, kA, dX, kB int64
	var kC, kD, dY, dZ, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, d0, kO int64
	var kP, d1, kQ, kR, bN, kS, kT, aK, kU, kV, d2, bO, kW, kX, d3, kY int64
	var kZ, k0, k1, k2, d4, d5, d6, d7, k3, k4, k5, k6, d8, f, d9, k7 int64
	var k8, k9, la, ea, eb, lb, lc, ec, ld, le, ed, lf, lg, lh, li, lj int64
	var ee, lk, ll, lm, ef, ln, lo, lp, lq, lr, ls, lt, bP, lu, lv, lw int64
	var lx, ly, eg, eh, lz, lA, aL, lB, lC, lD, lE, lF, lG, lH, lI, ei int64
	var lJ, lK, lL, lM, lN, lO, lP, bQ, ac, lQ, lR, lS, lT, lU, lV, lW int64
	var lX, lY, lZ, l4, l5, l6, ej, ek, el, em, l7, l8, l9, ma, en, eo int64
	var mb, mc, ep, md, me, eq, mf, mg, mh, mi, mj, er, mk, ml, bR, mm int64
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, bS, my, bT, mz, mA int64
	var es, mB, mC, mD, mE, mF, mG, mH, mI, et, mJ, mK, eu, mL, mM, bU int64
	var mN, mO, mP, mQ, mR, mS, mT, mU, bV, mV, mW, mX, mY int64
	var mZ, b, aM, r, w, K, ev, L, g, bW, ew, ex, ey, ez, eA, bX int32
	var bY, ad, eB, eC, eD, eE, bZ, aN, ae, eF, eG, eH, b0, b1, eI, eJ int32
	var eK, eL, eM, b2, aO, eN, eO, m0, eP, aP, b3, m1, eQ, D, eR, eS int32
	var af, E, eT, b4, ag, eU, eV, ah, b5, m2, eW, m3, eX, b6, b7, aQ int32
	var eY, eZ, e0, aR, b8, aS, m4, e1, ai, e2, e3, m5, e4, e5, m6, e6 int32
	var b9, m7, m8, e7, ca, e8, e9, aj, fa, m9, na, cb, cc, cd, nb, fb int32
	var nc, ak, nd, fc, fd, fe, ff, aT, ne, ce, cf, nf, fg, fh, ng, aU int32
	var fi, nh, fj, fk, ni, fl, fm, cg, ch, nj, fn, ci, fo, nk, fp, al int32
	var nl, s, fq, fr, nm, fs, ft, fu, nn, fv, fw, no, fx, fy, np, nq int32
	var nr, fz, ns, nt, cj, nu, nv, nw, ck, nx, ny, fA, nz, nA, nB, nC int32
	var fB, nD, nE, nF, fC, nG, nH, nI, nJ, fD, nK, nL, nM, fE, fF, fG int32
	var nN, cl, nO, fH, nP, aV, fI, cm, nQ, nR, nS, nT, nU, nV, fJ, cn int32
	var fK, fL, fM, t, co, cp, fN, N, aW, fO, fP, fQ, fR, fS, cq, am int32
	var cr, fT, fU, fV, fW, cs, aX, an, fX, fY, fZ, ct, cu, f0, f1, f2 int32
	var f3, f4, nW, nX, cv, aY, f5, f6, nY, f7, aZ, cw, nZ, f8, F, f9 int32
	var ga, ao, a0, n0, n1, l, d, z, u, n2, G, a1, n3, cx, ap, gb int32
	var gc, gd, ge, a2, gf, n4, n5, gg, gh, aq, cy, n6, gi, n7, gj, gk int32
	var n8, gl, a3, n9, cz, cA, a4, gm, gn, oa, a5, cB, a6, ob, gp, ar int32
	var gq, gr, oc, gs, gt, od, gu, cC, oe, of, gv, cD, gw, gx, as, gy int32
	var og, oh, cE, cF, cG, oi, gz, oj, O, ok, gA, gB, gC, ol, om, a7 int32
	var gD, on, oo, gE, gF, gG, gH, gI, gJ, a8, op, cH, cI, oq, gK, gL int32
	var or, gM, gN, os, gO, gP, gQ, ot, q, ou, ov, cJ, ow, ox, oy, oz int32
	var cK, oA, oB, oC, gR, oD, cL, oE, oF, oG, a9, oH, oI, oJ, gS, n int32
	var gT, gU, gV, gW, gX, oK, ba, gY, oL, gZ, at, P, oM, A, g0, g1 int32
	var oN, bb, oO, g2, oP, cM, g3, g4, oQ, oR, g5, oS, g6, g7, oT, oU int32
	var oV, g8, g9, oW, cN, oX, oY, oZ, cO, o0, o1, ha, o2, o3, o4, hb int32
	var hc, h, c, B, Q, bc, o5, cP, au, hd, he, hf, hg, bd, hh, o6 int32
	var o7, hi, hj, av, cQ, o8, hk, o9, hl, hm, pa, hn, be, pb, cR, cS int32
	var bf, ho, hp, pc, bg, cT, bh, pd, hq, aw, hr, hs, pe, ht, hu, pf int32
	var hv, cU, pg, ph, hw, cV, hx, hy, ax, hz, pi, pj, cW, cX, cY, pk int32
	var hA, pl, R, pm, hB, pn, po, pp, bi, cZ, pq, pr, hC, hD, hE, hF int32
	var hG, bj, ps, c0, c1, pt, hH, hI, pu, hJ, bk, pv, hK, hL, pw, hM int32
	var hN, c2, hO, px, py, pz, hP, pA, hQ, pB, pC, pD, hR, pE, pF, hS int32
	var c3, hT, pG, bl, pH, hU, bm, hV, hW, pI, hX, ay, hY, pJ, hZ, h0 int32
	var pK, pL, pM, c4, h1, pN, pO, S, h2, h3, c5, T, bn, pP, c6, az int32
	var h4, bo, h5, pQ, pR, h6, h7, aA, c7, pS, h8, pT, h9, ia, pU, ib int32
	var bp, pV, c8, c9, bq, ic, id, pW, br, da, bs, pX, ie, aB, ig, ih int32
	var pY, ii, ij, pZ, ik, db, p0, p1, il, dc, im, in, aC, io, p2, p3 int32
	var dd, de, df, p4, ip, p5, U, p6, iq, p7, p8, p9, bt, dg, qa, qb int32
	var ir, is, it, iu, iv, bu, qc, dh, di, qd, iw, ix, qe, bv, iy, qf int32
	var iz, iA, qg, iB, iC, dj, iD, qh, qi, qj, iE, qk, iF, ql, qm, iG int32
	var iH, dk, aD, qn, iI, bw, iJ, iK, qo, iL, iM, qp, iN, iO, qq, iP int32
	var qr, dl, qs, qt, qu, bx, qv, qw, qx, qy, qz, aE, v, iQ, iR, qA int32
	var iS, iT, iU, qB, iV, iW, qC, iX, iY, qD, qE, qF, iZ, qG, qH, dm int32
	var qI, qJ, qK, dn, qL, qM, i0, qN, qO, qP, qQ, qR, qS int32
	var qT, by, H, V, qU, qV, i1, bz, qW, bA, qX, bB, qY, bC, qZ, o float64
	var do, bD, q0, bE, i2, q1, dp, i3, C, j, q2, aF, W, q3, i4, i5 float64
	var i6, i7, dq, q4, bF, q5, q6, q7, q8, q9, x, i8, i, ra, aG, X float64
	var rb, rc, rd, i9, dr, re, ja, ds, rf, jb, dt, rg, aH, Y, rh, jc float64
	var ri, jd, je, jf, jg, du, rj, bG, rk, jh float64
	I = 0
	mZ = m.G0
	b = mZ - 1760
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = I
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = base.I32_wrap_i64(e)
	qT = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(qT)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 7 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if aM&-129 != 67 {
		goto b
	}
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = base.I32_trunc_sat_f64_u(by)
	ev = 2147483647
	if uint32(K) < uint32(ev) {
		goto aK
	}
	L = ev
aL:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	bW = *(*int32)(unsafe.Add(a, uint32(g+K)))
	if aM != 67 {
		goto aM
	}
	ew = 1
	ex = bW << (uint(ew) % 32)
	if ew <= ex {
		goto aN
	}
	D = 374761393
n:
	eR = (int32(uint32(D)>>15) ^ D) * -2048144777
	eS = (int32(uint32(eR)>>13) ^ eR) * -1028477379
	af = int32(uint32(eS)>>16) ^ eS
	E = g + r
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	switch eT {
	case 0:
		goto aO
	case 1:
		goto b
	default:
	}
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	fd = eT * 24
	fe = fc + fd
	ff = g + fe
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ff)+6)))
	if 11 < uint32(aT) {
		goto aP
	}
	if aT == 0 {
		goto b
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	ce = 0
	cf = g + ne + 8
aQ:
	nf = *(*int32)(unsafe.Add(a, uint32(cf)))
	if nf == af {
		goto aR
	}
	fg = ce + 1
	if aT == fg {
		goto b
	}
	ce = fg
	cf = cf + 12
	goto aQ
aS:
	Fn1758(m, 42, 3360)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn1758(m, 42, 3672)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn1758(m, 42, 3632)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1760
	return
b:
	if w != 33 {
		goto aV
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		Z = e
		bA = bz
		goto I
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		Z = e
		bA = bz
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	dy = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dz
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jw
	Fn795(m, b+1712, b+96, b+80)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	qW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	Z = jx
	bA = qW
I:
	fB = base.I32_wrap_i64(Z)
	if fB != 5 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bA
J:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dB
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	jE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jH
	Fn800(m, b+1744, b+48, b+32, b+16, b)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	qX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(qX, float64(0)) != 0 {
		goto aX
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jJ
	goto c
aK:
	L = K
	goto aL
aM:
	b2 = L + bW
	if bW < 4 {
		aP = L
		b3 = 374761393
		goto aY
	}
	aO = L
	eN = 374761393
aZ:
	eO = aO + 4
	m0 = *(*int32)(unsafe.Add(a, uint32(g+4+aO)))
	eP = base.I32_rotl(m0*-1028477379+eN, int32(17)) * 668265263
	if aO+8 <= b2 {
		aO = eO
		eN = eP
		goto aZ
	}
	aP = eO
	b3 = eP
aY:
	if b2 == aP {
		D = b3
		goto n
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(g+aP)+4))
	eQ = -1
	D = base.I32_rotl(m1&int32(int64(eQ<<(uint((b2-aP)<<3)%32))^int64(eQ))*-1028477379+b3, int32(17)) * 668265263
	goto n
aN:
	ey = ex + L
	ez = 0
	eA = ez
	bX = ez
	bY = 374761393
	ad = L + 2
a0:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(g+ad+2))))
	eC = int32(int64(eB&255<<(uint(bX)%32)) | int64(eA))
	eD = bX + 8
	if eD != 32 {
		bZ = eC
		aN = eD
		ae = bY
		goto a1
	}
	eE = 0
	bZ = eE
	aN = eE
	ae = base.I32_rotl(eC*-1028477379+bY, int32(17)) * 668265263
a1:
	eF = int32(uint32(eB) >> 8)
	if eF == 0 {
		b0 = bZ
		b1 = aN
		goto a2
	}
	eG = int32(int64(eF<<(uint(aN)%32)) | int64(bZ))
	eH = aN + 8
	if eH == 32 {
		goto a3
	}
	b0 = eG
	b1 = eH
a2:
	if ey <= ad {
		goto a4
	}
	eK = b0
	eL = b1
	eM = ae
a5:
	eA = eK
	bX = eL
	bY = eM
	ad = ad + 2
	goto a0
a4:
	if b1 == 0 {
		D = ae
		goto n
	}
	D = base.I32_rotl(b0*-1028477379+ae, int32(17)) * 668265263
	goto n
a3:
	eI = base.I32_rotl(eG*-1028477379+ae, int32(17)) * 668265263
	eJ = 0
	if ad < ey {
		eK = eJ
		eL = eJ
		eM = eI
		goto a5
	}
	D = eI
	goto n
v:
	jo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jp
	nj = *(*int32)(unsafe.Add(a, _consts[52]))
	qU = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fn = g + base.I32_trunc_sat_f64_u(qU)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(fn)+6)))
	if ci != 0 {
		goto a6
	}
	fo = fn + 12
a7:
	nk = *(*int32)(unsafe.Add(a, uint32(fo)))
	if ci != 0 {
		goto a8
	}
	fp = 20
a9:
	al = ch + -1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(g+nk+fp*al+16))))
	if nl&9 != 8 {
		goto b
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jr
	qV = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	s = base.I32_trunc_sat_f64_u(qV)
	fq = g + s
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+6)))
	if nm != 0 {
		goto ba
	}
	fs = g + fr + al*20
	*(*uint8)(unsafe.Add(a, uint32(fs)+17)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(fs)+8)) = i1
bb:
	if uint32(base.I32_wrap_i64(bH)) < 3 {
		goto i
	}
	if s == 0 {
		goto i
	}
	nn = 0
	fv = *(*int32)(unsafe.Add(a, _consts[53]))
	if fv == nn {
		goto i
	}
	fw = int32(uint32(s) >> 4)
	if uint32(s) < uint32(fv) {
		goto bc
	}
	no = *(*int32)(unsafe.Add(a, _consts[54]))
	fx = int32(uint32(s) >> 5)
	fy = no + fx&134217472 + fx&224
	js = *(*int64)(unsafe.Add(a, uint32(fy)))
	jt = *(*int64)(unsafe.Add(a, uint32(fy)+16))
	if js&(int64(1)<<(uint(base.I64_extend_i32_u(fw))%64))&(jt^-1) == 0 {
		goto bd
	}
bc:
	np = *(*int32)(unsafe.Add(a, _consts[55]))
	nq = 1
	*(*uint8)(unsafe.Add(a, uint32(np+int32(uint32(s)>>9)))) = uint8(nq)
bd:
	nr = *(*int32)(unsafe.Add(a, _consts[10]))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(nr+fw))))
	if fz == 7 {
		goto i
	}
	if fz == 246 {
		goto i
	}
	ns = 7
	nt = *(*int32)(unsafe.Add(a, _consts[56]))
	cj = int32(uint32(s) >> 13)
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt+cj))))
	switch nu + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
i:
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jv
	goto c
K:
	if cg == 0 {
		goto b
	}
	ch = cg
	goto v
L:
	if base.F64_lt(V, float64(0)) != 0 {
		goto bg
	}
	fl = 2147483647
bh:
	if base.F64_ne(V, V) != 0 {
		goto bi
	}
	fm = fl
bj:
	cg = fm
	goto K
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eU&8 != 0 {
		goto bk
	}
	eV = b4 * 20
	if eV < 1 {
		goto b
	}
	ah = ag
bl:
	b5 = g + ah
	m2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if m2 != af {
		goto bm
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	if eW == K {
		ak = ah
		goto s
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(b5+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(eW)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jj
	m3 = Fn1850(m, b+1536, b+1520)
	a = m.M
	if m3 != 0 {
		ak = ah
		goto s
	}
bm:
	eX = ah + 20
	if eX < eV+ag {
		ah = eX
		goto bl
	}
	goto b
s:
	if ak == 0 {
		goto b
	}
	nd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(ak-nd), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto L
	}
	cg = base.I32_trunc_sat_f64_s(V)
	goto K
bk:
	if eU&32 == 0 {
		goto bn
	}
	b6 = g + ag
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+19)))
	aQ = b7 & 31
	eY = int32(1) << (uint(b7) % 32)
	if eY < 16 {
		aR = 0
		goto M
	}
	if 15 < uint32(aQ) {
		goto bo
	}
	H = base.F64_convert_i32_u(int32(5) << (uint(aQ) % 32))
bp:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aR = base.I32_trunc_sat_f64_s(H)
M:
	b8 = int32(int64(b6) + int64(int32(20)<<(uint(b7)%32)))
	if aR == 0 {
		goto bq
	}
	base.MemoryFill(m, b8, int32(0), aR)
bq:
	if b4 < 1 {
		goto br
	}
	aS = 0
bs:
	m4 = *(*int32)(unsafe.Add(a, uint32(b6+aS*20)))
	e1 = m4
bt:
	ai = e1 & int32(int64(int32(2)<<(uint(aQ)%32))+int64(int32(-1)))
	if eY < 32769 {
		goto bu
	}
	e2 = 2
	e3 = b8 + int32(uint32(ai)>>(uint(e2)%32))*20 + ai<<(uint(e2)%32)&12
	m5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if m5 != 0 {
		goto O
	}
	e4 = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	b9 = e4
bv:
	if b9 != b4 {
		aS = b9
		goto bs
	}
br:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	m8 = m7 & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(m8)
bn:
	e7 = g + ag
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+19)))
	e8 = int32(int64(e7) + int64(int32(20)<<(uint(ca)%32)))
	e9 = af
bw:
	aj = e9 & int32(int64(int32(2)<<(uint(ca)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ca)%32) < 32769 {
		goto bx
	}
	fa = 2
	m9 = *(*int32)(unsafe.Add(a, uint32(e8+int32(uint32(aj)>>(uint(fa)%32))*20+aj<<(uint(fa)%32)&12)))
	cb = m9
by:
	if cb == 0 {
		goto b
	}
	cc = ag + -20 + cb*20
	cd = g + cc
	nb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if nb != af {
		goto bz
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if fb == K {
		ak = cc
		goto s
	}
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(fb)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dw
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jl
	nc = Fn1850(m, b+1568, b+1552)
	a = m.M
	if nc != 0 {
		ak = cc
		goto s
	}
bz:
	e9 = aj + 1
	goto bw
N:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bA
	}
	eZ = 2147483647
bB:
	if base.F64_ne(H, H) != 0 {
		goto bC
	}
	e0 = eZ
bD:
	aR = e0
	goto M
bo:
	H = base.F64_convert_i32_s(int32(10) << (uint(aQ) % 32))
	goto bp
bA:
	eZ = -2147483648
	goto bB
bC:
	e0 = 0
	goto bD
bE:
	e6 = aS + 1
	*(*uint16)(unsafe.Add(a, uint32(e5))) = uint16(e6)
	b9 = e6
	goto bv
O:
	e1 = ai + 1
	goto bt
bu:
	e5 = b8 + ai>>3*20 + ai<<1&14
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if m6 == 0 {
		goto bE
	}
	goto O
bx:
	na = int32(*(*uint16)(unsafe.Add(a, uint32(e8+aj>>3*20+aj<<1&14))))
	cb = na
	goto by
P:
	nh = *(*int32)(unsafe.Add(a, uint32(g+fi+fd)+8))
	fj = g + nh + aU*12
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk == K {
		ch = aU
		goto v
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(fj+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(fk)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dx
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jn
	ni = Fn1850(m, b+1504, b+1488)
	a = m.M
	if ni == 0 {
		goto b
	}
	ch = aU
	goto v
aR:
	aU = ce + 1
	fi = fc
	goto P
aP:
	fh = Fn942(m, fe, aT, af)
	a = m.M
	if fh == 0 {
		goto b
	}
	ng = *(*int32)(unsafe.Add(a, _consts[52]))
	aU = fh
	fi = ng
	goto P
bg:
	fl = -2147483648
	goto bh
bi:
	fm = 0
	goto bj
a6:
	fo = g + nj + ci*24 + 8
	goto a7
a8:
	fp = 12
	goto a9
ba:
	ft = g + fr
	fu = al << 3
	*(*float64)(unsafe.Add(a, uint32(ft+fu+al&-8+8))) = i1
	*(*uint8)(unsafe.Add(a, uint32(ft+al+fu&-64))) = uint8(bH)
	goto bb
Q:
	nB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(nB+int32(uint32(s)>>4)))) = uint8(ns)
	goto i
bf:
	if s&8191 != 0 {
		goto i
	}
	goto Q
be:
	nv = 0
	nw = *(*int32)(unsafe.Add(a, _consts[57]))
	ck = nw + cj*12
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+2)))
	if nx&8 == nv {
		fA = cj
		goto bF
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	fA = ny
bF:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	nA = base.I32_rem_u_s(s-fA<<13, nz)
	if nA == 0 {
		goto Q
	}
	goto i
j:
	Q = c + cl
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if bc != 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = do
	o5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cP = o5 * 20
	au = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hd = cP + au
	if B == 0 {
		goto bH
	}
	if cP < 1 {
		goto e
	}
	he = base.I32_trunc_sat_f64_u(i)
	hf = 2147483647
	if uint32(he) < uint32(hf) {
		goto bI
	}
	hg = hf
bJ:
	bd = au
bK:
	hh = c + bd
	o6 = *(*int32)(unsafe.Add(a, uint32(hh+4)))
	if o6 != hg {
		goto bL
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(hh+18))))
	if o7&255 == 5 {
		R = bd
		goto o
	}
bL:
	hi = bd + 20
	if hi < hd {
		bd = hi
		goto bK
	}
e:
	if w != 7 {
		goto bM
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ed
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lf
	hO = base.I32_wrap_i64(ed)
	if hO == 7 {
		goto R
	}
	if hO != 33 {
		goto bN
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lh
	Fn799(m, b+1728, b+624)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
S:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lm
bO:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lx
	if h == 212292208 {
		goto bP
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bQ = ly
bQ:
	if bQ == 0 {
		goto l
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	c4 = base.I32_trunc_sat_f64_u(ja)
	ac = bQ
	ds = ja
T:
	if ac != 7 {
		goto bR
	}
	if c4 == 0 {
		goto l
	}
bR:
	h1 = base.I32_wrap_i64(ac)
	if h1 == 7 {
		ej = ac
		jb = ds
		goto U
	}
	if h1 != 33 {
		goto bS
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lX
	Fn800(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lZ
	goto c
V:
	f = d8
	i = i8
	h = hb
	c = hc
	B = 1
	goto j
p:
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ku
	u = Fn609(m, b+1104)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	G = d + cl
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if a1 != 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = do
	n3 = *(*int32)(unsafe.Add(a, uint32(G)))
	cx = n3 * 20
	ap = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gb = cx + ap
	if z == 0 {
		goto bU
	}
	if cx < 1 {
		goto t
	}
	gc = base.I32_trunc_sat_f64_u(j)
	gd = 2147483647
	if uint32(gc) < uint32(gd) {
		goto bV
	}
	ge = gd
bW:
	a2 = ap
bX:
	gf = d + a2
	n4 = *(*int32)(unsafe.Add(a, uint32(gf+4)))
	if n4 != ge {
		goto bY
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(gf+18))))
	if n5&255 == 5 {
		O = a2
		goto q
	}
bY:
	gg = a2 + 20
	if gg < gb {
		a2 = gg
		goto bX
	}
t:
	q = 0
g:
	if u == -1 {
		f = k
		i = j
		h = l
		c = d
		B = z
		goto j
	}
	if q != 0 {
		f = k
		i = j
		h = l
		c = d
		B = z
		goto j
	}
	ou = *(*int32)(unsafe.Add(a, _consts[58]))
	if ou != 0 {
		goto bZ
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ov&255 == 0 {
		goto w
	}
bZ:
	cJ = d + r
	ow = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(ow) <= uint32(u) {
		goto W
	}
	ox = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(ox) <= uint32(u) {
		goto W
	}
	oy = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	kD = *(*int64)(unsafe.Add(a, uint32(d+oy+u<<3)))
	if kD != 0 {
		goto w
	}
W:
	dY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	dZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dZ
	kE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	Fn724(m, b+1744, b+976, b+960, l, b+944, b+928)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.F64_eq(q3, float64(0)) != 0 {
		goto w
	}
	kK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto c
m:
	f9 = (int32(uint32(F)>>15) ^ F) * -2048144777
	ga = (int32(uint32(f9)>>13) ^ f9) * -1028477379
	ao = int32(uint32(ga)>>16) ^ ga
	if w == 72 {
		goto b0
	}
	f = y
	i = C
	h = ao
	c = t
	B = 0
	goto j
b1:
	cv = N + aW
	if aW < 4 {
		aZ = N
		cw = 374761393
		goto b2
	}
	aY = N
	f5 = 374761393
b3:
	f6 = aY + 4
	nY = *(*int32)(unsafe.Add(a, uint32(t+4+aY)))
	f7 = base.I32_rotl(nY*-1028477379+f5, int32(17)) * 668265263
	if aY+8 <= cv {
		aY = f6
		f5 = f7
		goto b3
	}
	aZ = f6
	cw = f7
b2:
	if cv == aZ {
		F = cw
		goto m
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(t+aZ)+4))
	f8 = -1
	F = base.I32_rotl(nZ&int32(int64(f8<<(uint((cv-aZ)<<3)%32))^int64(f8))*-1028477379+cw, int32(17)) * 668265263
	goto m
aX:
	Fn1758(m, 42, 46120)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bI
	jK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jK
	if base.I32_wrap_i64(bI) == 7 {
		J = e
		bK = bI
		goto X
	}
	if 11 < uint32(w+-80) {
		goto b4
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM != 7 {
		aa = e
		bC = bB
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		aa = e
		bC = bB
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	dC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dD
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jL
	Fn795(m, b+1712, b+1440, b+1424)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	qY = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	aa = jM
	bC = qY
Y:
	fC = base.I32_wrap_i64(aa)
	if fC != 5 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bC
Z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aI
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jR
	if aI&4294967167 != 67 {
		p = aI
		goto f
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jT
	Fn1071(m, b+1744, b+1392)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if base.I32_wrap_i64(bJ) != 1 {
		p = aI
		goto f
	}
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = qZ
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bJ
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jY
	Fn794(m, b+1744, b+1360, b+1344, b+1328)
	a = m.M
	nI = m.ExcPending
	if nI == 0 {
		jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
		j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j0
		goto c
	}
a:
	return
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bA
	if fB&-129 == 67 {
		jy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jy
		jz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jz
		goto J
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jB
	Fn694(m, b+1728, b+64)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto J
X:
	do = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cl = base.I32_trunc_sat_f64_u(do)
	if cl == 0 {
		goto b6
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(J) != 7 {
		ab = J
		bE = bD
		goto aa
	}
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		ab = J
		bE = bD
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	dH = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dI
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j9
	Fn795(m, b+1712, b+1312, b+1296)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	q0 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ab = ka
	bE = q0
aa:
	fH = base.I32_wrap_i64(ab)
	if fH != 5 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bE
ab:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kg
	if w != 36 {
		goto b8
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	fI = *(*int32)(unsafe.Add(a, uint32(aV+r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bL
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kh
	cm = Fn609(m, b+1264)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	if cm == -1 {
		goto b9
	}
	if cm < fI {
		goto ca
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dJ
x:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nU != 0 {
		goto cb
	}
	q1 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(q1) == 0 {
		goto cc
	}
cb:
	Fn1758(m, 42, 3016)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j6
	Fn797(m, b+1664, b+1376)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if base.I32_wrap_i64(dG) == 7 {
		J = p
		bK = dG
		goto X
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j8
	goto c
b4:
	if w != 9 {
		p = e
		goto f
	}
	if e&4294967167 != 67 {
		p = e
		goto f
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[5]))
	fD = nJ + r
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+20)))
	if nK&255 != 0 {
		p = e
		goto f
	}
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dE
	dF = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dF
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dE
	nL = Fn1850(m, b+1472, b+1456)
	a = m.M
	if nL == 0 {
		p = e
		goto f
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nM != 1 {
		p = e
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		p = e
		goto f
	}
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		p = e
		goto f
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto cd
	}
	if base.F64_lt(base.F64_div(float64(1), o), float64(0)) != 0 {
		p = e
		goto f
	}
cd:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	fG = base.I32_trunc_sat_f64_s(o)
ce:
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fG
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j4
	goto c
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bC
	if fC&-129 == 67 {
		jN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jN
		jO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jO
		goto Z
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jQ
	Fn694(m, b+1728, b+1408)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto Z
ac:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cf
	}
	fE = 2147483647
cg:
	if base.F64_ne(o, o) != 0 {
		goto ch
	}
	fF = fE
ci:
	fG = fF
	goto ce
cf:
	fE = -2147483648
	goto cg
ch:
	fF = 0
	goto ci
b6:
	Fn1758(m, 42, 2984)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bE
	if fH&-129 == 67 {
		kb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
		*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kb
		kc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
		*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kc
		goto ab
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ke
	Fn694(m, b+1728, b+1280)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	goto ab
ad:
	cp = base.I32_trunc_sat_f64_u(C)
	fN = 2147483647
	if uint32(cp) < uint32(fN) {
		goto cj
	}
	N = fN
ck:
	aW = *(*int32)(unsafe.Add(a, uint32(t+cp)))
	if co != 67 {
		goto b1
	}
	fO = 1
	fP = aW << (uint(fO) % 32)
	if fO <= fP {
		goto cl
	}
	F = 374761393
	goto m
cc:
	i3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fM = base.I32_wrap_i64(bM)
	if fM != 5 {
		y = bM
		C = i3
		t = aV
		co = fM
		goto ad
	}
	d8 = bM
	i8 = i3
	hb = 0
	hc = aV
	goto V
b8:
	fJ = 0
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fK = base.I32_wrap_i64(aJ)
	if fK != 5 {
		y = aJ
		C = dp
		t = cn
		co = fK
		goto ad
	}
	fL = 1
	if w != 72 {
		f = aJ
		i = dp
		h = fJ
		c = cn
		B = fL
		goto j
	}
	k = aJ
	j = dp
	l = fJ
	d = cn
	z = fL
	goto p
b9:
	if base.I32_wrap_i64(bL) != 195 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i2
	nS = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(i2))))
	if nS != 6 {
		goto y
	}
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kl
	dN = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dM
	nT = Fn1850(m, b+1216, b+1200)
	a = m.M
	if nT == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(fI)
	goto x
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(cm)
	dK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dL
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kj
	Fn584(m, b+1632, b+1248, b+1232)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto x
y:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dO
	goto x
cj:
	N = cp
	goto ck
cl:
	fQ = fP + N
	fR = 0
	fS = fR
	cq = fR
	am = N + 2
	cr = 374761393
cm:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(t+am+2))))
	fU = int32(int64(fT&255<<(uint(cq)%32)) | int64(fS))
	fV = cq + 8
	if fV != 32 {
		cs = fU
		aX = fV
		an = cr
		goto cn
	}
	fW = 0
	cs = fW
	aX = fW
	an = base.I32_rotl(fU*-1028477379+cr, int32(17)) * 668265263
cn:
	fX = int32(uint32(fT) >> 8)
	if fX == 0 {
		ct = cs
		cu = aX
		goto co
	}
	fY = int32(int64(fX<<(uint(aX)%32)) | int64(cs))
	fZ = aX + 8
	if fZ == 32 {
		goto cp
	}
	ct = fY
	cu = fZ
co:
	if fQ <= am {
		goto cq
	}
	f2 = ct
	f3 = cu
	f4 = an
cr:
	fS = f2
	cq = f3
	am = am + 2
	cr = f4
	goto cm
cq:
	if cu == 0 {
		F = an
		goto m
	}
	F = base.I32_rotl(ct*-1028477379+an, int32(17)) * 668265263
	goto m
cp:
	f0 = base.I32_rotl(fY*-1028477379+an, int32(17)) * 668265263
	f1 = 0
	if am < fQ {
		f2 = f1
		f3 = f1
		f4 = f0
		goto cr
	}
	F = f0
	goto m
b0:
	a0 = 0
	if co != 195 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = y
	if base.I32_wrap_i64(y) != 195 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	if aW != 6 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dP
	km = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kn
	dQ = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	n0 = Fn1850(m, b+1184, b+1168)
	a = m.M
	if n0 == 0 {
		k = y
		j = C
		l = ao
		d = t
		z = a0
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(r)
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dR
	dS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dS
	dT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dR
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kp
	Fn610(m, b+1744, b+1152, b+1136, b+1120)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ks
	goto c
bT:
	if z == 0 {
		goto cs
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gC != 0 {
		goto ct
	}
	q = 0
	goto g
q:
	if O != 0 {
		goto cu
	}
	q = 0
	goto g
bU:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if gh&8 != 0 {
		goto cv
	}
	if cx < 1 {
		goto t
	}
	aq = ap
cw:
	cy = d + aq
	n6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if n6 != l {
		goto cx
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	if gi == base.I32_trunc_sat_f64_u(j) {
		O = aq
		goto q
	}
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(cy+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gi)
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dU
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kw
	n7 = Fn1850(m, b+1008, b+992)
	a = m.M
	if n7 != 0 {
		O = aq
		goto q
	}
cx:
	gj = aq + 20
	if gj < gb {
		aq = gj
		goto cw
	}
	goto t
bV:
	ge = gc
	goto bW
cv:
	if gh&32 == 0 {
		goto cy
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ky
	gk = b + 1744
	n8 = 0
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	q2 = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	a3 = gl + base.I32_trunc_sat_f64_u(q2)
	n9 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cz = gl + n9
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+19)))
	a4 = cA & 31
	gm = *(*int32)(unsafe.Add(a, uint32(a3)))
	gn = int32(1) << (uint(cA) % 32)
	if gn < 16 {
		a5 = n8
		goto ae
	}
	if 15 < uint32(a4) {
		goto cz
	}
	aF = base.F64_convert_i32_u(int32(5) << (uint(a4) % 32))
cA:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto af
	}
	a5 = base.I32_trunc_sat_f64_s(aF)
ae:
	cB = int32(int64(cz) + int64(int32(20)<<(uint(cA)%32)))
	if a5 == 0 {
		goto cB
	}
	base.MemoryFill(m, cB, int32(0), a5)
cB:
	if gm < 1 {
		goto cC
	}
	a6 = 0
cD:
	ob = *(*int32)(unsafe.Add(a, uint32(cz+a6*20)))
	gp = ob
cE:
	ar = gp & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if gn < 32769 {
		goto cF
	}
	gq = 2
	gr = cB + int32(uint32(ar)>>(uint(gq)%32))*20 + ar<<(uint(gq)%32)&12
	oc = *(*int32)(unsafe.Add(a, uint32(gr)))
	if oc != 0 {
		goto ag
	}
	gs = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	cC = gs
cG:
	if cC != gm {
		a6 = cC
		goto cD
	}
cC:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(gk))) = dV
	*(*int64)(unsafe.Add(a, uint32(gk)+8)) = dV
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	of = oe & 223
	*(*uint8)(unsafe.Add(a, uint32(a3)+4)) = uint8(of)
cy:
	gv = d + ap
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+19)))
	gw = int32(int64(gv) + int64(int32(20)<<(uint(cD)%32)))
	gx = l
cH:
	as = gx & int32(int64(int32(2)<<(uint(cD)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cD)%32) < 32769 {
		goto cI
	}
	gy = 2
	og = *(*int32)(unsafe.Add(a, uint32(gw+int32(uint32(as)>>(uint(gy)%32))*20+as<<(uint(gy)%32)&12)))
	cE = og
cJ:
	if cE == 0 {
		goto t
	}
	cF = ap + -20 + cE*20
	cG = d + cF
	oi = *(*int32)(unsafe.Add(a, uint32(cG)))
	if oi != l {
		goto cK
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if gz == base.I32_trunc_sat_f64_u(j) {
		O = cF
		goto q
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gz)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dW
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kA
	oj = Fn1850(m, b+1040, b+1024)
	a = m.M
	if oj != 0 {
		O = cF
		goto q
	}
cK:
	gx = as + 1
	goto cH
af:
	oa = Fn1747(m, aF)
	a = m.M
	a5 = oa
	goto ae
cz:
	aF = base.F64_convert_i32_s(int32(10) << (uint(a4) % 32))
	goto cA
cL:
	gu = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(gt))) = uint16(gu)
	cC = gu
	goto cG
ag:
	gp = ar + 1
	goto cE
cF:
	gt = cB + ar>>3*20 + ar<<1&14
	od = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	if od == 0 {
		goto cL
	}
	goto ag
cI:
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(gw+as>>3*20+as<<1&14))))
	cE = oh
	goto cJ
cu:
	ok = *(*int32)(unsafe.Add(a, uint32(G)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-ok), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto cM
	}
	if base.F64_lt(W, float64(2.147483648e+09)) != 0 {
		q = base.I32_trunc_sat_f64_s(W)
		goto g
	}
cM:
	if base.F64_lt(W, float64(0)) != 0 {
		goto cN
	}
	gA = 2147483647
cO:
	if base.F64_ne(W, W) != 0 {
		goto cP
	}
	gB = gA
cQ:
	q = gB
	goto g
cN:
	gA = -2147483648
	goto cO
cP:
	gB = 0
	goto cQ
cs:
	if a1 != 1 {
		goto cR
	}
	q = 0
	goto g
ct:
	ol = *(*int32)(unsafe.Add(a, _consts[52]))
	om = *(*int32)(unsafe.Add(a, uint32(d+ol+a1*24)+8))
	a7 = om + d + 17
	gD = gC
cS:
	on = *(*int32)(unsafe.Add(a, uint32(a7+-5)))
	if on != base.I32_trunc_sat_f64_u(j) {
		goto cT
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if oo&255 == 5 {
		d8 = k
		i8 = j
		hb = l
		hc = d
		goto V
	}
cT:
	gE = gD + -1
	if gE != 0 {
		a7 = a7 + 12
		gD = gE
		goto cS
	}
	q = 0
	goto g
cR:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[52]))
	gH = a1 * 24
	gI = gG + gH
	gJ = d + gI
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(gJ)+6)))
	if 11 < uint32(a8) {
		goto cU
	}
	if a8 == 0 {
		q = gF
		goto g
	}
	op = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	cH = d + op + 8
	cI = 0
cV:
	oq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if oq == l {
		goto cW
	}
	gK = cI + 1
	if a8 != gK {
		cH = cH + 12
		cI = gK
		goto cV
	}
	q = 0
	goto g
ah:
	os = *(*int32)(unsafe.Add(a, uint32(d+gM+gH)+8))
	gO = d + os + gN*12
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	if gP != base.I32_trunc_sat_f64_u(j) {
		goto cX
	}
	f = k
	i = j
	h = l
	c = d
	B = 0
	goto j
cW:
	gM = gG
	gN = cI + 1
	goto ah
cU:
	gL = Fn942(m, gI, a8, l)
	a = m.M
	if gL == 0 {
		q = gF
		goto g
	}
	or = *(*int32)(unsafe.Add(a, _consts[52]))
	gM = or
	gN = gL
	goto ah
cX:
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(gO+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(gP)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dX
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kC
	gQ = 0
	ot = Fn1850(m, b+1088, b+1072)
	a = m.M
	if ot == gQ {
		q = gQ
		goto g
	}
	f = k
	i = j
	h = l
	c = d
	B = 0
	goto j
w:
	cK = d + r
	oA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(oA) <= uint32(u) {
		goto ai
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(oB) <= uint32(u) {
		goto ai
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	kM = *(*int64)(unsafe.Add(a, uint32(d+oC+u<<3)))
	if kM != 0 {
		goto aj
	}
ai:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kN
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d0
	gR = base.I32_wrap_i64(d0)
	if gR == 7 {
		goto ak
	}
	if gR != 33 {
		goto cY
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kP
	Fn501(m, b+1744, b+912)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(d1+-1) {
		goto cZ
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	i5 = float64(0)
	bF = base.F64_convert_i32_u(base.F64_gt(i4, i5) | base.F64_lt(i4, i5) ^ 1)
z:
	if base.F64_ne(bF, float64(0)) != 0 {
		goto c0
	}
aj:
	gS = 2147483647
	if uint32(r) < uint32(gS) {
		goto c1
	}
	n = gS
c2:
	gT = u + 1
	gU = Fn1833(m, n, gT)
	a = m.M
	gV = 2147483647
	if uint32(gU) < uint32(gV) {
		goto c3
	}
	gW = gV
c4:
	gX = d + n
	oK = *(*int32)(unsafe.Add(a, uint32(gX)))
	if u < oK {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = gT
c5:
	ba = gW + u<<3
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gY = base.I32_wrap_i64(aK)
	if gY != 1 {
		goto A
	}
	if aK == 1 {
		gZ = l3
		goto c6
	}
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kV
	Fn489(m, b+1744, b+864)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	gZ = b + 1744
c6:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d2
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bO
	q5 = *(*float64)(unsafe.Add(a, uint32(gZ)))
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	at = b + 848
	P = b + 832
	oM = m.G0
	A = oM - 32
	m.G0 = A
	d3 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if d3 != bO {
		goto c7
	}
	kY = *(*int64)(unsafe.Add(a, uint32(P)+8))
	q6 = *(*float64)(unsafe.Add(a, uint32(at)))
	q7 = *(*float64)(unsafe.Add(a, uint32(P)))
	bb = base.B2i32(kY == 1) & base.F64_eq(q6, q7)
B:
	m.G0 = A + 32
	if base.F64_ne(base.F64_div(float64(1), q5), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	if bb == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = -2243003720663040
C:
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k6
	goto c
c0:
	Fn1758(m, 42, 3360)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(q4))+4)))
	bF = base.F64_convert_i32_u(oJ & 1)
	goto z
cY:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kT
	Fn797(m, b+1728, b+880)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if oI != 7 {
		goto aj
	}
	goto ak
cZ:
	if base.B2i32(d1 == 0) != 0 {
		bF = base.F64_convert_i32_u(int32(1))
		goto z
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kR
	cL = b + 896
	bN = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	if bN != 1 {
		goto c8
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(cL)))
	i7 = float64(0)
	a9 = base.F64_gt(i6, i7) | base.F64_lt(i6, i7)
D:
	bF = base.F64_convert_i32_u(base.B2i32(a9 == 0))
	goto z
c8:
	dq = *(*float64)(unsafe.Add(a, uint32(cL)))
	if bN&-129 == 67 {
		oE = 0
		oF = *(*int32)(unsafe.Add(a, _consts[5]))
		oG = *(*int32)(unsafe.Add(a, uint32(oF+base.I32_trunc_sat_f64_u(dq))))
		a9 = base.B2i32(oG != oE)
		goto D
	}
	if bN == 4 {
		a9 = base.F64_ne(dq, float64(0))
		goto D
	}
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(dq) != 0)
	goto D
c1:
	n = r
	goto c2
c3:
	gW = gU
	goto c4
A:
	x = *(*float64)(unsafe.Add(a, uint32(l3)))
	d4 = aK + -1
	if 3 < uint64(d4) {
		goto E
	}
	switch base.I32_wrap_i64(d4) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto c9
	}
	d5 = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(d5) {
		goto da
	}
	d6 = d5
db:
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = d6
	goto C
c7:
	g0 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g1 = base.I32_wrap_i64(d3)
	if g1&-129 != 67 {
		goto dc
	}
	if g0&-129 == 67 {
		kZ = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = kZ
		k0 = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = k0
		k1 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(A))) = k1
		k2 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = k2
		oN = Fn1850(m, A+16, A)
		a = m.M
		bb = oN
		goto B
	}
dc:
	if g1 != g0 {
		bb = 0
		goto B
	}
	q8 = *(*float64)(unsafe.Add(a, uint32(at)))
	q9 = *(*float64)(unsafe.Add(a, uint32(P)))
	bb = base.B2i32(base.I32_trunc_sat_f64_u(q8) == base.I32_trunc_sat_f64_u(q9))
	goto B
al:
	oQ = 72
	if n == 0 {
		goto k
	}
	oR = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if g5 == oR {
		goto k
	}
	if uint32(n) < uint32(g5) {
		goto dd
	}
	oS = *(*int32)(unsafe.Add(a, _consts[54]))
	g6 = int32(uint32(n) >> 5)
	g7 = oS + g6&134217472 + g6&224
	k3 = *(*int64)(unsafe.Add(a, uint32(g7)))
	k4 = *(*int64)(unsafe.Add(a, uint32(g7)+16))
	if k3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(k4^-1) == 0 {
		goto de
	}
dd:
	oT = *(*int32)(unsafe.Add(a, _consts[55]))
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(oT+int32(uint32(n)>>9)))) = uint8(oU)
de:
	oV = *(*int32)(unsafe.Add(a, _consts[10]))
	g8 = oV + int32(uint32(n)>>4)
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	if g9 == 72 {
		goto k
	}
	if g9 == 246 {
		goto k
	}
	oW = *(*int32)(unsafe.Add(a, _consts[56]))
	cN = int32(uint32(n) >> 13)
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(oW+cN))))
	switch oX + -1 {
	case 0:
		goto df
	case 1:
		goto dg
	default:
	}
k:
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	if uint32(gY) < 3 {
		goto C
	}
	goto al
c9:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dh
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto E
	}
dh:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	g4 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
di:
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = base.I64_extend_i32_u(g4) | -2212217395085312
	goto al
da:
	d6 = 9221120237041090560
	goto db
am:
	oO = 0
	g2 = Fn1738(m, oO, 4)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, _consts[5]))
	cM = g2 + oP
	d7 = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cM))) = base.F64_lt(x, float64(0))
	if uint64(d7) < 4294967296 {
		goto dj
	}
	g3 = 2
dk:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = g3
	g4 = g2
	goto di
dj:
	g3 = 1
	goto dk
an:
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(oQ)
	goto k
dg:
	if n&8191 != 0 {
		goto k
	}
	goto an
df:
	oY = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[57]))
	cO = oZ + cN*12
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+2)))
	if o0&8 == oY {
		ha = cN
		goto dl
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	ha = o1
dl:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	o3 = base.I32_rem_u_s(n-ha<<13, o2)
	if o3 == 0 {
		goto an
	}
	goto k
ao:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mU
	rk = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	v = base.I32_trunc_sat_f64_u(rk)
	iQ = c + v
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jh = *(*float64)(unsafe.Add(a, uint32(l3)))
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(iQ)+6)))
	if qA != 0 {
		goto dm
	}
	iS = c + iR + aE*20
	*(*uint8)(unsafe.Add(a, uint32(iS)+17)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(iS)+8)) = jh
dn:
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto h
	}
	if v == 0 {
		goto h
	}
	qB = 0
	iV = *(*int32)(unsafe.Add(a, _consts[53]))
	if iV == qB {
		goto h
	}
	iW = int32(uint32(v) >> 4)
	if uint32(v) < uint32(iV) {
		goto do
	}
	qC = *(*int32)(unsafe.Add(a, _consts[54]))
	iX = int32(uint32(v) >> 5)
	iY = qC + iX&134217472 + iX&224
	mV = *(*int64)(unsafe.Add(a, uint32(iY)))
	mW = *(*int64)(unsafe.Add(a, uint32(iY)+16))
	if mV&(int64(1)<<(uint(base.I64_extend_i32_u(iW))%64))&(mW^-1) == 0 {
		goto dp
	}
do:
	qD = *(*int32)(unsafe.Add(a, _consts[55]))
	qE = 1
	*(*uint8)(unsafe.Add(a, uint32(qD+int32(uint32(v)>>9)))) = uint8(qE)
dp:
	qF = *(*int32)(unsafe.Add(a, _consts[10]))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(qF+iW))))
	if iZ == 7 {
		goto h
	}
	if iZ == 246 {
		goto h
	}
	qG = 7
	qH = *(*int32)(unsafe.Add(a, _consts[56]))
	dm = int32(uint32(v) >> 13)
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(qH+dm))))
	switch qI + -1 {
	case 0:
		goto dq
	case 1:
		goto dr
	default:
	}
h:
	mX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mY
	goto c
l:
	mI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mI
	et = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = et
	iP = base.I32_wrap_i64(et)
	if iP == 7 {
		goto ap
	}
	if iP != 33 {
		goto ds
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mK
	Fn501(m, b+1744, b+176)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(eu+-1) {
		goto dt
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	je = float64(0)
	bG = base.F64_convert_i32_u(base.F64_gt(jd, je) | base.F64_lt(jd, je) ^ 1)
F:
	if base.F64_ne(bG, float64(0)) != 0 {
		goto aS
	}
du:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mS
	qy = Fn502(m, b+128, b+112, h, 14)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	aE = qy
	goto ao
u:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lI
	pH = *(*int32)(unsafe.Add(a, _consts[52]))
	re = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	hU = c + base.I32_trunc_sat_f64_u(re)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(hU)+6)))
	hV = hU + 12
	if bm != 0 {
		goto dv
	}
	hW = hV
dw:
	pI = *(*int32)(unsafe.Add(a, uint32(hW)))
	if bm != 0 {
		goto dx
	}
	hX = 20
dy:
	ay = bl + -1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c+pI+hX*ay+16))))
	if hY&1 == 0 {
		goto dz
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(hV)))
	if bm != 0 {
		goto dA
	}
	hZ = ay*20 + 8
dB:
	h0 = *(*int32)(unsafe.Add(a, uint32(c+hZ+pJ)+4))
	if h0 == 0 {
		goto dC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(h0)
	ei = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ei
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lN
	Fn1159(m, b+1744, b+704, b+688, b+672)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lP
	goto c
dD:
	bl = cZ + 1
	goto u
aq:
	if c2 != 0 {
		bl = c2
		goto u
	}
	goto e
ar:
	if base.F64_lt(X, float64(0)) != 0 {
		goto dE
	}
	hM = 2147483647
dF:
	if base.F64_ne(X, X) != 0 {
		goto dG
	}
	hN = hM
dH:
	c2 = hN
	goto aq
bG:
	if B == 0 {
		goto dI
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if hB == 0 {
		goto e
	}
	pn = 0
	po = *(*int32)(unsafe.Add(a, _consts[52]))
	pp = *(*int32)(unsafe.Add(a, uint32(c+po+bc*24)+8))
	bi = pp + c + 17
	cZ = pn
dJ:
	pq = *(*int32)(unsafe.Add(a, uint32(bi+-5)))
	if pq != base.I32_trunc_sat_f64_u(i) {
		goto dK
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if pr&255 == 5 {
		goto dD
	}
dK:
	hC = cZ + 1
	if hB != hC {
		bi = bi + 12
		cZ = hC
		goto dJ
	}
	goto e
o:
	if R == 0 {
		goto e
	}
	pm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	X = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-pm), float64(20)), float64(1))
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	c2 = base.I32_trunc_sat_f64_s(X)
	goto aq
bH:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hj&8 != 0 {
		goto dL
	}
	if cP < 1 {
		goto e
	}
	av = au
dM:
	cQ = c + av
	o8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if o8 != h {
		goto dN
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if hk == base.I32_trunc_sat_f64_u(i) {
		R = av
		goto o
	}
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(cQ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hk)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d9
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k8
	o9 = Fn1850(m, b+736, b+720)
	a = m.M
	if o9 != 0 {
		R = av
		goto o
	}
dN:
	hl = av + 20
	if hl < hd {
		av = hl
		goto dM
	}
	goto e
bI:
	hg = he
	goto bJ
dL:
	if hj&32 == 0 {
		goto dO
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = la
	hm = b + 1744
	pa = 0
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
	ra = *(*float64)(unsafe.Add(a, uint32(b+784)))
	be = hn + base.I32_trunc_sat_f64_u(ra)
	pb = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cR = hn + pb
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+19)))
	bf = cS & 31
	ho = *(*int32)(unsafe.Add(a, uint32(be)))
	hp = int32(1) << (uint(cS) % 32)
	if hp < 16 {
		bg = pa
		goto as
	}
	if 15 < uint32(bf) {
		goto dP
	}
	aG = base.F64_convert_i32_u(int32(5) << (uint(bf) % 32))
dQ:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto at
	}
	bg = base.I32_trunc_sat_f64_s(aG)
as:
	cT = int32(int64(cR) + int64(int32(20)<<(uint(cS)%32)))
	if bg == 0 {
		goto dR
	}
	base.MemoryFill(m, cT, int32(0), bg)
dR:
	if ho < 1 {
		goto dS
	}
	bh = 0
dT:
	pd = *(*int32)(unsafe.Add(a, uint32(cR+bh*20)))
	hq = pd
dU:
	aw = hq & int32(int64(int32(2)<<(uint(bf)%32))+int64(int32(-1)))
	if hp < 32769 {
		goto dV
	}
	hr = 2
	hs = cT + int32(uint32(aw)>>(uint(hr)%32))*20 + aw<<(uint(hr)%32)&12
	pe = *(*int32)(unsafe.Add(a, uint32(hs)))
	if pe != 0 {
		goto au
	}
	ht = bh + 1
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht
	cU = ht
dW:
	if cU != ho {
		bh = cU
		goto dT
	}
dS:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(hm))) = ea
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = ea
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	ph = pg & 223
	*(*uint8)(unsafe.Add(a, uint32(be)+4)) = uint8(ph)
dO:
	hw = c + au
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+19)))
	hx = int32(int64(hw) + int64(int32(20)<<(uint(cV)%32)))
	hy = h
dX:
	ax = hy & int32(int64(int32(2)<<(uint(cV)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cV)%32) < 32769 {
		goto dY
	}
	hz = 2
	pi = *(*int32)(unsafe.Add(a, uint32(hx+int32(uint32(ax)>>(uint(hz)%32))*20+ax<<(uint(hz)%32)&12)))
	cW = pi
dZ:
	if cW == 0 {
		goto e
	}
	cX = au + -20 + cW*20
	cY = c + cX
	pk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if pk != h {
		goto d0
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if hA == base.I32_trunc_sat_f64_u(i) {
		R = cX
		goto o
	}
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(cY)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hA)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eb
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lc
	pl = Fn1850(m, b+768, b+752)
	a = m.M
	if pl != 0 {
		R = cX
		goto o
	}
d0:
	hy = ax + 1
	goto dX
at:
	pc = Fn1747(m, aG)
	a = m.M
	bg = pc
	goto as
dP:
	aG = base.F64_convert_i32_s(int32(10) << (uint(bf) % 32))
	goto dQ
d1:
	hv = bh + 1
	*(*uint16)(unsafe.Add(a, uint32(hu))) = uint16(hv)
	cU = hv
	goto dW
au:
	hq = aw + 1
	goto dU
dV:
	hu = cT + aw>>3*20 + aw<<1&14
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	if pf == 0 {
		goto d1
	}
	goto au
dY:
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(hx+ax>>3*20+ax<<1&14))))
	cW = pj
	goto dZ
dI:
	if bc == 1 {
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, _consts[52]))
	hE = bc * 24
	hF = hD + hE
	hG = c + hF
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(hG)+6)))
	if 11 < uint32(bj) {
		goto d2
	}
	if bj == 0 {
		goto e
	}
	ps = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	c0 = c + ps + 8
	c1 = 0
d3:
	pt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if pt == h {
		goto d4
	}
	hH = c1 + 1
	if bj != hH {
		c0 = c0 + 12
		c1 = hH
		goto d3
	}
	goto e
av:
	pv = *(*int32)(unsafe.Add(a, uint32(c+hJ+hE)+8))
	hK = c + pv + bk*12
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hL == base.I32_trunc_sat_f64_u(i) {
		bl = bk
		goto u
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(hK+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ec
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = le
	pw = Fn1850(m, b+816, b+800)
	a = m.M
	if pw == 0 {
		goto e
	}
	bl = bk
	goto u
d4:
	hJ = hD
	bk = c1 + 1
	goto av
d2:
	hI = Fn942(m, hF, bj, h)
	a = m.M
	if hI == 0 {
		goto e
	}
	pu = *(*int32)(unsafe.Add(a, _consts[52]))
	hJ = pu
	bk = hI
	goto av
dE:
	hM = -2147483648
	goto dF
dG:
	hN = 0
	goto dH
bM:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ef
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ln
	hQ = base.I32_wrap_i64(ef)
	if hQ == 7 {
		goto aw
	}
	if hQ != 33 {
		goto d5
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lp
	Fn799(m, b+1728, b+656)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	rc = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bP = lq
	i9 = rc
d6:
	if base.I32_wrap_i64(bP) == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = i9
d7:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lv
	goto bO
R:
	rb = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hP = c + base.I32_trunc_sat_f64_u(rb)
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(hP)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lk
	pA = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(pA)
	goto S
bN:
	li = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lj
	Fn797(m, b+1744, b+608)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pz == 7 {
		goto R
	}
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ee
	goto S
ax:
	Fn714(m, b+1744, w)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto d7
aw:
	rd = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	hR = c + base.I32_trunc_sat_f64_u(rd)
	lt = int64(*(*uint8)(unsafe.Add(a, uint32(hR)+5)))
	pE = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	bP = lt
	i9 = base.F64_convert_i32_s(pE)
	goto d6
d5:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ls
	Fn797(m, b+1744, b+640)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if pD != 7 {
		goto ax
	}
	goto aw
bP:
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eg
	eh = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eh
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eg
	hS = Fn1850(m, b+592, b+576)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aL) != 7 {
		goto d8
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	c3 = base.I32_trunc_sat_f64_u(dr)
	if c3 == 0 {
		c4 = c3
		ac = aL
		ds = dr
		goto T
	}
	if hS == 0 {
		c4 = c3
		ac = aL
		ds = dr
		goto T
	}
d9:
	hT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hT < 6 {
		goto ay
	}
	if hT&-129 == 67 {
		goto ay
	}
	lB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lE
	Fn801(m, b+1744, b+560, b+544)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
ay:
	lF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lG
	goto c
d8:
	if hS == 0 {
		bQ = aL
		goto bQ
	}
	goto d9
ea:
	Fn1758(m, 42, 3016)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	Fn1758(m, 42, 3632)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	if hY&8 == 0 {
		goto ea
	}
	aE = ay
	goto ao
dv:
	hW = c + pH + bm*24 + 8
	goto dw
dx:
	hX = 12
	goto dy
dA:
	hZ = ay<<3 + ay&-8 + 8
	goto dB
U:
	S = base.I32_trunc_sat_f64_u(i)
	h2 = 2147483647
	if uint32(S) < uint32(h2) {
		goto eb
	}
	h3 = h2
ec:
	ek = f & 4294967295
	el = ej
	dt = jb
ed:
	c5 = base.I32_trunc_sat_f64_u(dt)
	if c5 == 0 {
		goto d
	}
	T = c + c5
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if bn != 0 {
		goto ee
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = el
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dt
	pP = *(*int32)(unsafe.Add(a, uint32(T)))
	c6 = pP * 20
	az = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h4 = c6 + az
	if ek != 5 {
		goto ef
	}
	if c6 < 1 {
		goto d
	}
	bo = az
eg:
	h5 = c + bo
	pQ = *(*int32)(unsafe.Add(a, uint32(h5+4)))
	if pQ != h3 {
		goto eh
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(h5+18))))
	if pR&255 == 5 {
		U = bo
		goto r
	}
eh:
	h6 = bo + 20
	if h6 < h4 {
		bo = h6
		goto eg
	}
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eq
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mf
	iD = base.I32_wrap_i64(eq)
	if iD == 7 {
		goto az
	}
	if iD != 33 {
		goto ei
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mh
	Fn799(m, b+1728, b+288)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
aA:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ml
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bR
	iF = base.I32_wrap_i64(bR)
	if iF == 7 {
		bT = bR
		goto aB
	}
	if iF != 33 {
		goto ej
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mt
	Fn800(m, b+1744, b+256, b+240, b+224, b+208)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto c
bS:
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l5
	Fn797(m, b+1648, b+464)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	rf = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ej = l6
	jb = rf
	goto U
eb:
	h3 = S
	goto ec
aC:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mA
	qn = *(*int32)(unsafe.Add(a, _consts[52]))
	ri = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	iI = c + base.I32_trunc_sat_f64_u(ri)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+6)))
	iJ = iI + 12
	if bw != 0 {
		goto ek
	}
	iK = iJ
el:
	qo = *(*int32)(unsafe.Add(a, uint32(iK)))
	if bw != 0 {
		goto em
	}
	iL = 20
en:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c+qo+iL*aD+16))))
	if iM&1 == 0 {
		goto eo
	}
	qp = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if bw != 0 {
		goto ep
	}
	iN = aD*20 + 8
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(c+iN+qp)+4))
	if iO == 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(iO)
	es = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	mB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mF
	Fn1159(m, b+1744, b+336, b+320, b+304)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mH
	goto c
G:
	aD = dk + -1
	goto aC
aD:
	if dj != 0 {
		dk = dj
		goto G
	}
	goto d
aE:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto er
	}
	iB = 2147483647
es:
	if base.F64_ne(Y, Y) != 0 {
		goto et
	}
	iC = iB
eu:
	dj = iC
	goto aD
ee:
	if ek != 5 {
		goto ev
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if iq == 0 {
		goto d
	}
	p7 = 0
	p8 = *(*int32)(unsafe.Add(a, _consts[52]))
	p9 = *(*int32)(unsafe.Add(a, uint32(c+p8+bn*24)+8))
	bt = c + 17 + p9
	dg = p7
ew:
	qa = *(*int32)(unsafe.Add(a, uint32(bt+-5)))
	if qa != S {
		goto ex
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if qb&255 == 5 {
		aD = dg
		goto aC
	}
ex:
	ir = dg + 1
	if iq != ir {
		bt = bt + 12
		dg = ir
		goto ew
	}
	goto d
r:
	if U == 0 {
		goto d
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Y = base.F64_add(base.F64_div(base.F64_convert_i32_s(U-p6), float64(20)), float64(1))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	dj = base.I32_trunc_sat_f64_s(Y)
	goto aD
ef:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if h7&8 != 0 {
		goto ey
	}
	if c6 < 1 {
		goto d
	}
	aA = az
ez:
	c7 = c + aA
	pS = *(*int32)(unsafe.Add(a, uint32(c7)))
	if pS != h {
		goto eA
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	if h8 == S {
		U = aA
		goto r
	}
	em = int64(*(*uint8)(unsafe.Add(a, uint32(c7+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(h8)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = em
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l8
	pT = Fn1850(m, b+368, b+352)
	a = m.M
	if pT != 0 {
		U = aA
		goto r
	}
eA:
	h9 = aA + 20
	if h9 < h4 {
		aA = h9
		goto ez
	}
	goto d
ey:
	if h7&32 == 0 {
		goto eB
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ma
	ia = b + 1744
	pU = 0
	ib = *(*int32)(unsafe.Add(a, _consts[5]))
	rg = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bp = ib + base.I32_trunc_sat_f64_u(rg)
	pV = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	c8 = ib + pV
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+19)))
	bq = c9 & 31
	ic = *(*int32)(unsafe.Add(a, uint32(bp)))
	id = int32(1) << (uint(c9) % 32)
	if id < 16 {
		br = pU
		goto aF
	}
	if 15 < uint32(bq) {
		goto eC
	}
	aH = base.F64_convert_i32_u(int32(5) << (uint(bq) % 32))
eD:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto aG
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto aG
	}
	br = base.I32_trunc_sat_f64_s(aH)
aF:
	da = int32(int64(c8) + int64(int32(20)<<(uint(c9)%32)))
	if br == 0 {
		goto eE
	}
	base.MemoryFill(m, da, int32(0), br)
eE:
	if ic < 1 {
		goto eF
	}
	bs = 0
eG:
	pX = *(*int32)(unsafe.Add(a, uint32(c8+bs*20)))
	ie = pX
eH:
	aB = ie & int32(int64(int32(2)<<(uint(bq)%32))+int64(int32(-1)))
	if id < 32769 {
		goto eI
	}
	ig = 2
	ih = da + int32(uint32(aB)>>(uint(ig)%32))*20 + aB<<(uint(ig)%32)&12
	pY = *(*int32)(unsafe.Add(a, uint32(ih)))
	if pY != 0 {
		goto aH
	}
	ii = bs + 1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	db = ii
eJ:
	if db != ic {
		bs = db
		goto eG
	}
eF:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(ia))) = en
	*(*int64)(unsafe.Add(a, uint32(ia)+8)) = en
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	p1 = p0 & 223
	*(*uint8)(unsafe.Add(a, uint32(bp)+4)) = uint8(p1)
eB:
	il = c + az
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(il)+19)))
	im = int32(int64(il) + int64(int32(20)<<(uint(dc)%32)))
	in = h
eK:
	aC = in & int32(int64(int32(2)<<(uint(dc)%32))+int64(int32(-1)))
	if int32(1)<<(uint(dc)%32) < 32769 {
		goto eL
	}
	io = 2
	p2 = *(*int32)(unsafe.Add(a, uint32(im+int32(uint32(aC)>>(uint(io)%32))*20+aC<<(uint(io)%32)&12)))
	dd = p2
eM:
	if dd == 0 {
		goto d
	}
	de = az + -20 + dd*20
	df = c + de
	p4 = *(*int32)(unsafe.Add(a, uint32(df)))
	if p4 != h {
		goto eN
	}
	ip = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if ip == S {
		U = de
		goto r
	}
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(df)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ip)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eo
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mc
	p5 = Fn1850(m, b+400, b+384)
	a = m.M
	if p5 != 0 {
		U = de
		goto r
	}
eN:
	in = aC + 1
	goto eK
aG:
	pW = Fn1747(m, aH)
	a = m.M
	br = pW
	goto aF
eC:
	aH = base.F64_convert_i32_s(int32(10) << (uint(bq) % 32))
	goto eD
eO:
	ik = bs + 1
	*(*uint16)(unsafe.Add(a, uint32(ij))) = uint16(ik)
	db = ik
	goto eJ
aH:
	ie = aB + 1
	goto eH
eI:
	ij = da + aB>>3*20 + aB<<1&14
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(ij))))
	if pZ == 0 {
		goto eO
	}
	goto aH
eL:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(im+aC>>3*20+aC<<1&14))))
	dd = p3
	goto eM
ev:
	if bn == 1 {
		goto d
	}
	is = *(*int32)(unsafe.Add(a, _consts[52]))
	it = bn * 24
	iu = is + it
	iv = c + iu
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(iv)+6)))
	if 11 < uint32(bu) {
		goto eP
	}
	if bu == 0 {
		goto d
	}
	qc = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	dh = c + qc + 8
	di = 0
eQ:
	qd = *(*int32)(unsafe.Add(a, uint32(dh)))
	if qd == h {
		goto eR
	}
	iw = di + 1
	if bu != iw {
		dh = dh + 12
		di = iw
		goto eQ
	}
	goto d
aI:
	qf = *(*int32)(unsafe.Add(a, uint32(c+iy+it)+8))
	iz = c + qf + bv*12
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if iA == S {
		dk = bv
		goto G
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(iz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(iA)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ep
	md = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = me
	qg = Fn1850(m, b+448, b+432)
	a = m.M
	if qg == 0 {
		goto d
	}
	dk = bv
	goto G
eR:
	bv = di + 1
	iy = is
	goto aI
eP:
	ix = Fn942(m, iu, bu, h)
	a = m.M
	if ix == 0 {
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, _consts[52]))
	bv = ix
	iy = qe
	goto aI
er:
	iB = -2147483648
	goto es
et:
	iC = 0
	goto eu
az:
	rh = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	iE = c + base.I32_trunc_sat_f64_u(rh)
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(iE)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mk
	qk = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_s(qk)
	goto aA
ei:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mj
	Fn797(m, b+1744, b+272)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if qj == 7 {
		goto az
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = er
	goto aA
aB:
	jc = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	iG = base.I32_trunc_sat_f64_u(jc)
	if iG == c5 {
		goto l
	}
	iH = 0
	if base.B2i32(bT == 7)&base.B2i32(iG == iH) == iH {
		el = bT
		dt = jc
		goto ed
	}
	goto l
ej:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mx
	Fn797(m, b+1744, b+192)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bS
	my = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = my
	if bS == 0 {
		goto l
	}
	bT = bS
	goto aB
eo:
	if iM&8 == 0 {
		goto aT
	}
	goto l
ek:
	iK = c + qn + bw*24 + 8
	goto el
em:
	iL = 12
	goto en
ep:
	iN = aD<<3 + aD&-8 + 8
	goto eq
ap:
	rj = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rj))+4)))
	bG = base.F64_convert_i32_u(qx & 1)
	goto F
ds:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mO
	Fn797(m, b+1728, b+144)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if qw != 7 {
		goto du
	}
	goto ap
dt:
	if base.B2i32(eu == 0) != 0 {
		bG = base.F64_convert_i32_u(int32(1))
		goto F
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mM
	dl = b + 160
	bU = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	if bU != 1 {
		goto eS
	}
	jf = *(*float64)(unsafe.Add(a, uint32(dl)))
	jg = float64(0)
	bx = base.F64_gt(jf, jg) | base.F64_lt(jf, jg)
H:
	bG = base.F64_convert_i32_u(base.B2i32(bx == 0))
	goto F
eS:
	du = *(*float64)(unsafe.Add(a, uint32(dl)))
	if bU&-129 == 67 {
		qs = 0
		qt = *(*int32)(unsafe.Add(a, _consts[5]))
		qu = *(*int32)(unsafe.Add(a, uint32(qt+base.I32_trunc_sat_f64_u(du))))
		bx = base.B2i32(qu != qs)
		goto H
	}
	if bU == 4 {
		bx = base.F64_ne(du, float64(0))
		goto H
	}
	bx = base.B2i32(base.I32_trunc_sat_f64_u(du) != 0)
	goto H
dm:
	iT = c + iR
	iU = aE << 3
	*(*float64)(unsafe.Add(a, uint32(iT+iU+aE&-8+8))) = jh
	*(*uint8)(unsafe.Add(a, uint32(iT+aE+iU&-64))) = uint8(bV)
	goto dn
aJ:
	qP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(qP+int32(uint32(v)>>4)))) = uint8(qG)
	goto h
dr:
	if v&8191 != 0 {
		goto h
	}
	goto aJ
dq:
	qJ = 0
	qK = *(*int32)(unsafe.Add(a, _consts[57]))
	dn = qK + dm*12
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+2)))
	if qL&8 == qJ {
		i0 = dm
		goto eT
	}
	qM = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	i0 = qM
eT:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(dn))))
	qO = base.I32_rem_u_s(v-i0<<13, qN)
	if qO == 0 {
		goto aJ
	}
	goto h
	goto h
}
func Fn858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h float64
	var i, j int64
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(h))+4)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f & 1)
b:
	m.G0 = b + 16
	return
a:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn534(m, l0, b, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ga, k, gb, co, nq, nr, cp, gc, bo, gd, cq, ns, nt, ge, gf, gg int64
	var gh, gi, gj, gk, gl, cr, nu, nv, gm, gn, gp, bp, nw, nx, dK, ny int64
	var nz, gq, cs, bq, dL, gr, gs, gt, l, gu int64
	var nA, b, dM, gv, gw, br, dN, dO, gx, gy, t, v, gz, X, gA, Y int32
	var s, Z, D, dP, bs, d, c, f, g, e, i, j, u, ct, nB, nC int32
	var gB, gC, gD, nD, gE, cu, nE, nF, gF, gG, cv, gH, nG, gI, nH, nI int32
	var bt, bu, ah, gJ, gK, ar, nJ, gL, gM, cw, dQ, nK, gN, gO, P, dR int32
	var cx, dS, nL, gP, dT, dU, nM, gQ, cy, gR, nN, gS, cz, nO, gT, A int32
	var gU, dV, aS, nP, nQ, gV, gW, cA, nR, dW, gX, cB, nS, nT, gY, gZ int32
	var dX, nU, nV, g0, aT, nW, nX, g1, g2, I, cC, g3, g4, g5, g6, g7 int32
	var J, E, g8, dY, dZ, d0, d1, g9, nY, nZ, d2, d3, ha, n0, hb, n1 int32
	var hc, hd, he, hf, hg, hh, hi, hj, n2, n3, hk, hl, hm, cD, n4, n5 int32
	var n6, hn, n7, ho, hp, n8, hq, d4, hr, d5, n9, hs, as, oa, ht, cE int32
	var d6, aU, ob, oc, od, oe, of, og, oh, bv, hu, d7, hv, oi, hw, hx int32
	var hy, hz, hA, oj, ok, ol, om, on, hB, d8, oo, hC, d9, hD, ea, op int32
	var hE, at, oq, hF, cF, eb, aV, or, os, ot, ou, ov, ow, ox, bw, hG int32
	var ec, hH, oy, hI, hJ, hK, hL, hM, oz, hN, oA, oB, hO, hP, hQ, cG int32
	var oC, oD, cH, ed, hR, oE, hS, oF, hT, ee, hU, ef, oG, hV, au, oH int32
	var hW, cI, eg, aW, oI, oJ, oK, oL, oM, oN, oO, bx, hX, eh, hY, oP int32
	var hZ, h0, h1, h2, h3, oQ, ei, oR, oS, h4, oT, oU, h5, h6, h7, by int32
	var ej, oV, h8, ek, h9, el, oW, ia, av, oX, ib, cJ, em, aX, oY, oZ int32
	var o0, o1, o2, o3, o4, bz, ic, en, id, o5, ie, ig, ih, ii, ij, o6 int32
	var ik, o7, o8, il, im, in, cK, io, ip, iq, ir, o9, is, eo, it, ep int32
	var pa, iu, aw, pb, iv, cL, eq, aY, pc, pd, pe, pf, pg, ph, pi, bA int32
	var iw, er, ix, pj, iy, iz, iA, iB, iC, iD, pk, iE, es, iF, et, pl int32
	var iG, ax, pm, iH, cM, eu, aZ, pn, po, pp, pq, pr, ps, pt, bB, iI int32
	var ev, iJ, pu, iK, iL, iM, iN, iO, pv, cN, iP, bC, a0, cO, iQ, pw int32
	var iR, px, iS, ew, iT, ex, py, iU, ay, pz, iV, cP, ey, a1, pA, pB int32
	var pC, pD, pE, pF, pG, bD, iW, ez, iX, pH, iY, iZ, i0, i1, pI, bE int32
	var eA, pJ, i2, pK, i3, eB, i4, eC, pL, i5, az, pM, i6, cQ, eD, a2 int32
	var pN, pO, pP, pQ, pR, pS, pT, bF, i7, eE, i8, pU, i9, ja, jb, jc int32
	var pV, eF, jd, je, pW, pX, bG, bH, ai, jf, jg, eG, jh, ji, cR, jj int32
	var jk, pY, cS, jl, eH, jm, jn, jo, cT, cU, jp, pZ, jq, bI, jr, eI int32
	var aA, bJ, bK, bL, p0, p1, js, jt, K, cV, ju, jv, jw, jx, jy, L int32
	var aj, eJ, eK, eL, jz, p2, p3, eM, eN, p4, jA, a3, bM, bN, eO, bO int32
	var p5, bP, bQ, ak, jB, cW, eP, jC, jD, aB, eQ, eR, p6, jE, a4, jF int32
	var p7, jG, cX, p8, jH, aC, jI, eS, bR, bS, a5, eT, p9, qa, jJ, jK int32
	var al, cY, jL, cZ, jM, jN, eU, qb, jO, jP, bT, a6, jQ, bU, c0, eV int32
	var jR, jS, jT, qc, qd, jU, jV, eW, eX, jW, qe, qf, jX, jY, eY, jZ int32
	var c1, eZ, j0, e0, j1, j2, qg, qh, j3, qi, qj, j4, j5, Q, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, qk, ql, kg, kh, R, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, qm, ks, qn, qo, a7, qp, kt, qq, qr int32
	var ku, kv, kw, e1, e2, a8, kx, ky, qs, e3, qt, c2, c3, kz, kA, kB int32
	var kC, e4, c4, kD, kE, kF, qu, qv, kG, c5, kH, kI, kJ, e5, kK, kL int32
	var qw, kM, qx, qy, qz, qA, qB, kN, qC, qD, kO, kP, kQ, bV, kR, qE int32
	var e6, aD, kS, c6, bW, a9, kT, kU, ba, bb, kV, qF, qG, kW, kX, aE int32
	var qH, qI, kY, kZ, aF, e7, k0, k1, k2, x, bX, k3, k4, y, bY, qJ int32
	var e8, qK, k5, qL, k6, k7, k8, k9, la, lb, lc, ld, qM, le, e9, fa int32
	var lf, fb, fc, qN, c7, fd, qO, qP, lg, lh, c8, li, fe, qQ, ff, qR int32
	var qS, bZ, qT, fg, qU, lj, qV, lk, ll, lm, ln, lo, lp, lq, lr, qW int32
	var ls, fh, fi, lt, fj, fk, qX, c9, fl, qY, qZ, lu, lv, da, lw, fm int32
	var q0, fn, q1, q2, b0, lx, ly, lz, lA, db, dc, dd, de, fo, lB, fp int32
	var lC, q3, q4, lD, lE, lF, b1, am, an, ao, df, fq, lG, lH, q5, q6 int32
	var lI, lJ, lK, b2, dg, lL, lM, fr, fs, dh, lN, di, ap, aa, bc, q7 int32
	var q8, lO, lP, b3, q9, ra, b4, b5, ft, lQ, ab, ac, ad, fu, dj, lR int32
	var lS, rb, rc, lT, lU, lV, b6, h, q, p, r, bd, be, bf, aq, lW int32
	var lX, lY, w, dk, fv, lZ, dl, l9, ma, mb, fw, dm, mc, md, me, rd int32
	var re, fx, bg, ae, fy, mf, fz, b7, mg, rf, rg, bh, dn, fA, fB, rh int32
	var fC, bi, ri, mh, b8, do, rj, fD, S, fE, mi, dp, mj, mk, ml, fF int32
	var dq, mm, mn, fG, fH, F, fI, rk, mo, rl, mp, mq, rm, mr, rn, aG int32
	var fJ, ms, dr, mt, mu, mv, fK, ds, mw, mx, my, ro, fL, bj, rp, rq int32
	var rr, fM, mz, dt, mA, mB, mC, fN, du, mD, mE, mF, rs, rt, fO, mG int32
	var dv, mH, mI, mJ, fP, dw, mK, mL, dx, mM, mN, mO, ru, mP, fQ, mQ int32
	var fR, rv, mR, aH, rw, mS, dy, fS, bk, rx, ry, rz, rA, rB, rC, rD int32
	var b9, mT, fT, mU, rE, mV, mW, mX, mY, mZ, rF, rG, dz int32
	var dA, rH, n, rI, T, rJ, N, aI, dB, bl, rK, rL, rM, B, rN, fU float64
	var fV, dC, ca, rO, U, rP, O, rQ, dD, bm, rR, cb, m0, rS, cc, m1 float64
	var rT, rU, cd, m2, rV, rW, ce, m3, rX, rY, cf, m4, rZ, cg, m5, r0 float64
	var ch, m6, r1, ci, m7, r2, aJ, dE, bn, m8, fW, C, fX, r3, r4, V float64
	var m9, r5, G, r6, H, na, r7, aK, fY, fZ, f0, nb, f1, aL, aM, f2 float64
	var cj, r8, aN, f3, f4, f5, nc, f6, aO, aP, f7, ck, cl, r9, dF, sa float64
	var sb, nd, af, ne, sc, sd, aQ, aR, se, nf, ng, sf, nh, sg, ni, nj float64
	var sh, nk, dG, cm, f8, si, nl, dH, ag, f9, sj, nm, dI, sk, sl, z float64
	var W, dJ, sm, o, nn, sn, so, sp, sq, no, sr, ss, st, cn, np, su float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nH, nJ, nK, oi, oy, oP, o5, pj, pu, pH, pU, pW, pY, p5, qb, qt
	_, _, _, _, _, _, _ = qK, qL, qN, qU, qV, qX, rE
	ga = 0
	nA = m.G0
	b = nA - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	dM = l5 & 144
	if dM != 0 {
		goto a4
	}
	dA = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dA
	rH = *(*float64)(unsafe.Add(a, _consts[59]))
	gv = base.I32_trunc_sat_f64_u(rH)
	gw = 2147483647
	if uint32(gv) < uint32(gw) {
		goto a6
	}
	br = gw
a7:
	dN = l6 << 3
	dO = br + dN
	gx = l7 << 2
	gy = dO + gx
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if l6 < 1 {
		goto K
	}
	if dN == 0 {
		goto K
	}
	base.MemoryFill(m, t+br, int32(255), dN)
K:
	v = base.I32_trunc_sat_f64_s(dA)
	gz = t + l0
	X = t + br
	gA = 6
	Y = t + dO
	s = t + l1
	Z = s + 4
	D = t + gy
	dP = D + gx
	bs = 0
	d = bs
	c = l8
	n = dA
	k = 1
	f = bs
	g = bs
	e = bs
	i = bs
a:
	j = gz + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 8 < uint32(u) {
		goto a8
	}
	switch u + -1 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	if uint32(u) < 7 {
		goto bb
	}
	nH = base.B2i32(u != 7)
	if u != 7 {
		aI = float64(0)
		goto bc
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aI = base.F64_convert_i32_u(nI)
bc:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ar = base.I32_trunc_sat_f64_s(aI)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	nJ = base.B2i32(u == 7)
	if u == 7 {
		goto be
	}
	dB = float64(38)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dB
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	nq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = nr
	Fn1860(m, b+208, b+16, b)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bl, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(bl, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cw = base.I32_trunc_sat_f64_s(bl)
bg:
	dQ = l0 + gA + f
	nK = base.B2i32(bt == 65535)
	if ah != 0 {
		goto N
	}
	if u != 7 {
		goto O
	}
	rK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rK, float64(0)) != 0 {
		goto O
	}
	if ar&-1024 == 55296 {
		goto N
	}
O:
	gN = c + bt
	if gN < l2 {
		goto bh
	}
	gO = l2
bi:
	if bt == 65535 {
		goto bj
	}
	P = gO
bk:
	rL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto bl
	}
	if u == 7 {
		goto bm
	}
	if P <= c {
		A = c
		goto c
	}
	dR = Z + c<<1
	cx = c
bn:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if 255 < uint32(dS) {
		A = cx
		goto c
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(dS)>>3)))))
	if int32(uint32(nL)>>(uint(dS&7)%32))&1 == 0 {
		A = cx
		goto c
	}
	gP = cx + 1
	if P != gP {
		dR = dR + 2
		cx = gP
		goto bn
	}
v:
	A = P
c:
	gU = A - c
	if gU < bu {
		goto bo
	}
	dV = c + bu
bp:
	ab = gU
	ac = A
	W = base.F64_convert_i32_s(dV)
	ad = dV
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	fu = ab
	dj = ac
	dJ = W
	lR = ad
bq:
	if bu <= fu {
		goto br
	}
	h = d
	o = dJ
	l = 1
	q = g
	p = e
	r = i
b:
	if p != 0 {
		goto bs
	}
	dz = -1
w:
	m.G0 = b + 224
	return dz
a4:
	dA = float64(0)
	goto a5
a6:
	br = gv
	goto a7
bt:
	dz = -1
	goto w
N:
	if bt == 65535 {
		goto bu
	}
	dg = bt
bv:
	if dg != 0 {
		goto bw
	}
	fu = 0
	dj = c
	dJ = dB
	lR = c
	goto bq
a8:
	if 19 < uint32(u) {
		goto bx
	}
	switch u + -11 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	default:
	}
	if 10 < base.I32_extend8_s(u) {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	pW = base.B2i32(u != 9)
	if u != 9 {
		aJ = float64(0)
		goto bH
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aJ = base.F64_convert_i32_u(pX)
bH:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	eG = base.I32_trunc_sat_f64_s(aJ)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if u == 9 {
		goto bJ
	}
	dE = float64(6)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dE
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	nu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nv
	Fn1860(m, b+208, b+80, b+64)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bn, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(bn, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cR = base.I32_trunc_sat_f64_s(bn)
bL:
	jj = f + l0
	jk = jj + 8
	pY = base.B2i32(bG == 65535)
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto R
	}
	if base.F64_ne(fW, float64(0)) != 0 {
		goto R
	}
	if base.F64_eq(m8, float64(0)) != 0 {
		goto bM
	}
R:
	if bG == 65535 {
		goto bN
	}
	cS = bG
bO:
	if cS != 0 {
		goto bP
	}
	df = c
	f9 = dE
	fq = 0
	lG = c
bQ:
	if bH <= fq {
		goto bR
	}
	h = d
	o = f9
	l = 1
	q = g
	p = e
	r = i
	goto b
ba:
	cu = c - g
	if cu < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cu {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rJ, float64(0)) != 0 {
		goto bS
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(s+cu<<1)+4)))
	N = base.F64_convert_i32_u(nE)
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto S
	}
	cv = base.I32_trunc_sat_f64_s(N)
bU:
	gb = 1
	if 255 < cv {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	gH = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j+cv>>3+gH))))
	if int32(uint32(nG)>>(uint(cv&7)%32))&gH == 0 {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto bV
	}
	gI = 1
bW:
	c = gI + c
	n = N
	k = 1
	f = f + 33
	goto a
a9:
	ct = c - g
	if ct < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= ct {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rI, float64(0)) != 0 {
		goto bX
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(s+ct<<1)+4)))
	T = base.F64_convert_i32_u(nB)
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto T
	}
	gD = base.I32_trunc_sat_f64_s(T)
bZ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gD == nD {
		goto b0
	}
	h = d
	o = T
	l = 1
	q = g
	p = e
	r = i
	goto b
bX:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+ct)+4)))
	T = base.F64_convert_i32_u(nC)
	goto bY
T:
	if base.F64_lt(T, float64(0)) != 0 {
		goto b1
	}
	gB = 2147483647
b2:
	if base.F64_ne(T, T) != 0 {
		goto b3
	}
	gC = gB
b4:
	gD = gC
	goto bZ
b1:
	gB = -2147483648
	goto b2
b3:
	gC = 0
	goto b4
b0:
	if g != 0 {
		goto b5
	}
	gE = 1
b6:
	c = gE + c
	n = T
	k = 1
	f = f + 2
	goto a
b5:
	gE = -1
	goto b6
bS:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+cu)+4)))
	N = base.F64_convert_i32_u(nF)
	goto bT
S:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b7
	}
	gF = 2147483647
b8:
	if base.F64_ne(N, N) != 0 {
		goto b9
	}
	gG = gF
ca:
	cv = gG
	goto bU
b7:
	gF = -2147483648
	goto b8
b9:
	gG = 0
	goto ca
bV:
	gI = -1
	goto bW
bb:
	switch u + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	if 1 < uint32((u+-5)&255) {
		goto cd
	}
	aT = c - g
	if aT < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aT {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto ce
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<1)+4)))
	O = base.F64_convert_i32_u(nW)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_s(O)
cg:
	cC = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rQ, float64(0)) != 0 {
		J = I
		E = cC
		goto g
	}
	if g != 0 {
		goto x
	}
	if uint32(I+-56320) < 4294966272 {
		goto x
	}
	if l2 <= aT+1 {
		goto x
	}
	g3 = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<(uint(g3)%32)+6))))
	if g4&64512 != 56320 {
		J = I
		E = g3
		goto g
	}
	g7 = I<<10 + g4 + -56613888
ch:
	J = g7
	E = 2
g:
	if u == 5 {
		goto ci
	}
	if g != 0 {
		goto cj
	}
	g8 = E
ck:
	hf = g8
	dD = float64(1)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nt
	hg = hf + c
	Fn1860(m, b+208, b+48, b+32)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bm, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bm, float64(2.147483648e+09)) == 0 {
		goto V
	}
	c = hg
	n = dD
	k = 1
	f = base.I32_trunc_sat_f64_s(bm)
	goto a
L:
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cm
	}
	gJ = 2147483647
cn:
	if base.F64_ne(aI, aI) != 0 {
		goto co
	}
	gK = gJ
cp:
	ar = gK
	goto bd
cm:
	gJ = -2147483648
	goto cn
co:
	gK = 0
	goto cp
be:
	dB = float64(8)
	goto bf
M:
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cq
	}
	gL = 2147483647
cr:
	if base.F64_ne(bl, bl) != 0 {
		goto cs
	}
	gM = gL
ct:
	cw = gM
	goto bg
cq:
	gL = -2147483648
	goto cr
cs:
	gM = 0
	goto ct
bh:
	gO = gN
	goto bi
bj:
	P = l2
	goto bk
bl:
	if u == 7 {
		goto cu
	}
	if P <= c {
		A = c
		goto c
	}
	cy = c
cv:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cy))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(gR)>>3)))))
	if int32(uint32(nN)>>(uint(gR&7)%32))&1 == 0 {
		A = cy
		goto c
	}
	gS = cy + 1
	if P != gS {
		cy = gS
		goto cv
	}
	goto v
bm:
	if P <= c {
		A = c
		goto c
	}
	dT = Z + c<<1
	dU = c
cw:
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ar != nM {
		A = dU
		goto c
	}
	gQ = dU + 1
	if P != gQ {
		dT = dT + 2
		dU = gQ
		goto cw
	}
	goto v
cu:
	if 255 < ar {
		A = c
		goto c
	}
	if P <= c {
		A = c
		goto c
	}
	cz = c
cx:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cz))))
	if ar != nO {
		A = cz
		goto c
	}
	gT = cz + 1
	if P != gT {
		cz = gT
		goto cx
	}
	goto v
bo:
	dV = A
	goto bp
cc:
	cB = c - g
	if cB < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rO, float64(0)) != 0 {
		goto cy
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(s+cB<<1)+4)))
	U = base.F64_convert_i32_u(nS)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = U
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dX = base.I32_trunc_sat_f64_s(U)
cA:
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dX == nU {
		goto X
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if dX == nV {
		goto X
	}
	h = d
	o = U
	l = 1
	q = g
	p = e
	r = i
	goto b
cb:
	aS = c - g
	if aS < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aS {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rM, float64(0)) != 0 {
		goto cB
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1)+4)))
	B = base.F64_convert_i32_u(nP)
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	cA = base.I32_trunc_sat_f64_s(B)
cD:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cA == nR {
		goto cE
	}
	h = d
	o = B
	l = 1
	q = g
	p = e
	r = i
	goto b
cB:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aS)+4)))
	B = base.F64_convert_i32_u(nQ)
	goto cC
Y:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cF
	}
	gV = 2147483647
cG:
	if base.F64_ne(B, B) != 0 {
		goto cH
	}
	gW = gV
cI:
	cA = gW
	goto cD
cF:
	gV = -2147483648
	goto cG
cH:
	gW = 0
	goto cI
cE:
	cp = 1
	if uint32(cA) < 55296 {
		ca = B
		bo = cp
		goto k
	}
	rN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rN, float64(0)) != 0 {
		ca = B
		bo = cp
		goto k
	}
	if 56319 < uint32(cA) {
		ca = B
		bo = cp
		goto k
	}
	if l2 <= aS+1 {
		ca = B
		bo = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1+6))))
	if 56319 < uint32(dW) {
		goto cJ
	}
	fU = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fU
	if uint32(dW) < 56320 {
		dC = fU
		goto cL
	}
	if uint32(dW) < 57344 {
		goto cM
	}
	fV = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fV
	dC = fV
cL:
	gc = 2
	if base.F64_ne(dC, float64(0)) != 0 {
		h = d
		o = dC
		l = gc
		q = g
		p = e
		r = i
		goto b
	}
	ca = dC
	bo = gc
k:
	if g != 0 {
		goto cO
	}
	gX = 1
cP:
	c = gX + c
	n = ca
	k = bo
	f = f + 3
	goto a
cJ:
	fU = float64(1)
	goto cK
cM:
	fV = float64(1)
	goto cN
cO:
	gX = -1
	goto cP
cy:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(s+cB)+4)))
	U = base.F64_convert_i32_u(nT)
	goto cz
W:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cQ
	}
	gY = 2147483647
cR:
	if base.F64_ne(U, U) != 0 {
		goto cS
	}
	gZ = gY
cT:
	dX = gZ
	goto cA
cQ:
	gY = -2147483648
	goto cR
cS:
	gZ = 0
	goto cT
X:
	if g != 0 {
		goto cU
	}
	g0 = 1
cV:
	c = g0 + c
	n = U
	k = 1
	f = f + 5
	goto a
cU:
	g0 = -1
	goto cV
cd:
	if u != 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	dz = c
	goto w
ce:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(s+aT)+4)))
	O = base.F64_convert_i32_u(nX)
	goto cf
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cW
	}
	g1 = 2147483647
cX:
	if base.F64_ne(O, O) != 0 {
		goto cY
	}
	g2 = g1
cZ:
	I = g2
	goto cg
cW:
	g1 = -2147483648
	goto cX
cY:
	g2 = 0
	goto cZ
x:
	if c == g {
		J = I
		E = cC
		goto g
	}
	if g == 0 {
		J = I
		E = cC
		goto g
	}
	if uint32(I+-57344) < 4294966272 {
		J = I
		E = cC
		goto g
	}
	g5 = 1
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<(uint(g5)%32)+2))))
	if g6&64512 != 55296 {
		J = I
		E = g5
		goto g
	}
	g7 = I + g6<<10 + -56613888
	goto ch
ci:
	if J < 256 {
		goto c0
	}
	gd = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dY == 0 {
		h = d
		o = O
		l = gd
		q = g
		p = e
		r = i
		goto b
	}
	dZ = dY + -1
	d0 = 0
c1:
	d1 = (dZ + d0) >> 1
	g9 = j + 35 + d1<<3
	nY = *(*int32)(unsafe.Add(a, uint32(g9)))
	if nY <= J {
		goto c2
	}
	d2 = d1 + -1
	d3 = d0
c3:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto c1
	}
	h = d
	o = O
	l = gd
	q = g
	p = e
	r = i
	goto b
cj:
	g8 = 0 - E
	goto ck
Z:
	hf = hd
	dD = base.F64_convert_i32_u(he<<3 + 35)
	goto cl
c4:
	if g != 0 {
		goto c5
	}
	hc = E
c6:
	hd = hc
	he = dY
	goto Z
c0:
	ha = 3
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+J>>(uint(ha)%32)+ha))))
	if int32(uint32(n0)>>(uint(J&7)%32))&1 != 0 {
		goto c7
	}
	h = d
	o = O
	l = 1
	q = g
	p = e
	r = i
	goto b
c2:
	nZ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if J <= nZ {
		goto c4
	}
	d2 = dZ
	d3 = d1 + 1
	goto c3
c7:
	if g != 0 {
		goto c8
	}
	hb = E
c9:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hd = hb
	he = n1
	goto Z
c8:
	hb = 0 - E
	goto c9
c5:
	hc = 0 - E
	goto c6
V:
	if base.F64_lt(bm, float64(0)) != 0 {
		goto da
	}
	hh = 2147483647
db:
	if base.F64_ne(bm, bm) != 0 {
		goto dc
	}
	hi = hh
dd:
	c = hg
	n = dD
	k = 1
	f = hi
	goto a
da:
	hh = -2147483648
	goto db
dc:
	hi = 0
	goto dd
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	df = am
	f9 = ag
	fq = an
	lG = ao
	goto bQ
aa:
	am = c
	ag = dE
	an = jl
	ao = c
	goto f
bx:
	if u != 32 {
		goto de
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	p5 = base.B2i32(bO == 65535)
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto df
	}
	if base.F64_eq(fX, float64(0)) != 0 {
		goto dg
	}
df:
	jB = 0
	if bO == 65535 {
		goto dh
	}
	cW = bO
di:
	if cW != 0 {
		goto dj
	}
	de = c
	f8 = n
	fo = jB
	dL = k
	lB = c
dk:
	if fo < bQ {
		h = d
		o = f8
		l = dL
		q = g
		p = e
		r = i
		goto b
	}
	fp = f + 8
	if fo <= bQ {
		c = de
		n = f8
		k = dL
		f = fp
		goto a
	}
	lC = e + 1
	q3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if lC*20 <= q3 {
		goto dl
	}
	Fn851(m, b+208, e)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto d
	}
dl:
	si = *(*float64)(unsafe.Add(a, _consts[62]))
	lD = e*20 + base.I32_trunc_sat_f64_u(si)
	lE = 2147483647
	if uint32(lD) < uint32(lE) {
		goto dm
	}
	lF = lE
dn:
	b1 = t + lF
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fp
	nl = float64(0)
	if base.F64_ne(fX, nl) != 0 {
		goto do
	}
	dH = nl
dp:
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dH
	c = de
	n = dH
	k = gr
	f = fp
	e = lC
	goto a
bG:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if uint32(iP) <= uint32(cN) {
		je = d
		goto dq
	}
	bC = d
	a0 = X + cN<<3
	cO = cN << 1
	iQ = iP - cN
dr:
	pw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if pw != -1 {
		goto ds
	}
	bE = bC
dt:
	eA = a0 + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pJ != -1 {
		goto du
	}
	eF = bE
dv:
	jd = iQ + -1
	if jd != 0 {
		bC = eF
		a0 = a0 + 8
		cO = cO + 2
		iQ = jd
		goto dr
	}
	je = eF
dq:
	d = je
	f = f + 5
	goto a
bC:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iD = d + 1
	pk = *(*int32)(unsafe.Add(a, _consts[63]))
	if iD<<3 <= pk {
		goto dw
	}
	iE = b + 208
	es = d << 3
	iF = es + 8
	et = *(*int32)(unsafe.Add(a, _consts[63]))
	if iF <= et {
		goto dx
	}
	if et != 0 {
		goto dy
	}
	cg = float64(4096)
dz:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	iG = base.I32_trunc_sat_f64_s(cg)
dA:
	ax = iG
dB:
	if ax < iF {
		ax = ax << 1
		goto dB
	}
	if uint32(ax) < 8193 {
		goto dC
	}
	pm = Fn1760(m, ax, 0)
	a = m.M
	bB = pm
y:
	iI = 2147483647
	if uint32(bB) < uint32(iI) {
		goto dD
	}
	ev = iI
dE:
	m5 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m5, float64(0)) != 0 {
		goto ac
	}
	if es == 0 {
		goto ac
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, iJ+ev, iJ+base.I32_trunc_sat_f64_u(m5), es)
ac:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	pu = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(ev)
	*(*int32)(unsafe.Add(a, _consts[63])) = ax
dx:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(iE))) = gj
dw:
	r0 = *(*float64)(unsafe.Add(a, _consts[64]))
	iK = d<<3 + base.I32_trunc_sat_f64_u(r0)
	iL = 2147483647
	if uint32(iK) < uint32(iL) {
		goto dF
	}
	iM = iL
dG:
	iN = t + iM
	*(*int32)(unsafe.Add(a, uint32(iN))) = iC | 65536
	iO = Y + iC<<2
	pv = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = pv
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	d = iD
	f = f + 3
	goto a
bE:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ip = Y + io<<2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = d + 1
	o9 = *(*int32)(unsafe.Add(a, _consts[63]))
	if ir<<3 <= o9 {
		goto dH
	}
	is = b + 208
	eo = d << 3
	it = eo + 8
	ep = *(*int32)(unsafe.Add(a, _consts[63]))
	if it <= ep {
		goto dI
	}
	if ep != 0 {
		goto dJ
	}
	cf = float64(4096)
dK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	iu = base.I32_trunc_sat_f64_s(cf)
dL:
	aw = iu
dM:
	if aw < it {
		aw = aw << 1
		goto dM
	}
	if uint32(aw) < 8193 {
		goto dN
	}
	pb = Fn1760(m, aw, 0)
	a = m.M
	bA = pb
z:
	iw = 2147483647
	if uint32(bA) < uint32(iw) {
		goto dO
	}
	er = iw
dP:
	m4 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m4, float64(0)) != 0 {
		goto ae
	}
	if eo == 0 {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, ix+er, ix+base.I32_trunc_sat_f64_u(m4), eo)
ae:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	pj = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(er)
	*(*int32)(unsafe.Add(a, _consts[63])) = aw
dI:
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(is))) = gi
dH:
	rZ = *(*float64)(unsafe.Add(a, _consts[64]))
	iy = d<<3 + base.I32_trunc_sat_f64_u(rZ)
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dQ
	}
	iA = iz
dR:
	iB = t + iA
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iB))) = io | 65536
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq + 1
	d = ir
	f = f + 3
	goto a
bD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ed = cH << 2
	hR = *(*int32)(unsafe.Add(a, uint32(Y+ed)))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if oE <= hR {
		goto dS
	}
	hS = d + 1
	oF = *(*int32)(unsafe.Add(a, _consts[63]))
	if hS<<3 <= oF {
		goto dT
	}
	hT = b + 208
	ee = d << 3
	hU = ee + 8
	ef = *(*int32)(unsafe.Add(a, _consts[63]))
	if hU <= ef {
		goto dU
	}
	if ef != 0 {
		goto dV
	}
	cd = float64(4096)
dW:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto af
	}
	hV = base.I32_trunc_sat_f64_s(cd)
dX:
	au = hV
dY:
	if au < hU {
		au = au << 1
		goto dY
	}
	if uint32(au) < 8193 {
		goto dZ
	}
	oH = Fn1760(m, au, 0)
	a = m.M
	bx = oH
A:
	hX = 2147483647
	if uint32(bx) < uint32(hX) {
		goto d0
	}
	eh = hX
d1:
	m2 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto ag
	}
	if ee == 0 {
		goto ag
	}
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, hY+eh, hY+base.I32_trunc_sat_f64_u(m2), ee)
ag:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	oP = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, _consts[63])) = au
dU:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(hT))) = gg
dT:
	rV = *(*float64)(unsafe.Add(a, _consts[64]))
	hZ = d<<3 + base.I32_trunc_sat_f64_u(rV)
	h0 = 2147483647
	if uint32(hZ) < uint32(h0) {
		goto d2
	}
	h1 = h0
d3:
	h2 = t + h1
	*(*int32)(unsafe.Add(a, uint32(h2))) = cH | 131072
	h3 = D + ed
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(h3))) = c
	d = hS
	f = f + 12
	goto a
bA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	d8 = d + 1
	oo = *(*int32)(unsafe.Add(a, _consts[63]))
	if d8<<3 <= oo {
		goto d4
	}
	hC = b + 208
	d9 = d << 3
	hD = d9 + 8
	ea = *(*int32)(unsafe.Add(a, _consts[63]))
	if hD <= ea {
		goto d5
	}
	if ea != 0 {
		goto d6
	}
	cc = float64(4096)
d7:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	hE = base.I32_trunc_sat_f64_s(cc)
d8:
	at = hE
d9:
	if at < hD {
		at = at << 1
		goto d9
	}
	if uint32(at) < 8193 {
		goto ea
	}
	oq = Fn1760(m, at, 0)
	a = m.M
	bw = oq
B:
	hG = 2147483647
	if uint32(bw) < uint32(hG) {
		goto eb
	}
	ec = hG
ec:
	m1 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m1, float64(0)) != 0 {
		goto ai
	}
	if d9 == 0 {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, hH+ec, hH+base.I32_trunc_sat_f64_u(m1), d9)
ai:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	oy = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(ec)
	*(*int32)(unsafe.Add(a, _consts[63])) = at
d5:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(hC))) = gf
d4:
	rT = *(*float64)(unsafe.Add(a, _consts[64]))
	hI = d<<3 + base.I32_trunc_sat_f64_u(rT)
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto ed
	}
	hK = hJ
ee:
	hL = t + hK
	*(*int32)(unsafe.Add(a, uint32(hL))) = hB | 131072
	hM = D + hB<<2
	oz = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(hM))) = c
	hN = e + 1
	oA = *(*int32)(unsafe.Add(a, _consts[61]))
	if hN*20 <= oA {
		goto ef
	}
	Fn851(m, b+208, e)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto d
	}
ef:
	rU = *(*float64)(unsafe.Add(a, _consts[62]))
	hO = e*20 + base.I32_trunc_sat_f64_u(rU)
	hP = 2147483647
	if uint32(hO) < uint32(hP) {
		goto eg
	}
	hQ = hP
eh:
	cG = t + hQ
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(j)+7))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = oC
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = d8
	oD = *(*int32)(unsafe.Add(a, uint32(j)+3))
	d = d8
	f = oD
	e = hN
	goto a
bB:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	om = *(*int32)(unsafe.Add(a, uint32(D+ol<<2)))
	if c == om {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = on
	goto a
bz:
	ok = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = ok
	goto a
bF:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hn = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ho = n6<<(uint(hn)%32) + n7
	hp = d + hn
	n8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if hp<<3 <= n8 {
		goto ei
	}
	hq = b + 208
	d4 = d << 3
	hr = d4 + 8
	d5 = *(*int32)(unsafe.Add(a, _consts[63]))
	if hr <= d5 {
		goto ej
	}
	if d5 != 0 {
		goto ek
	}
	cb = float64(4096)
el:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	hs = base.I32_trunc_sat_f64_s(cb)
em:
	as = hs
en:
	if as < hr {
		as = as << 1
		goto en
	}
	if uint32(as) < 8193 {
		goto eo
	}
	oa = Fn1760(m, as, 0)
	a = m.M
	bv = oa
C:
	hu = 2147483647
	if uint32(bv) < uint32(hu) {
		goto ep
	}
	d7 = hu
eq:
	m0 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m0, float64(0)) != 0 {
		goto ak
	}
	if d4 == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, hv+d7, hv+base.I32_trunc_sat_f64_u(m0), d4)
ak:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	oi = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(d7)
	*(*int32)(unsafe.Add(a, _consts[63])) = as
ej:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(hq))) = ge
ei:
	rS = *(*float64)(unsafe.Add(a, _consts[64]))
	hw = d<<3 + base.I32_trunc_sat_f64_u(rS)
	hx = 2147483647
	if uint32(hw) < uint32(hx) {
		goto er
	}
	hy = hx
es:
	hz = t + hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = ho
	hA = X + ho<<2
	oj = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = oj
	*(*int32)(unsafe.Add(a, uint32(hA))) = c
	d = hp
	f = f + 4
	goto a
by:
	hj = e + 1
	n2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if hj*20 <= n2 {
		goto et
	}
	Fn851(m, b+208, e)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto d
	}
et:
	rR = *(*float64)(unsafe.Add(a, _consts[62]))
	hk = e*20 + base.I32_trunc_sat_f64_u(rR)
	hl = 2147483647
	if uint32(hk) < uint32(hl) {
		goto eu
	}
	hm = hl
ev:
	cD = t + hm
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+5))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = n4
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = n5
	e = hj
	goto a
d:
	return 0
eu:
	hm = hk
	goto ev
aj:
	n9 = Fn1747(m, cb)
	a = m.M
	hs = n9
	goto em
ek:
	cb = base.F64_convert_i32_s(d5)
	goto el
eo:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[66]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<1)+uint32(_consts[7]))))
	d6 = ht * 12
	aU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[8])))
	ob = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[9])))
	if uint32(ob) <= uint32(aU) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[8]))) = aU + cE
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[10]))
	oe = 254
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(aU)>>4)))) = uint8(oe)
	if cE == oc {
		bv = aU
		goto C
	}
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, og+aU, of, cE)
	bv = aU
	goto C
ew:
	oh = Fn1760(m, cE, 0)
	a = m.M
	bv = oh
	goto C
ep:
	d7 = bv
	goto eq
er:
	hy = hw
	goto es
ah:
	op = Fn1747(m, cc)
	a = m.M
	hE = op
	goto d8
d6:
	cc = base.F64_convert_i32_s(ea)
	goto d7
ea:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[66]))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(hF<<1)+uint32(_consts[7]))))
	eb = hF * 12
	aV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	or = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[9])))
	if uint32(or) <= uint32(aV) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8]))) = aV + cF
	os = 0
	ot = *(*int32)(unsafe.Add(a, _consts[10]))
	ou = 254
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(aV)>>4)))) = uint8(ou)
	if cF == os {
		bw = aV
		goto B
	}
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, ow+aV, ov, cF)
	bw = aV
	goto B
ex:
	ox = Fn1760(m, cF, 0)
	a = m.M
	bw = ox
	goto B
eb:
	ec = bw
	goto ec
ed:
	hK = hI
	goto ee
eg:
	hQ = hO
	goto eh
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if uint32(oR) <= uint32(hR) {
		f = ei
		goto a
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if oS&255 == 0 {
		goto ey
	}
	h4 = e + 1
	oT = *(*int32)(unsafe.Add(a, _consts[61]))
	if h4*20 <= oT {
		goto ez
	}
	Fn851(m, b+208, e)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto d
	}
ez:
	rW = *(*float64)(unsafe.Add(a, _consts[62]))
	h5 = e*20 + base.I32_trunc_sat_f64_u(rW)
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto eA
	}
	h7 = h6
eB:
	by = t + h7
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	f = ei
	e = h4
	goto a
af:
	oG = Fn1747(m, cd)
	a = m.M
	hV = oG
	goto dX
dV:
	cd = base.F64_convert_i32_s(ef)
	goto dW
dZ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[66]))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[7]))))
	eg = hW * 12
	aW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[8])))
	oI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[9])))
	if uint32(oI) <= uint32(aW) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[8]))) = aW + cI
	oJ = 0
	oK = *(*int32)(unsafe.Add(a, _consts[10]))
	oL = 254
	*(*uint8)(unsafe.Add(a, uint32(oK+int32(uint32(aW)>>4)))) = uint8(oL)
	if cI == oJ {
		bx = aW
		goto A
	}
	oM = 0
	oN = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, oN+aW, oM, cI)
	bx = aW
	goto A
eC:
	oO = Fn1760(m, cI, 0)
	a = m.M
	bx = oO
	goto A
d0:
	eh = bx
	goto d1
d2:
	h1 = hZ
	goto d3
ey:
	ej = d + 1
	oV = *(*int32)(unsafe.Add(a, _consts[63]))
	if ej<<3 <= oV {
		goto eD
	}
	h8 = b + 208
	ek = d << 3
	h9 = ek + 8
	el = *(*int32)(unsafe.Add(a, _consts[63]))
	if h9 <= el {
		goto eE
	}
	if el != 0 {
		goto eF
	}
	ce = float64(4096)
eG:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ia = base.I32_trunc_sat_f64_s(ce)
eH:
	av = ia
eI:
	if av < h9 {
		av = av << 1
		goto eI
	}
	if uint32(av) < 8193 {
		goto eJ
	}
	oX = Fn1760(m, av, 0)
	a = m.M
	bz = oX
D:
	ic = 2147483647
	if uint32(bz) < uint32(ic) {
		goto eK
	}
	en = ic
eL:
	m3 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto am
	}
	if ek == 0 {
		goto am
	}
	id = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, id+en, id+base.I32_trunc_sat_f64_u(m3), ek)
am:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	o5 = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, _consts[63])) = av
eE:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(h8))) = gh
eD:
	rX = *(*float64)(unsafe.Add(a, _consts[64]))
	ie = d<<3 + base.I32_trunc_sat_f64_u(rX)
	ig = 2147483647
	if uint32(ie) < uint32(ig) {
		goto eM
	}
	ih = ig
eN:
	ii = t + ih
	*(*int32)(unsafe.Add(a, uint32(ii))) = cH | 131072
	ij = D + ed
	o6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(ij))) = c
	ik = e + 1
	o7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if ik*20 <= o7 {
		goto eO
	}
	Fn851(m, b+208, e)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto d
	}
eO:
	rY = *(*float64)(unsafe.Add(a, _consts[62]))
	il = e*20 + base.I32_trunc_sat_f64_u(rY)
	im = 2147483647
	if uint32(il) < uint32(im) {
		goto eP
	}
	in = im
eQ:
	cK = t + in
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	d = ej
	f = f + 12
	e = ik
	goto a
eA:
	h7 = h5
	goto eB
al:
	oW = Fn1747(m, ce)
	a = m.M
	ia = oW
	goto eH
eF:
	ce = base.F64_convert_i32_s(el)
	goto eG
eJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[66]))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1)+uint32(_consts[7]))))
	em = ib * 12
	aX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[8])))
	oY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[9])))
	if uint32(oY) <= uint32(aX) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[8]))) = aX + cJ
	oZ = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[10]))
	o1 = 254
	*(*uint8)(unsafe.Add(a, uint32(o0+int32(uint32(aX)>>4)))) = uint8(o1)
	if cJ == oZ {
		bz = aX
		goto D
	}
	o2 = 0
	o3 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, o3+aX, o2, cJ)
	bz = aX
	goto D
eR:
	o4 = Fn1760(m, cJ, 0)
	a = m.M
	bz = o4
	goto D
eK:
	en = bz
	goto eL
eM:
	ih = ie
	goto eN
eP:
	in = il
	goto eQ
ad:
	pa = Fn1747(m, cf)
	a = m.M
	iu = pa
	goto dL
dJ:
	cf = base.F64_convert_i32_s(ep)
	goto dK
dN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[66]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1)+uint32(_consts[7]))))
	eq = iv * 12
	aY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[8])))
	pc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[9])))
	if uint32(pc) <= uint32(aY) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[8]))) = aY + cL
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[10]))
	pf = 254
	*(*uint8)(unsafe.Add(a, uint32(pe+int32(uint32(aY)>>4)))) = uint8(pf)
	if cL == pd {
		bA = aY
		goto z
	}
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, ph+aY, pg, cL)
	bA = aY
	goto z
eS:
	pi = Fn1760(m, cL, 0)
	a = m.M
	bA = pi
	goto z
dO:
	er = bA
	goto dP
dQ:
	iA = iy
	goto dR
ab:
	pl = Fn1747(m, cg)
	a = m.M
	iG = pl
	goto dA
dy:
	cg = base.F64_convert_i32_s(et)
	goto dz
dC:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[66]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[7]))))
	eu = iH * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[8])))
	pn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[9])))
	if uint32(pn) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[8]))) = aZ + cM
	po = 0
	pp = *(*int32)(unsafe.Add(a, _consts[10]))
	pq = 254
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aZ)>>4)))) = uint8(pq)
	if cM == po {
		bB = aZ
		goto y
	}
	pr = 0
	ps = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, ps+aZ, pr, cM)
	bB = aZ
	goto y
eT:
	pt = Fn1760(m, cM, 0)
	a = m.M
	bB = pt
	goto y
dD:
	ev = bB
	goto dE
dF:
	iM = iK
	goto dG
ds:
	iR = bC + 1
	px = *(*int32)(unsafe.Add(a, _consts[63]))
	if iR<<3 <= px {
		goto eU
	}
	iS = b + 208
	ew = bC << 3
	iT = ew + 8
	ex = *(*int32)(unsafe.Add(a, _consts[63]))
	if iT <= ex {
		goto eV
	}
	if ex != 0 {
		goto eW
	}
	ch = float64(4096)
eX:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto an
	}
	iU = base.I32_trunc_sat_f64_s(ch)
eY:
	ay = iU
eZ:
	if ay < iT {
		ay = ay << 1
		goto eZ
	}
	if uint32(ay) < 8193 {
		goto e0
	}
	pz = Fn1760(m, ay, 0)
	a = m.M
	bD = pz
E:
	iW = 2147483647
	if uint32(bD) < uint32(iW) {
		goto e1
	}
	ez = iW
e2:
	m6 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m6, float64(0)) != 0 {
		goto ao
	}
	if ew == 0 {
		goto ao
	}
	iX = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, iX+ez, iX+base.I32_trunc_sat_f64_u(m6), ew)
ao:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	pH = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(ez)
	*(*int32)(unsafe.Add(a, _consts[63])) = ay
eV:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(iS))) = gk
eU:
	r1 = *(*float64)(unsafe.Add(a, _consts[64]))
	iY = bC<<3 + base.I32_trunc_sat_f64_u(r1)
	iZ = 2147483647
	if uint32(iY) < uint32(iZ) {
		goto e3
	}
	i0 = iZ
e4:
	i1 = t + i0
	*(*int32)(unsafe.Add(a, uint32(i1))) = cO
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = pI
	*(*int32)(unsafe.Add(a, uint32(a0))) = -1
	bE = iR
	goto dt
an:
	py = Fn1747(m, ch)
	a = m.M
	iU = py
	goto eY
eW:
	ch = base.F64_convert_i32_s(ex)
	goto eX
e0:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+7)>>3))+uint32(_consts[66]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(iV<<1)+uint32(_consts[7]))))
	ey = iV * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	pA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[9])))
	if uint32(pA) <= uint32(a1) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8]))) = a1 + cP
	pB = 0
	pC = *(*int32)(unsafe.Add(a, _consts[10]))
	pD = 254
	*(*uint8)(unsafe.Add(a, uint32(pC+int32(uint32(a1)>>4)))) = uint8(pD)
	if cP == pB {
		bD = a1
		goto E
	}
	pE = 0
	pF = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, pF+a1, pE, cP)
	bD = a1
	goto E
e5:
	pG = Fn1760(m, cP, 0)
	a = m.M
	bD = pG
	goto E
e1:
	ez = bD
	goto e2
e3:
	i0 = iY
	goto e4
du:
	i2 = bE + 1
	pK = *(*int32)(unsafe.Add(a, _consts[63]))
	if i2<<3 <= pK {
		goto e6
	}
	i3 = b + 208
	eB = bE << 3
	i4 = eB + 8
	eC = *(*int32)(unsafe.Add(a, _consts[63]))
	if i4 <= eC {
		goto e7
	}
	if eC != 0 {
		goto e8
	}
	ci = float64(4096)
e9:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	i5 = base.I32_trunc_sat_f64_s(ci)
fa:
	az = i5
fb:
	if az < i4 {
		az = az << 1
		goto fb
	}
	if uint32(az) < 8193 {
		goto fc
	}
	pM = Fn1760(m, az, 0)
	a = m.M
	bF = pM
F:
	i7 = 2147483647
	if uint32(bF) < uint32(i7) {
		goto fd
	}
	eE = i7
fe:
	m7 = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto aq
	}
	if eB == 0 {
		goto aq
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, i8+eE, i8+base.I32_trunc_sat_f64_u(m7), eB)
aq:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	pU = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(eE)
	*(*int32)(unsafe.Add(a, _consts[63])) = az
e7:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(i3))) = gl
e6:
	r2 = *(*float64)(unsafe.Add(a, _consts[64]))
	i9 = bE<<3 + base.I32_trunc_sat_f64_u(r2)
	ja = 2147483647
	if uint32(i9) < uint32(ja) {
		goto ff
	}
	jb = ja
fg:
	jc = t + jb
	*(*int32)(unsafe.Add(a, uint32(jc))) = cO + 1
	pV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	eF = i2
	goto dv
ap:
	pL = Fn1747(m, ci)
	a = m.M
	i5 = pL
	goto fa
e8:
	ci = base.F64_convert_i32_s(eC)
	goto e9
fc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+7)>>3))+uint32(_consts[66]))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[7]))))
	eD = i6 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[8])))
	pN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[9])))
	if uint32(pN) <= uint32(a2) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[8]))) = a2 + cQ
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[10]))
	pQ = 254
	*(*uint8)(unsafe.Add(a, uint32(pP+int32(uint32(a2)>>4)))) = uint8(pQ)
	if cQ == pO {
		bF = a2
		goto F
	}
	pR = 0
	pS = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, pS+a2, pR, cQ)
	bF = a2
	goto F
fh:
	pT = Fn1760(m, cQ, 0)
	a = m.M
	bF = pT
	goto F
fd:
	eE = bF
	goto fe
ff:
	jb = i9
	goto fg
P:
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto fi
	}
	jf = 2147483647
fj:
	if base.F64_ne(aJ, aJ) != 0 {
		goto fk
	}
	jg = jf
fl:
	eG = jg
	goto bI
fi:
	jf = -2147483648
	goto fj
fk:
	jg = 0
	goto fl
bJ:
	dE = base.F64_convert_i32_s(eG<<3 + 40)
	goto bK
Q:
	if base.F64_lt(bn, float64(0)) != 0 {
		goto fm
	}
	jh = 2147483647
fn:
	if base.F64_ne(bn, bn) != 0 {
		goto fo
	}
	ji = jh
fp:
	cR = ji
	goto bL
fm:
	jh = -2147483648
	goto fn
fo:
	ji = 0
	goto fp
fq:
	aA = c
	bJ = eH
	bK = 0
	bL = c
fr:
	if base.F64_eq(m8, float64(0)) != 0 {
		goto fs
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<1)+4)))
	C = base.F64_convert_i32_u(p0)
ft:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	K = base.I32_trunc_sat_f64_s(C)
fu:
	cV = 1
	if base.F64_eq(fW, float64(0)) != 0 {
		L = K
		aj = cV
		goto h
	}
	if ai != 0 {
		goto G
	}
	if uint32(K+-56320) < 4294966272 {
		goto G
	}
	if l2 <= bJ+1 {
		goto G
	}
	ju = 1
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA<<(uint(ju)%32)+6))))
	if jv&64512 != 56320 {
		L = K
		aj = ju
		goto h
	}
	jy = K<<10 + jv + -56613888
fv:
	L = jy
	aj = 2
h:
	if u != 9 {
		goto H
	}
	if L < 256 {
		goto fw
	}
	if jm < 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	eJ = 0
	eK = jm
fx:
	eL = int32(uint32(eK+eJ) >> 1)
	jz = t + jj + 40 + eL<<3
	p2 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if p2 <= L {
		goto fy
	}
	eM = eJ
	eN = eL + -1
fz:
	if eM <= eN {
		eJ = eM
		eK = eN
		goto fx
	}
	am = aA
	ag = C
	an = bK
	ao = bL
	goto f
bM:
	jn = c + bG
	if jn < l2 {
		goto fA
	}
	jo = l2
fB:
	if bG == 65535 {
		goto fC
	}
	cT = jo
fD:
	if u != 9 {
		goto fE
	}
	if cT <= c {
		bI = c
		goto as
	}
	cU = c
fF:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cU))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+int32(uint32(jp)>>3)))))
	if int32(uint32(pZ)>>(uint(jp&7)%32))&1 == 0 {
		bI = cU
		goto as
	}
	jq = cU + 1
	if cT != jq {
		cU = jq
		goto fF
	}
fE:
	bI = cT
as:
	jr = bI - c
	if jr < bH {
		goto fG
	}
	eI = c + bH
fH:
	am = bI
	ag = base.F64_convert_i32_s(eI)
	an = jr
	ao = eI
	goto f
bP:
	jl = 0
	eH = c - ai
	if eH < jl {
		goto aa
	}
	if l2 <= eH {
		goto aa
	}
	jm = eG + -1
	goto fq
bN:
	cS = 2147483647
	goto bO
fA:
	jo = jn
	goto fB
fC:
	cT = l2
	goto fD
fG:
	eI = bI
	goto fH
fI:
	am = a3
	ag = C
	an = cS
	ao = bN
	goto f
fs:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ)+4)))
	C = base.F64_convert_i32_u(p1)
	goto ft
ar:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fJ
	}
	js = 2147483647
fK:
	if base.F64_ne(C, C) != 0 {
		goto fL
	}
	jt = js
fM:
	K = jt
	goto fu
fJ:
	js = -2147483648
	goto fK
fL:
	jt = 0
	goto fM
G:
	if aA == ai {
		L = K
		aj = cV
		goto h
	}
	if ai == 0 {
		L = K
		aj = cV
		goto h
	}
	if uint32(K+-57344) < 4294966272 {
		L = K
		aj = cV
		goto h
	}
	jw = 1
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<(uint(jw)%32)+2))))
	if jx&64512 != 55296 {
		L = K
		aj = jw
		goto h
	}
	jy = K + jx<<10 + -56613888
	goto fv
H:
	if ai != 0 {
		goto fN
	}
	jA = aj
fO:
	a3 = jA + aA
	bM = bK + 1
	if bM == bH {
		goto fP
	}
	bN = bL
fQ:
	if bM == cS {
		goto fI
	}
	eO = a3 - ai
	if eO < 0 {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	if l2 <= eO {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	aA = a3
	bJ = eO
	bK = bM
	bL = bN
	goto fr
fw:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+L>>3))))
	if int32(uint32(p4)>>(uint(L&7)%32))&1 == 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	goto H
fy:
	p3 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if L <= p3 {
		goto H
	}
	eM = eL + 1
	eN = eK
	goto fz
fN:
	jA = 0 - aj
	goto fO
fP:
	bN = a3
	goto fQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cm
	de = db
	f8 = cm
	fo = dc
	dL = bq
	lB = dd
	goto dk
at:
	db = c
	cm = n
	dc = jB
	bq = k
	dd = c
	goto l
de:
	switch u + -22 {
	case 0, 12:
		goto fR
	default:
	}
	eX = u + -20
	if 19 < uint32(eX) {
		goto au
	}
	jW = int32(1) << (uint(eX) % 32)
	if jW&786435 != 0 {
		goto fS
	}
	if jW&32776 == 0 {
		goto au
	}
	if c != l2 {
		goto fT
	}
	c = l2
	f = f + 1
	goto a
av:
	db = jR
	cm = m9
	dc = jS
	bq = 1
	dd = jT
	goto l
fU:
	bR = c
	bS = eP
	a5 = 1
	eT = c
fV:
	if base.F64_eq(r3, float64(0)) != 0 {
		goto fW
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bS<<1)+4)))
	V = base.F64_convert_i32_u(p9)
fX:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_s(V)
fY:
	cY = 1
	if base.F64_eq(fX, float64(0)) != 0 {
		bT = al
		a6 = cY
		goto m
	}
	if base.B2i32(ak != 0)|base.B2i32(uint32(al+-56320) < 4294966272) != 0 {
		goto ax
	}
	if l2 <= bS+1 {
		goto ax
	}
	jL = bR
	cZ = 56320
	jM = 6
fZ:
	jN = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s+jL<<(uint(jN)%32)+jM))))
	qb = base.B2i32(eU&64512 == cZ)
	if eU&64512 == cZ {
		goto f0
	}
	jO = jN
f1:
	if eU&64512 == cZ {
		goto f2
	}
	jP = al
f3:
	bT = jP
	a6 = jO
m:
	if bT == bP {
		goto f4
	}
	if ak != 0 {
		goto f5
	}
	jQ = a6
f6:
	bU = jQ + bR
	if bQ == a5 {
		goto f7
	}
	c0 = eT
f8:
	gm = 1
	if cW == a5 {
		goto f9
	}
	eV = bU - ak
	if eV < 0 {
		goto ay
	}
	if l2 <= eV {
		goto ay
	}
	bR = bU
	bS = eV
	a5 = a5 + 1
	eT = c0
	goto fV
dg:
	jC = c + bO
	if jC < l2 {
		goto ga
	}
	jD = l2
gb:
	if bO == 65535 {
		goto gc
	}
	aB = jD
gd:
	r4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r4, float64(0)) != 0 {
		goto ge
	}
	if aB <= c {
		aC = c
		goto n
	}
	eQ = c
	eR = Z + c<<1
gf:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if p6 == bP {
		aC = eQ
		goto n
	}
	jE = eQ + 1
	if aB != jE {
		eQ = jE
		eR = eR + 2
		goto gf
	}
az:
	aC = aB
n:
	jI = aC - c
	if jI < bQ {
		goto gg
	}
	eS = c + bQ
gh:
	jR = aC
	m9 = base.F64_convert_i32_s(eS)
	jS = jI
	jT = eS
	goto av
dj:
	eP = c - ak
	if eP < 0 {
		goto at
	}
	if l2 <= eP {
		goto at
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto fU
dh:
	cW = 2147483647
	goto di
ga:
	jD = jC
	goto gb
gc:
	aB = l2
	goto gd
ge:
	if 255 < uint32(bP) {
		goto az
	}
	a4 = c
gi:
	jF = a4 + 4
	if aB < jF {
		goto gj
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	jG = p7 ^ bP*16843009
	if (jG^-1)&(jG+-16843009)&-2139062144 == 0 {
		a4 = jF
		goto gi
	}
gj:
	if aB <= a4 {
		aC = a4
		goto n
	}
	cX = a4
gk:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cX))))
	if bP == p8 {
		aC = cX
		goto n
	}
	jH = cX + 1
	if jH < aB {
		cX = jH
		goto gk
	}
	goto az
gg:
	eS = aC
	goto gh
f4:
	jR = bR
	m9 = V
	jS = a5 + -1
	jT = eT
	goto av
ay:
	db = bU
	cm = V
	dc = a5 + 0
	bq = gm
	dd = c0
	goto l
f9:
	db = bU
	cm = V
	dc = cW
	bq = gm
	dd = c0
	goto l
fW:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(s+bS)+4)))
	V = base.F64_convert_i32_u(qa)
	goto fX
aw:
	if base.F64_lt(V, float64(0)) != 0 {
		goto gl
	}
	jJ = 2147483647
gm:
	if base.F64_ne(V, V) != 0 {
		goto gn
	}
	jK = jJ
gp:
	al = jK
	goto fY
gl:
	jJ = -2147483648
	goto gm
gn:
	jK = 0
	goto gp
ax:
	if bR == ak {
		bT = al
		a6 = cY
		goto m
	}
	if ak == 0 {
		bT = al
		a6 = cY
		goto m
	}
	if uint32(al+-57344) < 4294966272 {
		bT = al
		a6 = cY
		goto m
	}
	jL = bS
	cZ = 55296
	jM = 2
	goto fZ
f0:
	jO = 2
	goto f1
f2:
	jP = 65536
	goto f3
f5:
	jQ = 0 - a6
	goto f6
f7:
	c0 = bU
	goto f8
o:
	n = dG
	k = 1
	f = f + 1
	goto a
fR:
	if c == 0 {
		c = 0
		f = f + 1
		goto a
	}
	if u != 34 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r5, float64(0)) != 0 {
		goto gq
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	G = base.F64_convert_i32_u(qc)
gr:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	eW = base.I32_trunc_sat_f64_s(G)
gs:
	gn = 1
	switch eW + -10 {
	case 0, 3:
		dG = G
		goto o
	case 1, 2:
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if 2 <= uint32(eW+-8232) {
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	}
	dG = G
	goto o
gq:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	G = base.F64_convert_i32_u(qd)
	goto gr
aA:
	if base.F64_lt(G, float64(0)) != 0 {
		goto gt
	}
	jU = 2147483647
gu:
	if base.F64_ne(G, G) != 0 {
		goto gv
	}
	jV = jU
gw:
	eW = jV
	goto gs
gt:
	jU = -2147483648
	goto gu
gv:
	jV = 0
	goto gw
aB:
	if e6 == 0 {
		f = aD
		goto a
	}
	kS = X + e6<<3
	c6 = *(*int32)(unsafe.Add(a, uint32(kS+-8)))
	if c6 == -1 {
		f = aD
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(kS+-4)))
	if bW == -1 {
		f = aD
		goto a
	}
	if bW <= c6 {
		f = aD
		goto a
	}
	a9 = bW - c6
	if g != 0 {
		goto gx
	}
	if l2 < a9+c {
		goto gy
	}
	nd = float64(0)
gz:
	af = nd
gA:
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	ne = float64(0)
	if base.F64_gt(af, ne)|base.F64_lt(af, ne) != 0 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	sc = *(*float64)(unsafe.Add(a, uint32(l4)))
	sd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto gB
	}
	kT = 0
gC:
	kU = c - kT
	ba = c6
	bb = kU
gD:
	kV = base.F64_eq(sd, float64(0))
	if kV != 0 {
		goto gE
	}
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<1)+4)))
	aQ = base.F64_convert_i32_u(qF)
gF:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	aE = base.I32_trunc_sat_f64_s(aQ)
gG:
	if kV != 0 {
		goto gH
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<1)+4)))
	aR = base.F64_convert_i32_u(qH)
gI:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	aF = base.I32_trunc_sat_f64_s(aR)
gJ:
	e7 = 1
	k0 = base.F64_eq(sc, float64(0))
	if k0 == 0 {
		goto gK
	}
	x = aE
	bX = 1
p:
	if k0 != 0 {
		y = aF
		bY = e7
		goto q
	}
	if uint32(aF+-56320) < 4294966272 {
		y = aF
		bY = e7
		goto q
	}
	if l2 <= bb+1 {
		y = aF
		bY = e7
		goto q
	}
	k3 = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<(uint(k3)%32)+6))))
	if k4&64512 != 56320 {
		y = aF
		bY = k3
		goto q
	}
	y = aF<<10 + k4 + -56613888
	bY = 2
q:
	if uint32(u) < 38 {
		lx = y
		ly = x
		goto gL
	}
	qJ = m.G0
	e8 = qJ - 16
	m.G0 = e8
	Fn868(m, e8, v)
	a = m.M
	qK = base.B2i32(v == 2)
	if v == 2 {
		goto gM
	}
	k5 = 33731176
gN:
	qL = base.B2i32(v == 1)
	if v == 1 {
		goto gO
	}
	k6 = k5
gP:
	if v != 0 {
		goto gQ
	}
	k7 = 33731128
gR:
	se = *(*float64)(unsafe.Add(a, uint32(k7)))
	k8 = base.I32_trunc_sat_f64_u(se)
	if v == 2 {
		goto gS
	}
	k9 = 33732012
gT:
	if v == 1 {
		goto gU
	}
	la = k9
gV:
	if v != 0 {
		goto gW
	}
	lb = 33732000
gX:
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = lc + -1
	if ld < 1 {
		goto gY
	}
	qM = 0
	le = *(*int32)(unsafe.Add(a, _consts[5]))
	e9 = qM
	fa = ld
gZ:
	lf = 1
	fb = int32(uint32(fa+e9+lf) >> (uint(lf) % 32))
	fc = *(*int32)(unsafe.Add(a, uint32(le+k8+fb<<4)))
	qN = base.B2i32(x < fc)
	if x < fc {
		goto g0
	}
	c7 = fb
g1:
	if x < fc {
		goto g2
	}
	fd = fa
g3:
	if c7 < fd {
		e9 = c7
		fa = fd
		goto gZ
	}
	lg = c7 << 4
	lh = le
g4:
	c8 = lh + k8 + lg
	li = *(*int32)(unsafe.Add(a, uint32(c8)))
	if x < li {
		bZ = x
		goto r
	}
	fe = x - li
	nf = base.F64_convert_i32_s(fe)
	qQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ng = base.F64_convert_i32_s(ff)
	if fe < 1 {
		goto aE
	}
	if ff < 1 {
		goto aE
	}
	qR = base.I32_rem_u_s(fe, ff)
	nh = base.F64_convert_i32_u(qR)
g5:
	if base.F64_ne(nh, float64(0)) != 0 {
		bZ = x
		goto r
	}
	if base.F64_ge(base.F64_div(nf, ng), base.F64_convert_i32_s(qQ)) != 0 {
		bZ = x
		goto r
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bZ = qS + x
r:
	m.G0 = e8 + 16
	qT = m.G0
	fg = qT - 16
	m.G0 = fg
	Fn868(m, fg, v)
	a = m.M
	qU = base.B2i32(v == 2)
	if v == 2 {
		goto g6
	}
	lj = 33731176
g7:
	qV = base.B2i32(v == 1)
	if v == 1 {
		goto g8
	}
	lk = lj
g9:
	if v != 0 {
		goto ha
	}
	ll = 33731128
hb:
	sg = *(*float64)(unsafe.Add(a, uint32(ll)))
	lm = base.I32_trunc_sat_f64_u(sg)
	if v == 2 {
		goto hc
	}
	ln = 33732012
hd:
	if v == 1 {
		goto he
	}
	lo = ln
hf:
	if v != 0 {
		goto hg
	}
	lp = 33732000
hh:
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = lq + -1
	if lr < 1 {
		goto hi
	}
	qW = 0
	ls = *(*int32)(unsafe.Add(a, _consts[5]))
	fh = qW
	fi = lr
hj:
	lt = 1
	fj = int32(uint32(fi+fh+lt) >> (uint(lt) % 32))
	fk = *(*int32)(unsafe.Add(a, uint32(ls+lm+fj<<4)))
	qX = base.B2i32(y < fk)
	if y < fk {
		goto hk
	}
	c9 = fj
hl:
	if y < fk {
		goto hm
	}
	fl = fi
hn:
	if c9 < fl {
		fh = c9
		fi = fl
		goto hj
	}
	lu = c9 << 4
	lv = ls
ho:
	da = lv + lm + lu
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if y < lw {
		b0 = y
		goto s
	}
	fm = y - lw
	ni = base.F64_convert_i32_s(fm)
	q0 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nj = base.F64_convert_i32_s(fn)
	if fm < 1 {
		goto aF
	}
	if fn < 1 {
		goto aF
	}
	q1 = base.I32_rem_u_s(fm, fn)
	nk = base.F64_convert_i32_u(q1)
hp:
	if base.F64_ne(nk, float64(0)) != 0 {
		b0 = y
		goto s
	}
	if base.F64_ge(base.F64_div(ni, nj), base.F64_convert_i32_s(q0)) != 0 {
		b0 = y
		goto s
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	b0 = q2 + y
s:
	m.G0 = fg + 16
	lx = b0
	ly = bZ
gL:
	if ly != lx {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	lz = bY + bb
	lA = bX + ba
	if lA < bW {
		ba = lA
		bb = lz
		goto gD
	}
	if lz != kU+a9 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto hq
	}
	c = a9 + c
	n = af
	k = 2
	f = aD
	g = 0
	goto a
au:
	switch u + -24 {
	case 0, 1, 12, 13:
		goto hr
	case 2:
		goto hs
	case 3:
		goto ht
	default:
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	case 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	}
fS:
	jZ = f + 3
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	switch eX {
	case 0, 18:
		e6 = c1
		aD = jZ
		goto aB
	default:
	}
	eZ = jZ + c1<<1
	if c1 == 0 {
		f = eZ
		goto a
	}
	j0 = c1
	e0 = j + 3
hx:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	j2 = X + j1<<3
	qg = *(*int32)(unsafe.Add(a, uint32(j2+-8)))
	if qg == -1 {
		goto aG
	}
	qh = *(*int32)(unsafe.Add(a, uint32(j2+-4)))
	if qh == -1 {
		goto aG
	}
	e6 = j1
	aD = eZ
	goto aB
fT:
	if u != 35 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r6, float64(0)) != 0 {
		goto hy
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	H = base.F64_convert_i32_u(qe)
hz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	eY = base.I32_trunc_sat_f64_s(H)
hA:
	gp = 1
	switch eY + -10 {
	case 0, 3:
		dG = H
		goto o
	case 1, 2:
		h = d
		o = H
		l = gp
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if uint32(eY+-8232) < 2 {
		dG = H
		goto o
	}
	h = d
	o = H
	l = gp
	q = g
	p = e
	r = i
	goto b
hy:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	H = base.F64_convert_i32_u(qf)
	goto hz
aH:
	if base.F64_lt(H, float64(0)) != 0 {
		goto hB
	}
	jX = 2147483647
hC:
	if base.F64_ne(H, H) != 0 {
		goto hD
	}
	jY = jX
hE:
	eY = jY
	goto hA
hB:
	jX = -2147483648
	goto hC
hD:
	jY = 0
	goto hE
aG:
	j3 = j0 + -1
	if j3 == 0 {
		f = eZ
		goto a
	}
	j0 = j3
	e0 = e0 + 2
	goto hx
hw:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kN = e + 1
	qC = *(*int32)(unsafe.Add(a, _consts[61]))
	if kN*20 <= qC {
		goto hF
	}
	Fn851(m, b+208, e)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto d
	}
hF:
	sb = *(*float64)(unsafe.Add(a, _consts[62]))
	kO = e*20 + base.I32_trunc_sat_f64_u(sb)
	kP = 2147483647
	if uint32(kO) < uint32(kP) {
		goto hG
	}
	kQ = kP
hH:
	bV = t + kQ
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = qB
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c
	kR = 7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = f + kR
	*(*int32)(unsafe.Add(a, uint32(bV))) = kR
	qE = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = qE
	e = kN
	goto a
hv:
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kM = qw << 2
	qx = *(*int32)(unsafe.Add(a, uint32(D+kM)))
	if c != qx {
		goto hI
	}
	qy = *(*int32)(unsafe.Add(a, uint32(Y+kM)))
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if qz < qy {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
hI:
	qA = *(*int32)(unsafe.Add(a, uint32(j)+5))
	f = qA
	goto a
hu:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+1))
	if g != 0 {
		goto hJ
	}
	c5 = 0
	kH = c + 1
	if l2 <= kH {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	if kI&64512 != 55296 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+kH<<1)+4)))
	if uint32((kJ+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	if kJ+kI<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
ht:
	e2 = i + -1
	a8 = dP + e2*24
	kx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if qs == 0 {
		goto hK
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d <= e3 {
		kF = d
		goto hL
	}
	qt = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	sa = *(*float64)(unsafe.Add(a, _consts[64]))
	c3 = base.I32_trunc_sat_f64_u(sa) + d<<3 + -8
	kz = d
hM:
	kA = 2147483647
	if uint32(c3) < uint32(kA) {
		goto hN
	}
	kB = kA
hO:
	kC = c2 + kB
	e4 = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 65535 < c4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(c2+br+c4<<2))) = e4
aI:
	kE = kz + -1
	if e3 < kE {
		c3 = c3 + -8
		kz = kE
		goto hM
	}
	kF = e3
hL:
	h = kF
	o = n
	l = k
	q = ky
	p = kx
	r = e2
	goto b
hs:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	qo = *(*int32)(unsafe.Add(a, uint32(j)+3))
	a7 = dP + i*24
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = qp
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = qo
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	kt = e + 1
	qq = *(*int32)(unsafe.Add(a, _consts[61]))
	if kt*20 <= qq {
		goto hQ
	}
	Fn851(m, b+208, e)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto d
	}
hQ:
	r9 = *(*float64)(unsafe.Add(a, _consts[62]))
	ku = e*20 + base.I32_trunc_sat_f64_u(r9)
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto hR
	}
	kw = kv
hS:
	e1 = t + kw
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e1))) = 3
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	if qn&255 != 0 {
		goto hT
	}
	dF = float64(0)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dF
	n = dF
	k = gq
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dF)
	e = kt
	i = i + 1
	goto a
hr:
	na = float64(0)
	if c < 1 {
		cj = na
		goto t
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto hV
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	aK = base.F64_convert_i32_u(qi)
hW:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	Q = base.I32_trunc_sat_f64_s(aK)
hX:
	if Q < 97 {
		goto hY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(Q) < 123 {
		goto hZ
	}
	fY = float64(0)
h0:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fY
	j7 = 0
	nb = fY
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(Q) < 58 {
		goto h2
	}
	f1 = float64(0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f1
	aL = f1
	j8 = j7
	aM = nb
h4:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	kb = base.I32_trunc_sat_f64_s(aM)
h5:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	ke = base.I32_trunc_sat_f64_s(aL)
h6:
	kf = kb | (j8 | base.B2i32(Q == 95)) | ke
	f2 = base.F64_convert_i32_s(kf)
	if dM == 0 {
		cj = f2
		goto t
	}
	if kf != 0 {
		cj = f2
		goto t
	}
	if uint32(u) < 36 {
		cj = f2
		goto t
	}
	cj = base.F64_convert_i32_u(base.B2i32(Q == 383) | base.B2i32(Q == 8490))
t:
	if l2 <= c {
		ck = na
		goto u
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r8, float64(0)) != 0 {
		goto h7
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	aN = base.F64_convert_i32_u(qk)
h8:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	R = base.I32_trunc_sat_f64_s(aN)
h9:
	if R < 97 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(R) < 123 {
		goto ib
	}
	f3 = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f3
	kj = 0
	nc = f3
id:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(R) < 58 {
		goto ie
	}
	f6 = float64(0)
ig:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f6
	kk = kj
	aO = f6
	aP = nc
ih:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	kn = base.I32_trunc_sat_f64_s(aP)
ii:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	kq = base.I32_trunc_sat_f64_s(aO)
ij:
	kr = kn | (kk | base.B2i32(R == 95)) | kq
	f7 = base.F64_convert_i32_s(kr)
	if dM == 0 {
		ck = f7
		goto u
	}
	if kr != 0 {
		ck = f7
		goto u
	}
	if uint32(u) < 36 {
		ck = f7
		goto u
	}
	ck = base.F64_convert_i32_u(base.B2i32(R == 383) | base.B2i32(R == 8490))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ck
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	nw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	qm = Fn1863(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	if qm&-3 != 0 {
		goto ik
	}
	cl = float64(1)
il:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(u == 24) | base.B2i32(u == 36))
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	ny = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nz
	ks = Fn1863(m, b+112, b+96)
	a = m.M
	if ks != 2 {
		goto im
	}
	h = d
	o = cl
	l = 2
	q = g
	p = e
	r = i
	goto b
hV:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	aK = base.F64_convert_i32_u(qj)
	goto hW
aJ:
	if base.F64_lt(aK, float64(0)) != 0 {
		goto in
	}
	j4 = 2147483647
io:
	if base.F64_ne(aK, aK) != 0 {
		goto ip
	}
	j5 = j4
iq:
	Q = j5
	goto hX
in:
	j4 = -2147483648
	goto io
ip:
	j5 = 0
	goto iq
hY:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	fZ = float64(0)
	if 47 < Q {
		goto ir
	}
	f0 = fZ
is:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f0
	j6 = base.B2i32(uint32(Q+-65) < 26)
	if Q < 48 {
		aL = f0
		j8 = j6
		aM = fZ
		goto h4
	}
	j7 = j6
	nb = fZ
	goto h1
hZ:
	fY = float64(1)
	goto h0
ir:
	f0 = float64(1)
	goto is
h2:
	f1 = float64(1)
	goto h3
aK:
	if base.F64_lt(aM, float64(0)) != 0 {
		goto it
	}
	j9 = 2147483647
iu:
	if base.F64_ne(aM, aM) != 0 {
		goto iv
	}
	ka = j9
iw:
	kb = ka
	goto h5
it:
	j9 = -2147483648
	goto iu
iv:
	ka = 0
	goto iw
aL:
	if base.F64_lt(aL, float64(0)) != 0 {
		goto ix
	}
	kc = 2147483647
iy:
	if base.F64_ne(aL, aL) != 0 {
		goto iz
	}
	kd = kc
iA:
	ke = kd
	goto h6
ix:
	kc = -2147483648
	goto iy
iz:
	kd = 0
	goto iA
h7:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	aN = base.F64_convert_i32_u(ql)
	goto h8
aM:
	if base.F64_lt(aN, float64(0)) != 0 {
		goto iB
	}
	kg = 2147483647
iC:
	if base.F64_ne(aN, aN) != 0 {
		goto iD
	}
	kh = kg
iE:
	R = kh
	goto h9
iB:
	kg = -2147483648
	goto iC
iD:
	kh = 0
	goto iE
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	f4 = float64(0)
	if 47 < R {
		goto iF
	}
	f5 = f4
iG:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f5
	ki = base.B2i32(uint32(R+-65) < 26)
	if R < 48 {
		kk = ki
		aO = f5
		aP = f4
		goto ih
	}
	kj = ki
	nc = f4
	goto id
ib:
	f3 = float64(1)
	goto ic
iF:
	f5 = float64(1)
	goto iG
ie:
	f6 = float64(1)
	goto ig
aN:
	if base.F64_lt(aP, float64(0)) != 0 {
		goto iH
	}
	kl = 2147483647
iI:
	if base.F64_ne(aP, aP) != 0 {
		goto iJ
	}
	km = kl
iK:
	kn = km
	goto ii
iH:
	kl = -2147483648
	goto iI
iJ:
	km = 0
	goto iK
aO:
	if base.F64_lt(aO, float64(0)) != 0 {
		goto iL
	}
	ko = 2147483647
iM:
	if base.F64_ne(aO, aO) != 0 {
		goto iN
	}
	kp = ko
iO:
	kq = kp
	goto ij
iL:
	ko = -2147483648
	goto iM
iN:
	kp = 0
	goto iO
ik:
	cl = float64(0)
	goto il
im:
	if ks == 0 {
		h = d
		o = cl
		l = 2
		q = g
		p = e
		r = i
		goto b
	}
	n = cl
	k = 2
	f = f + 1
	goto a
hR:
	kw = ku
	goto hS
hT:
	dF = float64(1)
	goto hU
hK:
	qu = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = qv
	f = qu
	g = ky
	e = kx
	i = e2
	goto a
hN:
	kB = c3
	goto hO
hP:
	kD = c4 << 2
	if !(131071 < uint32(c4)) {
		*(*int32)(unsafe.Add(a, uint32(c2+dO+kD)+uint32(_consts[67]))) = e4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c2+gy+kD)+uint32(_consts[68]))) = e4
	goto aI
hJ:
	e5 = c + -2
	if e5 < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s+e5<<1)+4)))
	if kK&64512 != 55296 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	if uint32((kL+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if kL+kK<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	c = e5
	f = f + 5
	goto a
hG:
	kQ = kO
	goto hH
gx:
	af = base.F64_convert_i32_u(int32(uint32(c-a9) >> 31))
	goto gA
gy:
	nd = float64(1)
	goto gz
gB:
	kT = a9
	goto gC
gE:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba)+4)))
	aQ = base.F64_convert_i32_u(qG)
	goto gF
aC:
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto iP
	}
	kW = 2147483647
iQ:
	if base.F64_ne(aQ, aQ) != 0 {
		goto iR
	}
	kX = kW
iS:
	aE = kX
	goto gG
iP:
	kW = -2147483648
	goto iQ
iR:
	kX = 0
	goto iS
gH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb)+4)))
	aR = base.F64_convert_i32_u(qI)
	goto gI
aD:
	if base.F64_lt(aR, float64(0)) != 0 {
		goto iT
	}
	kY = 2147483647
iU:
	if base.F64_ne(aR, aR) != 0 {
		goto iV
	}
	kZ = kY
iW:
	aF = kZ
	goto gJ
iT:
	kY = -2147483648
	goto iU
iV:
	kZ = 0
	goto iW
gK:
	if !(4294966272 <= uint32(aE+-56320)) {
		x = aE
		bX = 1
		goto p
	}
	if !(ba+1 < bW) {
		x = aE
		bX = 1
		goto p
	}
	k1 = 1
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<(uint(k1)%32)+6))))
	if k2&64512 != 56320 {
		x = aE
		bX = k1
		goto p
	}
	x = aE<<10 + k2 + -56613888
	bX = 2
	goto p
gM:
	k5 = 33731160
	goto gN
gO:
	k6 = 33731144
	goto gP
gQ:
	k7 = k6
	goto gR
gY:
	if lc == 0 {
		bZ = x
		goto r
	}
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[5]))
	lg = qO
	lh = qP
	goto g4
gS:
	k9 = 33732008
	goto gT
gU:
	la = 33732004
	goto gV
gW:
	lb = la
	goto gX
g0:
	c7 = e9
	goto g1
g2:
	fd = fb + -1
	goto g3
aE:
	sf = Fn1903(m, nf, ng)
	a = m.M
	nh = sf
	goto g5
g6:
	lj = 33731160
	goto g7
g8:
	lk = 33731144
	goto g9
ha:
	ll = lk
	goto hb
hi:
	if lq == 0 {
		b0 = y
		goto s
	}
	qY = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[5]))
	lu = qY
	lv = qZ
	goto ho
hc:
	ln = 33732008
	goto hd
he:
	lo = 33732004
	goto hf
hg:
	lp = lo
	goto hh
hk:
	c9 = fh
	goto hl
hm:
	fl = fj + -1
	goto hn
aF:
	sh = Fn1903(m, ni, nj)
	a = m.M
	nk = sh
	goto hp
hq:
	c = c - a9
	n = af
	k = 2
	f = aD
	goto a
dm:
	lF = lD
	goto dn
do:
	dH = float64(4)
	goto dp
bR:
	if fq <= bH {
		c = df
		n = f9
		k = 1
		f = cR
		goto a
	}
	lH = e + 1
	q5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if lH*20 <= q5 {
		goto iX
	}
	Fn851(m, b+208, e)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto d
	}
iX:
	sj = *(*float64)(unsafe.Add(a, _consts[62]))
	lI = e*20 + base.I32_trunc_sat_f64_u(sj)
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto iY
	}
	lK = lJ
iZ:
	b2 = t + lK
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cR
	nm = float64(0)
	if base.F64_ne(fW, nm) != 0 {
		goto i0
	}
	dI = nm
i1:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
	gs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dI
	c = df
	n = dI
	k = gs
	f = cR
	e = lH
	goto a
iY:
	lK = lI
	goto iZ
i0:
	dI = float64(4)
	goto i1
bw:
	lL = 0
	lM = c - ah
	if lM < lL {
		goto aP
	}
	if l2 <= lM {
		goto aP
	}
	sk = *(*float64)(unsafe.Add(a, uint32(l4)))
	sl = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = 1
	fs = -1
	if ah != 0 {
		goto i2
	}
	dh = fr
i3:
	lN = 0
	di = s + gA + (c<<(uint(fr)%32) - ah<<(uint(fr)%32))
	ap = lN
	aa = c
	bc = c
i4:
	if base.F64_eq(sl, float64(0)) != 0 {
		goto i5
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(di+-2))))
	z = base.F64_convert_i32_u(q7)
i6:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	b3 = base.I32_trunc_sat_f64_s(z)
i7:
	if u != 7 {
		goto i8
	}
	if b3 == ar {
		goto i9
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
bu:
	dg = 2147483647
	goto bv
aP:
	ab = lL
	ac = c
	W = dB
	ad = c
	goto e
i2:
	dh = fs
	goto i3
ja:
	ab = dg
	ac = b4
	W = z
	ad = b5
	goto e
i5:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(s-ah+aa+4))))
	z = base.F64_convert_i32_u(q8)
	goto i6
aQ:
	if base.F64_lt(z, float64(0)) != 0 {
		goto jb
	}
	lO = 2147483647
jc:
	if base.F64_ne(z, z) != 0 {
		goto jd
	}
	lP = lO
je:
	b3 = lP
	goto i7
jb:
	lO = -2147483648
	goto jc
jd:
	lP = 0
	goto je
I:
	b4 = aa + dh
	if bu+fs == ap {
		goto jf
	}
	b5 = bc
jg:
	if dg+fs == ap {
		goto ja
	}
	ft = ap + 1
	lQ = dh - ah + aa
	if lQ < 0 {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	if l2 <= lQ {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	di = di + dh<<1
	ap = ft
	aa = b4
	bc = b5
	goto i4
i8:
	if b3 <= 255 {
		goto jh
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
i9:
	if base.F64_eq(sk, float64(0))|base.B2i32(uint32(ar+-56320) < 4294966272)|base.B2i32(l2 <= lN-ah+aa+1) != 0 {
		goto I
	}
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if q9&64512 != 56320 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jh:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+b3>>3))))
	if int32(uint32(ra)>>(uint(b3&7)%32))&1 != 0 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jf:
	b5 = b4
	goto jg
br:
	gt = 1
	if fu <= bu {
		c = dj
		n = dJ
		k = gt
		f = cw
		goto a
	}
	lS = e + 1
	rb = *(*int32)(unsafe.Add(a, _consts[61]))
	if lS*20 <= rb {
		goto ji
	}
	Fn851(m, b+208, e)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto d
	}
ji:
	sm = *(*float64)(unsafe.Add(a, _consts[62]))
	lT = e*20 + base.I32_trunc_sat_f64_u(sm)
	lU = 2147483647
	if uint32(lT) < uint32(lU) {
		goto jj
	}
	lV = lU
jk:
	b6 = t + lV
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(b6))) = ah + 1
	c = dj
	n = dJ
	k = gt
	f = cw
	e = lS
	goto a
jj:
	lV = lT
	goto jk
bs:
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	sn = *(*float64)(unsafe.Add(a, uint32(l4)))
	so = *(*float64)(unsafe.Add(a, _consts[62]))
	bd = q
	be = r
	bf = p
aR:
	aq = bf + -1
	lW = aq*20 + base.I32_trunc_sat_f64_u(so)
	lX = 2147483647
	if uint32(lW) < uint32(lX) {
		goto jl
	}
	lY = lX
jm:
	w = t + lY
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk != 0 {
		goto jn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fv {
		me = h
		goto jo
	}
	sp = *(*float64)(unsafe.Add(a, _consts[64]))
	lZ = h
	dl = base.I32_trunc_sat_f64_u(sp) + h<<3 + -8
jp:
	l9 = 2147483647
	if uint32(dl) < uint32(l9) {
		goto jq
	}
	ma = l9
jr:
	mb = t + ma
	fw = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 65535 < dm {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(X+dm<<2))) = fw
aS:
	md = lZ + -1
	if fv < md {
		lZ = md
		dl = dl + -8
		goto jp
	}
	me = fv
jo:
	rd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	re = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = me
	c = re
	n = o
	k = l
	f = rd
	g = bd
	e = aq
	i = be
	goto a
jn:
	fx = dk & 3
	if 1 < uint32(fx+-1) {
		goto jt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg == ae {
		goto aT
	}
	fy = 1
	mf = base.B2i32(fx == fy)
	if fx != fy {
		fG = fy
		fH = mf
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = gz + fz
ju:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mg == 18 {
		goto jv
	}
	switch mg + -1 {
	case 0:
		goto jw
	case 1:
		goto jx
	default:
	}
	fG = -1
	fH = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = bg + fG
	no = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = no
	if dk&4 == 0 {
		aG = F
		goto j
	}
	if base.F64_eq(nn, float64(0)) != 0 {
		aG = F
		goto j
	}
	if fH == 0 {
		goto jy
	}
	fI = F + -1
	if fI < 0 {
		aG = F
		goto j
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(s+F<<1)+4)))
	if uint32((rk+8192)&65535) < 64512 {
		goto jz
	}
	mo = fI
jA:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<1)+4)))
	if rl&64512 != 55296 {
		goto jB
	}
	mp = mo
jC:
	aG = mp
j:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fJ {
		my = h
		goto jD
	}
	sr = *(*float64)(unsafe.Add(a, _consts[64]))
	ms = h
	dr = base.I32_trunc_sat_f64_u(sr) + h<<3 + -8
jE:
	mt = 2147483647
	if uint32(dr) < uint32(mt) {
		goto jF
	}
	mu = mt
jG:
	mv = t + mu
	fK = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 65535 < ds {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(X+ds<<2))) = fK
aV:
	mx = ms + -1
	if fJ < mx {
		ms = mx
		dr = dr + -8
		goto jE
	}
	my = fJ
jD:
	ro = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = my
	c = aG
	n = no
	k = 1
	f = ro
	g = bd
	e = bf
	i = be
	goto a
jl:
	lY = lW
	goto jm
jq:
	ma = dl
	goto jr
js:
	mc = dm << 2
	if !(131071 < uint32(dm)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mc)+uint32(_consts[67]))) = fw
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D+mc)+uint32(_consts[68]))) = fw
	goto aS
aT:
	if aq != 0 {
		bf = aq
		goto aR
	}
	goto bt
jt:
	if dk != 3 {
		goto jI
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = dP + fL*24
	rp = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if rp == 0 {
		goto jJ
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(bj)))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h <= fM {
		mF = h
		goto jK
	}
	ss = *(*float64)(unsafe.Add(a, _consts[64]))
	mz = h
	dt = base.I32_trunc_sat_f64_u(ss) + h<<3 + -8
jL:
	mA = 2147483647
	if uint32(dt) < uint32(mA) {
		goto jM
	}
	mB = mA
jN:
	mC = t + mB
	fN = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	du = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 65535 < du {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(X+du<<2))) = fN
aW:
	mE = mz + -1
	if fM < mE {
		mz = mE
		dt = dt + -8
		goto jL
	}
	mF = fM
jK:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	d = mF
	c = rr
	n = o
	k = l
	f = rs
	g = rq
	e = aq
	i = fL
	goto a
aX:
	if base.F64_eq(sn, float64(0)) != 0 {
		goto aY
	}
	if bh&64512 != 56320 {
		goto aY
	}
	fG = -1
	fH = mf
	goto aU
jx:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(b7+1))))
	bh = rg
	goto aX
jw:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(b7+1))))
	bh = rf
	goto aX
jv:
	b7 = b7 + 4
	goto ju
aY:
	dn = bg + -1
	if base.F64_eq(nn, float64(0)) != 0 {
		goto jP
	}
	if dn < ae {
		S = dn
		goto i
	}
	fA = s + 2 + bg<<1
	fB = dn
jQ:
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if bh == rh {
		S = fB
		goto i
	}
	fC = fB + -1
	if ae <= fC {
		fA = fA + -2
		fB = fC
		goto jQ
	}
	S = fC
i:
	if S < ae {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	fE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fE {
		d = h
		c = S
		n = o
		k = l
		f = fz
		g = bd
		e = bf
		i = be
		goto a
	}
	sq = *(*float64)(unsafe.Add(a, _consts[64]))
	mi = h
	dp = base.I32_trunc_sat_f64_u(sq) + h<<3 + -8
jR:
	mj = 2147483647
	if uint32(dp) < uint32(mj) {
		goto jS
	}
	mk = mj
jT:
	ml = t + mk
	fF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 65535 < dq {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(X+dq<<2))) = fF
aZ:
	mn = mi + -1
	if fE < mn {
		mi = mn
		dp = dp + -8
		goto jR
	}
	d = fE
	c = S
	n = o
	k = l
	f = fz
	g = bd
	e = bf
	i = be
	goto a
jP:
	if !(uint32(bh) < 256) {
		S = ae + -1
		goto i
	}
	if bg+-4 < ae {
		b8 = dn
		goto a0
	}
	bi = bg
jV:
	ri = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	mh = ri ^ bh*16843009
	if (mh^-1)&(mh+-16843009)&-2139062144 != 0 {
		goto jW
	}
	if ae <= bi+-8 {
		bi = bi + -4
		goto jV
	}
	b8 = bi + -5
a0:
	if b8 < ae {
		S = b8
		goto i
	}
	do = b8
jX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+do))))
	if bh == rj {
		S = do
		goto i
	}
	fD = do + -1
	if ae <= fD {
		do = fD
		goto jX
	}
	S = fD
	goto i
jW:
	b8 = bi + -1
	goto a0
jS:
	mk = dp
	goto jT
jU:
	mm = dq << 2
	if !(131071 < uint32(dq)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mm)+uint32(_consts[67]))) = fF
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D+mm)+uint32(_consts[68]))) = fF
	goto aZ
jy:
	if l2 <= F {
		aG = F
		goto j
	}
	mq = s + F<<1
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(mq+2))))
	mr = 64512
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+4)))
	aG = F + base.B2i32(rm&mr == 55296)&base.B2i32(rn&mr == 56320)
	goto j
jz:
	mo = F
	goto jA
jB:
	mp = F
	goto jC
jF:
	mu = dr
	goto jG
jH:
	mw = ds << 2
	if !(131071 < uint32(ds)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mw)+uint32(_consts[67]))) = fK
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D+mw)+uint32(_consts[68]))) = fK
	goto aV
jI:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if fO < h {
		goto jY
	}
	dx = h
jZ:
	mM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mO = dx + 1
	ru = *(*int32)(unsafe.Add(a, _consts[63]))
	if mO<<3 <= ru {
		goto j0
	}
	mP = b + 208
	fQ = dx << 3
	mQ = fQ + 8
	fR = *(*int32)(unsafe.Add(a, _consts[63]))
	if mQ <= fR {
		goto j1
	}
	if fR != 0 {
		goto j2
	}
	cn = float64(4096)
j3:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a1
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a1
	}
	mR = base.I32_trunc_sat_f64_s(cn)
j4:
	aH = mR
j5:
	if aH < mQ {
		aH = aH << 1
		goto j5
	}
	if uint32(aH) < 8193 {
		goto j6
	}
	rw = Fn1760(m, aH, 0)
	a = m.M
	b9 = rw
J:
	mT = 2147483647
	if uint32(b9) < uint32(mT) {
		goto j7
	}
	fT = mT
j8:
	np = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(np, float64(0)) != 0 {
		goto a2
	}
	if fQ == 0 {
		goto a2
	}
	mU = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryCopy(m, mU+fT, mU+base.I32_trunc_sat_f64_u(np), fQ)
a2:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	rE = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[63])) = aH
j1:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(mP)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(mP))) = gu
j0:
	su = *(*float64)(unsafe.Add(a, _consts[64]))
	mV = dx<<3 + base.I32_trunc_sat_f64_u(su)
	mW = 2147483647
	if uint32(mV) < uint32(mW) {
		goto j9
	}
	mX = mW
ka:
	mY = t + mX
	*(*int32)(unsafe.Add(a, uint32(mY))) = mM + 131072
	mZ = D + mM<<2
	rF = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = rF
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mN
	rG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = mO
	c = mN
	n = o
	k = l
	f = rG
	g = bd
	e = aq
	i = be
	goto a
jJ:
	rt = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aq != 0 {
		bd = rt
		be = fL
		bf = aq
		goto aR
	}
	dz = -1
	goto w
jM:
	mB = dt
	goto jN
jO:
	mD = du << 2
	if !(131071 < uint32(du)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mD)+uint32(_consts[67]))) = fN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D+mD)+uint32(_consts[68]))) = fN
	goto aW
jY:
	st = *(*float64)(unsafe.Add(a, _consts[64]))
	mG = h
	dv = base.I32_trunc_sat_f64_u(st) + h<<3 + -8
kb:
	mH = 2147483647
	if uint32(dv) < uint32(mH) {
		goto kc
	}
	mI = mH
kd:
	mJ = t + mI
	fP = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 65535 < dw {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(X+dw<<2))) = fP
a3:
	mL = mG + -1
	if fO < mL {
		mG = mL
		dv = dv + -8
		goto kb
	}
	dx = fO
	goto jZ
kc:
	mI = dv
	goto kd
ke:
	mK = dw << 2
	if !(131071 < uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mK)+uint32(_consts[67]))) = fP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D+mK)+uint32(_consts[68]))) = fP
	goto a3
a1:
	rv = Fn1747(m, cn)
	a = m.M
	mR = rv
	goto j4
j2:
	cn = base.F64_convert_i32_s(fR)
	goto j3
j6:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+7)>>3))+uint32(_consts[66]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(mS<<1)+uint32(_consts[7]))))
	fS = mS * 12
	bk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[8])))
	rx = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[9])))
	if uint32(rx) <= uint32(bk) {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[8]))) = bk + dy
	ry = 0
	rz = *(*int32)(unsafe.Add(a, _consts[10]))
	rA = 254
	*(*uint8)(unsafe.Add(a, uint32(rz+int32(uint32(bk)>>4)))) = uint8(rA)
	if dy == ry {
		b9 = bk
		goto J
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, rC+bk, rB, dy)
	b9 = bk
	goto J
kf:
	rD = Fn1760(m, dy, 0)
	a = m.M
	b9 = rD
	goto J
j7:
	fT = b9
	goto j8
j9:
	mX = mV
	goto ka
}
