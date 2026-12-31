package p9

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p8"
	"math"
	"unsafe"
)

func Fn26(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+128)) < 131073 {
		goto b
	}
	Fn390(m, a+128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	Fn1867(m, a+112, a+64, 4208, 1110720)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn1867(m, a+96, a+48, 83104, 1110792)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn58(m, a+80, l1, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn28(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ew, b, ex, ey, ez, eA, eB, eC, eD, eE, eF, ag, eG, eH, eI, C int32
	var eJ, eK, eL, eM, eN, eO, ah, eP, eQ, eR, D, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, bj, e0, e1, e2, e3, e4, e5, e6, e7, e8, bk, e9, ai int32
	var fa, fb, fc, E, fd, fe, ff, fg, aj, fh, fi, fj, F, ak, fk, bl int32
	var fl, fm, fn, bm, fo, bn, fp, fq, fr, fs, ft, bo, fu, al, fv, fw int32
	var fx, G, fy, fz, bp, fA, fB, fC, bq, br, bs, am, H, fD, fE, fF int32
	var w, I, bt, fG, bu, fH, an, bv, bw, fI, fJ, bx, fK, fL, fM, fN int32
	var fO, ao, fP, fQ, fR, J, fS, fT, fU, fV, by, bz, bA, ap, K, fW int32
	var fX, fY, x, L, bB, fZ, bC, f0, aq, bD, bE, f1, f2, bF, f3, f4 int32
	var f5, f6, f7, f8, f9, ar, ga, gb, gc, N, gd, ge, bG, gf, bH, gg int32
	var gh, as, gi, gj, gk, O, gl, gm, gn, bI, gp, gq, gr, bJ, bK, bL int32
	var at, P, gs, gt, gu, y, Q, bM, gv, bN, gw, au, bO, bP, gx, gy int32
	var bQ, gz, gA, gB, gC, gD, bR, gE, gF, gG, gH, av, gI, gJ, gK, R int32
	var gL, gM, gN, gO, gP, bS, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, bT, g2, aw, g3, g4, g5, S, g6, ax, g7, g8, g9, T, ha int32
	var hb, hc, hd, z, t, he, i, bU, bV, hf, U, hg, hh, A, u, hi int32
	var j, bW, bX, hj, V, hk, B, v, hl, k, bY, bZ, hm, W, hn, ho int32
	var hp, hq, hr, ay, X, hs, b0, ht, hu, hv, hw, b1, q, b2, az, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, b3, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, b4, hY, hZ, h0, h1 int32
	var h2 int32
	var c, h3, h4, h5, h6, h7, h8, h9, b5, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik, aA, il, im, aB, in, io, ip, iq, ir, is, b6, it, iu int64
	var iv, iw, ix, b7, iy, iz, iA, iB, b8, iC, iD, aC, iE, iF, aD, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, b9, iO, iP, iQ, iR, iS, ca, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, cb, i6, i7, i8, i9 int64
	var ja, cc, jb, jc, jd, je, jf, jg, jh, ji, cd, jj, jk, jl, jm, jn int64
	var jo, ce, jp, cf, cg, jq, jr, js, jt, ch, ju, r, jv, jw, aE, jx int64
	var jy, jz, jA, jB, jC, jD, jE, aF, jF, jG, aG, jH, jI, jJ, jK, jL int64
	var jM, ci, l, jN, jO, jP, jQ, jR, jS, jT, cj, jU, jV, jW, jX, jY int64
	var jZ, aH, j0, j1, aI, j2, j3, ck, j4, cl, cm, aJ, aK, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, cn, co, cp, cq, cr, Y, cs, ct, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, aL, cu, ks, kt int64
	var aM, ku, kv, aN, kw, kx, ky, kz, cv, cw, cx, cy, cz, cA, cB, Z int64
	var cC, n, cD, cE, cF, kA, cG, cH, d, kB, kC, kD, kE, aO, cI, o int64
	var kF, kG, kH, kI, kJ, kK, kL, aP, kM, kN, aQ, kO, kP, cJ, cK, cL int64
	var cM, kQ, kR, kS, kT, kU, kV, cN, cO, cP, cQ, cR, aa, cS, cT, kW int64
	var kX, kY, kZ, k0, cU, cV, cW, cX, k1, k2, k3, k4, k5, k6, cY, k7 int64
	var k8, k9, cZ, c0, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll int64
	var lm, ln, lo, lp, c1, lq, lr, aR, ls, lt, c2, lu, lv, lw, lx, ly int64
	var lz, c3, lA, lB, lC, lD, lE, lF, c4, c5, c6, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, c7, lP, lQ, lR, lS, lT, c8, lU, lV, lW, lX, lY int64
	var lZ, l9, ma, mb, mc, md, me, mf, mg, mh, c9, mi, mj, mk, ml, mm int64
	var mn, mo, da, mp, mq, mr, db, aS, ms, mt, mu, aT, mv, mw, mx, dc int64
	var aU, my, mz, mA, aV, mB, mC, mD, mE, mF, mG, mH, mI, mJ, aW, dd int64
	var mK, mL, de, df, dg, dh, di, mM, mN, mO, mP, mQ, mR, mS, dj, dk int64
	var mT, mU, aX, aY, dl, dm, dn, mV, mW, mX, mY, mZ, m0, m1, do, dp int64
	var dq, dr, m2, m3, ds, m4, m5, m6, m7, m8, dt, du, m9, na, dv, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, dw, s, dx, dy, nl, dz, nm int64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC int64
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, e, ab, nP, nQ int64
	var nR, nS, nT, nU, nV, nW, nX, nY, dA, nZ, n0, n1, n2, n3, n4, dB int64
	var n5, n6, n7, n8, n9, oa, ob, oc, dC, od, oe, of, og, oh, oi, dD int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, dE, ov, ow, ox int64
	var oy, oz, oA, dF, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM int64
	var oN, dG int64
	var oO, oP, oQ, aZ, dH, dI, dJ, a0, oR, oS, oT, oU, a1, dK, dL, dM float64
	var a2, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, dN, o5, ac, dO, dP float64
	var dQ, dR, a3, dS, o6, o7, a4, o8, ad, dT, a5, dU, dV, dW, a6, dX float64
	var ae, dY, o9, dZ, pa, d0, af, d1, pb, pc, d2, a7, d3, d4, d5, a8 float64
	var pd, f, pe, a9, d6, d7, d8, ba, g, d9, ea, bb, bc, eb, bd, ec float64
	var ed, ee, be, pf, h, pg, bf, ef, eg, eh, ei, ej, bg, ph, pi, pj float64
	var pk, pl, ek, pm, pn, el, em, en, eo, bh, po, ep, eq, er, es, bi float64
	var pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, p float64
	var pE, pF, pG, pH, et, eu, ev, pI, pJ float64
	_ = hs
	ew = m.G0
	b = ew - 5712
	m.G0 = b
	if 33030144 <= uint32(b+3648) {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ex-(b+3648)) < 131073 {
		goto E
	}
	Fn390(m, b+3648)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
E:
	c = 0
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
	ez = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ez != 7 {
		goto ah
	}
	oO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(oO) == 0 {
		goto d
	}
ah:
	h3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h4
	Fn1867(m, b+3632, b+2912, 83048, 1096536)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if eB != 1 {
		goto ai
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h6
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_add(oP, float64(-1))
	h9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h9
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b5
	if base.I32_wrap_i64(b5) == 0 {
		goto ak
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = id
	Fn529(m, b+5696, b+2880, 83048, b+2864, 1096608, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_ne(oQ, float64(0)) != 0 {
		goto al
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ii
	Fn26(m, b+5696, l2, b+2784, b+2768)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
d:
	ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = is
	Fn1867(m, b+5696, b+2752, 83192, 1097328)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oR
	if base.I32_wrap_i64(b6) != 1 {
		goto am
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iu
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_add(oS, float64(-1))
	ix = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ix
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b7
	if base.I32_wrap_i64(b7) == 0 {
		goto ao
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iB
	Fn529(m, b+3600, b+2720, 83192, b+2704, 1097400, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if b8 != 7 {
		goto F
	}
	oT = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(oT) != 0 {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if eN != 7 {
		goto ap
	}
	oU = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(oU) == 0 {
		goto g
	}
ap:
	iC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iD
	Fn1867(m, b+5696, b+352, 82856, 1097472)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a1
	if 1 < uint64(aC+-1) {
		goto aq
	}
	dK = float64(0)
	if base.F64_gt(a1, dK)|base.F64_lt(a1, dK) == 1 {
		goto G
	}
g:
	iM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iN
	Fn1867(m, b+5696, b+112, 82296, 1097688)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oW
	if base.I32_wrap_i64(b9) != 1 {
		goto ar
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iP
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	oX = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_add(oX, float64(-1))
	iS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iS
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ca
	if base.I32_wrap_i64(ca) == 0 {
		goto at
	}
	iT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iW
	Fn529(m, b+5696, b+80, 82296, b+64, 1097760, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i0
	Fn1867(m, b+5696, b+48, 82296, 1097832)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 2
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bj = base.B2i32(i1 == 1) & base.F64_eq(oY, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(bj)
	if bj != 1 {
		goto b
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i3
	Fn29(m, b+5696, l2, b+32)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
b:
	oH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oI
	Fn1867(m, b+5696, b+16, 83192, 1109928)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 2
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	pJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	b4 = base.B2i32(oJ == 1) & base.F64_eq(pJ, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(b4)
	if b4 != 1 {
		goto au
	}
	oK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oL
	Fn282(m, b+5696, l2, b)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
au:
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hZ == 0 {
		goto av
	}
	oM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oN
aw:
	m.G0 = b + 5712
	return
a:
	return
ax:
	Fn1758(m, 42, 67216)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn1758(m, 42, 67216)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn1758(m, 42, 67216)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kL
	Fn1867(m, b+5696, b+2384, 82856, 1105680)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bd
	if 1 < uint64(aP+-1) {
		goto aA
	}
	ec = float64(0)
	if base.F64_gt(bd, ec)|base.F64_lt(bd, ec) == 1 {
		goto H
	}
e:
	k5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k6
	Fn1867(m, b+5696, b+2160, 68192, 1105896)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cY
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k7
	if cY != 1 {
		goto I
	}
	pg = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	if base.F64_ne(pg, float64(1)) != 0 {
		goto I
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k9
	Fn1867(m, b+5696, b+2144, 83040, 1105968)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cZ
	*(*float64)(unsafe.Add(a, uint32(l7))) = bf
	c0 = cZ & 4294967295
	if c0 == 7 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = 4607182418800017408
aC:
	la = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lb
	Fn1867(m, b+3520, b+2128, 83104, 1106040)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lf
	Fn1867(m, b+3488, b+2112, 83160, 1106112)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lj
	Fn51(m, b+5696, l2, b+2096, b+2080)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ll
aD:
	lm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lp
	Fn25(m, b+3520, b+2064, b+2048)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(c1+-1) {
		goto aE
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) != 1 {
		goto j
	}
J:
	mm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mn
	Fn1867(m, b+5696, b+1696, 82296, 1107048)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mo
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	pm = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bT = base.B2i32(da == 1) & base.F64_eq(pm, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(bT)
	if bT != 1 {
		goto aF
	}
	mp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mq
	Fn1867(m, b+5696, b+1680, 83216, 1107120)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = mr
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	pn = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(db) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(pn) == 0))
aF:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aS
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ms
	if 1 < uint64(aS+-1) {
		goto aG
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto K
	}
k:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aU
	my = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = my
	if 1 < uint64(aU+-1) {
		goto aH
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) == 1 {
		goto L
	}
	goto b
M:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[3]))
	bG = Fn1738(m, gd, 6)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = bG + gf
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bH))) = ge + 288
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(bG)
	cI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cI
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = o
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kJ
	Fn175(m, b+5696, b+2464, l2, b+2448, b+2432, b+2416, b+2400)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto h
N:
	eb = float64(0)
	if base.F64_gt(bc, eb)|base.F64_lt(bc, eb) != 1 {
		goto h
	}
	goto M
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	if uint64(r+-1) < 2 {
		bc = ac
		goto N
	}
	if r == 0 {
		goto h
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kE
	ar = b + 2480
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if aO != 1 {
		goto aI
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(ar)))
	ea = float64(0)
	N = base.F64_gt(d9, ea) | base.F64_lt(d9, ea)
m:
	if N != 0 {
		goto M
	}
	goto h
aJ:
	Fn1758(m, 42, 67216)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn1758(m, 42, 67216)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn1758(m, 42, 67216)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn1758(m, 42, 67216)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fV = *(*int32)(unsafe.Add(a, _consts[4]))
	by = 72
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[6]))))
	ap = bz * 12
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	fW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8])))
	if uint32(fW) <= uint32(K) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7]))) = K + bA
	fX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(K)>>4)))) = uint8(by)
	x = K
aN:
	L = fV + x
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	cv = 4645550976562888704
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	bB = b + 304
	g = *(*float64)(unsafe.Add(a, uint32(bB)))
	cx = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto n
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aO
	}
	cz = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cz) {
		goto aP
	}
	cA = cz
aQ:
	Z = cA
P:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[4]))
	bF = f2 + x
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if Z == 0 {
		goto aR
	}
	cC = Z
aS:
	*(*int64)(unsafe.Add(a, uint32(bF+f1)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = n
	cD = 4645550976562888704
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(x)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kA
	Fn214(m, b+5696, b+288, b+272, b+256, b+240)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cH
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn471(m, b+3232, b+224, b+208, b+192, b+176)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kC
	Fn1756(m, b+160)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1758(m, 42, 67216)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1758(m, 42, 67216)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h8
	Fn477(m, b+5696, b+2896)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aj
al:
	ij = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ik
	Fn1867(m, b+3584, b+2848, 83176, 1096680)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aZ
	if 1 < uint64(aA+-1) {
		goto aT
	}
	dH = float64(0)
	if base.F64_gt(aZ, dH)|base.F64_lt(aZ, dH) != 1 {
		goto d
	}
aU:
	in = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iq
	Fn59(m, b+5696, l2, b+2816, b+2800)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto d
aT:
	if aA == 0 {
		goto d
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = im
	ag = b + 2832
	aB = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aB != 1 {
		goto aV
	}
	dI = *(*float64)(unsafe.Add(a, uint32(ag)))
	dJ = float64(0)
	C = base.F64_gt(dI, dJ) | base.F64_lt(dI, dJ)
o:
	if C == 0 {
		goto d
	}
	goto aU
aV:
	a0 = *(*float64)(unsafe.Add(a, uint32(ag)))
	if aB&-129 == 67 {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[4]))
		eI = *(*int32)(unsafe.Add(a, uint32(eH+base.I32_trunc_sat_f64_u(a0))))
		C = base.B2i32(eI != eG)
		goto o
	}
	if aB == 4 {
		C = base.F64_ne(a0, float64(0))
		goto o
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	goto o
am:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iw
	Fn477(m, b+3328, b+2736)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto an
F:
	i4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = i5
	Fn1867(m, b+5696, b+2688, 83048, 1103952)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oZ
	if base.I32_wrap_i64(cb) != 1 {
		goto aW
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = i7
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_add(o0, float64(-1))
	ja = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ja
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cc
	if base.I32_wrap_i64(cc) == 0 {
		goto aK
	}
	jb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = je
	Fn529(m, b+5696, b+2656, 83048, b+2640, 1104024, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ji
	Fn1867(m, b+5696, b+2624, 68192, 1104096)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cd
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jj
	if cd != 1 {
		goto aY
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_eq(o1, float64(4)) != 0 {
		goto b
	}
aY:
	jk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jl
	Fn1867(m, b+3616, b+2608, 83048, 1104168)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if jm != 1 {
		goto Q
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_ne(o2, float64(0)) != 0 {
		goto Q
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jo
	Fn1867(m, b+5696, b+2592, 68192, 1104240)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ce
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jp
	if ce != 1 {
		goto R
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_ne(o3, float64(0)) != 0 {
		goto R
	}
	if b8 == 0 {
		goto aJ
	}
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cf
	cg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cg
	jq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	jr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jq
	Fn529(m, b+5696, b+2576, 68192, b+2560, 1104312, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
R:
	e8 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if e8 != 7 {
		goto S
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(l8)))
	bk = base.I32_trunc_sat_f64_u(o4)
	if bk != 0 {
		goto S
	}
	if bk != 0 {
		goto aZ
	}
	dN = float64(0)
a0:
	r = 2
	ac = dN
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = r
	if 1 < uint64(r+-1) {
		goto a2
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) == 1 {
		goto T
	}
	goto l
G:
	iG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iH
	Fn1867(m, b+5696, b+320, 82320, 1097544)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if eT != 7 {
		goto O
	}
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.I32_trunc_sat_f64_u(oV) != 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eU == 0 {
		goto aL
	}
	iI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iL
	Fn529(m, b+5696, b+144, 82320, b+128, 1097616, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto g
aq:
	if aC == 0 {
		goto g
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	ah = b + 336
	aD = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if aD != 1 {
		goto a3
	}
	dL = *(*float64)(unsafe.Add(a, uint32(ah)))
	dM = float64(0)
	D = base.F64_gt(dL, dM) | base.F64_lt(dL, dM)
p:
	if D == 0 {
		goto g
	}
	goto G
a3:
	a2 = *(*float64)(unsafe.Add(a, uint32(ah)))
	if aD&-129 == 67 {
		eP = 0
		eQ = *(*int32)(unsafe.Add(a, _consts[4]))
		eR = *(*int32)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(a2))))
		D = base.B2i32(eR != eP)
		goto p
	}
	if aD == 4 {
		D = base.F64_ne(a2, float64(0))
		goto p
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)
	goto p
ar:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	Fn477(m, b+3328, b+96)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto as
aW:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i9
	Fn477(m, b+3328, b+2672)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto aX
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	ff = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	o8 = *(*float64)(unsafe.Add(a, uint32(l8)))
	ad = base.F64_convert_i32_u(base.B2i32(ff == 7) & base.B2i32(base.I32_trunc_sat_f64_u(o8) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ad
	dT = float64(0)
	if base.F64_gt(ad, dT)|base.F64_lt(ad, dT) != 0 {
		ae = ad
		goto a4
	}
	jD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jE
	Fn1867(m, b+5696, b+832, 82856, 1109280)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a5
	if 1 < uint64(aF+-1) {
		goto a5
	}
	dU = float64(0)
	ak = base.F64_gt(a5, dU) | base.F64_lt(a5, dU) ^ 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	dX = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = dX
	ae = dX
a4:
	dY = float64(0)
	if base.F64_gt(ae, dY)|base.F64_lt(ae, dY) != 0 {
		af = ae
		goto V
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jI
	Fn1867(m, b+5696, b+800, 68192, 1109352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 2
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bl = base.B2i32(jJ != 1) | base.F64_ne(o9, float64(1))
	dZ = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = dZ
	if bl != 1 {
		af = dZ
		goto V
	}
	jK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jL
	Fn1867(m, b+5696, b+784, 68192, 1109424)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 2
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	d0 = base.F64_convert_i32_u(base.B2i32(jM != 1) | base.F64_ne(pa, float64(3)))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = d0
	af = d0
V:
	d1 = float64(0)
	if base.F64_gt(af, d1)|base.F64_lt(af, d1) != 0 {
		goto c
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = Fn1738(m, fm, 6)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = bm + fo
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bn))) = fn + 288
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(bm)
	ci = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ci
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = l
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jR
	Fn175(m, b+5696, b+768, l2, b+752, b+736, b+720, b+704)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jT
	Fn1867(m, b+5696, b+688, 83744, 1109496)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cj
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jU
	if base.I32_wrap_i64(cj) != 72 {
		goto a6
	}
	fr = *(*int32)(unsafe.Add(a, _consts[4]))
	pb = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(pb))))
	bo = 1
	d2 = base.F64_convert_i32_u(fs)
a7:
	if bo == 0 {
		goto c
	}
	if base.F64_ne(d2, float64(1)) != 0 {
		goto c
	}
	jY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jZ
	Fn1867(m, b+5696, b+656, 82856, 1109568)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a7
	if 1 < uint64(aH+-1) {
		goto a8
	}
	d3 = float64(0)
	if base.F64_gt(a7, d3)|base.F64_lt(a7, d3) == 1 {
		goto W
	}
c:
	kq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kr
	Fn1867(m, b+5696, b+432, 83040, 1109784)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aL
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cu
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l6))) = cu
	if base.I32_wrap_i64(aL) != 7 {
		goto a9
	}
	pe = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(pe) == 0 {
		goto b
	}
a9:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kt
	Fn1867(m, b+5696, b+416, 83176, 1109856)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a9
	if 1 < uint64(aM+-1) {
		goto ba
	}
	d6 = float64(0)
	if base.F64_gt(a9, d6)|base.F64_lt(a9, d6) == 1 {
		goto X
	}
	goto b
S:
	js = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jt
	Fn1867(m, b+5696, b+2544, 82856, 1104384)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ch
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ju
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	r = ch
	ac = o5
	goto a1
aZ:
	dN = float64(1)
	goto a0
T:
	jx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jy
	Fn1867(m, b+5696, b+2512, 68192, 1104456)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if jz != 1 {
		goto bb
	}
	dS = float64(1)
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_eq(o6, dS) != 0 {
		a4 = dS
		goto bc
	}
bb:
	jA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jB
	Fn1867(m, b+5696, b+2496, 68192, 1104528)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	a4 = base.F64_convert_i32_u(base.B2i32(jC == 1) & base.F64_eq(o7, float64(3)))
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = a4
	bc = a4
	goto N
a2:
	if r == 0 {
		goto l
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jw
	ai = b + 2528
	aE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aE != 1 {
		goto bd
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(ai)))
	dR = float64(0)
	E = base.F64_gt(dQ, dR) | base.F64_lt(dQ, dR)
q:
	if E == 0 {
		goto l
	}
	goto T
bd:
	a3 = *(*float64)(unsafe.Add(a, uint32(ai)))
	if aE&-129 == 67 {
		fa = 0
		fb = *(*int32)(unsafe.Add(a, _consts[4]))
		fc = *(*int32)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(a3))))
		E = base.B2i32(fc != fa)
		goto q
	}
	if aE == 4 {
		E = base.F64_ne(a3, float64(0))
		goto q
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(a3) != 0)
	goto q
a5:
	if base.B2i32(aF == 0) != 0 {
		ak = 1
		goto U
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jG
	aj = b + 816
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if aG != 1 {
		goto be
	}
	dV = *(*float64)(unsafe.Add(a, uint32(aj)))
	dW = float64(0)
	F = base.F64_gt(dV, dW) | base.F64_lt(dV, dW)
r:
	ak = base.B2i32(F == 0)
	goto U
be:
	a6 = *(*float64)(unsafe.Add(a, uint32(aj)))
	if aG&-129 == 67 {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[4]))
		fj = *(*int32)(unsafe.Add(a, uint32(fi+base.I32_trunc_sat_f64_u(a6))))
		F = base.B2i32(fj != fh)
		goto r
	}
	if aG == 4 {
		F = base.F64_ne(a6, float64(0))
		goto r
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0)
	goto r
a6:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jW
	Fn1167(m, b+5696, b+672)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	pc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bo = base.B2i32(jX == 1)
	d2 = pc
	goto a7
W:
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j3
	Fn1867(m, b+5696, b+624, 84016, 1109640)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ck
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = j4
	if base.I32_wrap_i64(ck) != 72 {
		goto bf
	}
	fz = 0
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	pd = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	fA = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(pd))+12))
	if fA == fz {
		goto bg
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	Fn1867(m, b+5696, b+544, 68168, 1109712)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aJ
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	j7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j8
	Fn1159(m, b+5696, b+528, b+512, b+496)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ka
	goto c
a8:
	if aH == 0 {
		goto c
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j1
	al = b + 640
	aI = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if aI != 1 {
		goto bh
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(al)))
	d5 = float64(0)
	G = base.F64_gt(d4, d5) | base.F64_lt(d4, d5)
s:
	if G == 0 {
		goto c
	}
	goto W
bh:
	a8 = *(*float64)(unsafe.Add(a, uint32(al)))
	if aI&-129 == 67 {
		fv = 0
		fw = *(*int32)(unsafe.Add(a, _consts[4]))
		fx = *(*int32)(unsafe.Add(a, uint32(fw+base.I32_trunc_sat_f64_u(a8))))
		G = base.B2i32(fx != fv)
		goto s
	}
	if aI == 4 {
		G = base.F64_ne(a8, float64(0))
		goto s
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0)
	goto s
bf:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kj
	Fn1867(m, b+3344, b+608, 68168, 1260120)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kp
	Fn1159(m, b+5696, b+592, b+576, b+560)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto c
bg:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	br = 72
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[6]))))
	am = bq * 12
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	fD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	if uint32(fD) <= uint32(H) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7]))) = H + bs
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(H)>>4)))) = uint8(br)
	w = H
bj:
	I = bp + w
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	kb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kc
	bt = b + 480
	f = *(*float64)(unsafe.Add(a, uint32(bt)))
	cn = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	co = cn + -1
	if 3 < uint64(co) {
		goto t
	}
	switch base.I32_wrap_i64(co) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bk
	}
	cp = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cp) {
		goto bl
	}
	cq = cp
bm:
	Y = cq
Y:
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = fJ + w
	*(*int32)(unsafe.Add(a, uint32(bx))) = 1
	if Y == 0 {
		goto bn
	}
	cs = Y
bo:
	*(*int64)(unsafe.Add(a, uint32(bx+fI)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(w)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ct
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kf
	Fn804(m, b+5696, b+464, b+448)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kh
	goto c
bi:
	fF = Fn1760(m, bs, br)
	a = m.M
	w = fF
	goto bj
t:
	Y = cn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto Y
bk:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto t
	}
bp:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bw = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bq:
	Y = base.I64_extend_i32_u(bw) | -2212217395085312
	goto Y
bl:
	cq = 9221120237041090560
	goto bm
Z:
	fG = 0
	bu = Fn1738(m, fG, 4)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, _consts[4]))
	an = bu + fH
	cr = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(an))) = base.F64_lt(f, float64(0))
	if uint64(cr) < 4294967296 {
		goto br
	}
	bv = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bv
	bw = bu
	goto bq
br:
	bv = 1
	goto bs
bn:
	cs = -2243003720663040
	goto bo
X:
	kw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kz
	Fn59(m, b+5696, l2, b+384, b+368)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto b
ba:
	if aM == 0 {
		goto b
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kv
	ao = b + 400
	aN = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if aN != 1 {
		goto bt
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(ao)))
	d8 = float64(0)
	J = base.F64_gt(d7, d8) | base.F64_lt(d7, d8)
u:
	if J == 0 {
		goto b
	}
	goto X
bt:
	ba = *(*float64)(unsafe.Add(a, uint32(ao)))
	if aN&-129 == 67 {
		fP = 0
		fQ = *(*int32)(unsafe.Add(a, _consts[4]))
		fR = *(*int32)(unsafe.Add(a, uint32(fQ+base.I32_trunc_sat_f64_u(ba))))
		J = base.B2i32(fR != fP)
		goto u
	}
	if aN == 4 {
		J = base.F64_ne(ba, float64(0))
		goto u
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto u
aM:
	fY = Fn1760(m, bA, by)
	a = m.M
	x = fY
	goto aN
n:
	Z = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto P
aO:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto n
	}
bu:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bv:
	Z = base.I64_extend_i32_u(bE) | -2212217395085312
	goto P
aP:
	cA = 9221120237041090560
	goto aQ
aa:
	fZ = 0
	bC = Fn1738(m, fZ, 4)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = bC + f0
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(g, float64(0))
	if uint64(cB) < 4294967296 {
		goto bw
	}
	bD = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bD
	bE = bC
	goto bv
bw:
	bD = 1
	goto bx
aR:
	cC = -2243003720663040
	goto aS
aI:
	bb = *(*float64)(unsafe.Add(a, uint32(ar)))
	if aO&-129 == 67 {
		ga = 0
		gb = *(*int32)(unsafe.Add(a, _consts[4]))
		gc = *(*int32)(unsafe.Add(a, uint32(gb+base.I32_trunc_sat_f64_u(bb))))
		N = base.B2i32(gc != ga)
		goto m
	}
	if aO == 4 {
		N = base.F64_ne(bb, float64(0))
		goto m
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto m
H:
	kO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kP
	Fn1867(m, b+3552, b+2352, 83800, 1105752)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if gm != 72 {
		goto by
	}
	gn = 0
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	pf = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	gp = *(*int32)(unsafe.Add(a, uint32(bI+base.I32_trunc_sat_f64_u(pf))+12))
	if gp == gn {
		goto bz
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cJ
	Fn1867(m, b+3504, b+2272, 68168, 1105824)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cM
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kT
	Fn1159(m, b+3536, b+2256, b+2240, b+2224)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto e
aA:
	if aP == 0 {
		goto e
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kN
	as = b + 2368
	aQ = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if aQ != 1 {
		goto bA
	}
	ed = *(*float64)(unsafe.Add(a, uint32(as)))
	ee = float64(0)
	O = base.F64_gt(ed, ee) | base.F64_lt(ed, ee)
v:
	if O == 0 {
		goto e
	}
	goto H
bA:
	be = *(*float64)(unsafe.Add(a, uint32(as)))
	if aQ&-129 == 67 {
		gi = 0
		gj = *(*int32)(unsafe.Add(a, _consts[4]))
		gk = *(*int32)(unsafe.Add(a, uint32(gj+base.I32_trunc_sat_f64_u(be))))
		O = base.B2i32(gk != gi)
		goto v
	}
	if aQ == 4 {
		O = base.F64_ne(be, float64(0))
		goto v
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(be) != 0)
	goto v
by:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cU
	Fn1867(m, b+3472, b+2336, 68168, 1259904)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cW
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k4
	Fn1159(m, b+5696, b+2320, b+2304, b+2288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto e
bz:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bK = 72
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[6]))))
	at = bJ * 12
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	gs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
	if uint32(gs) <= uint32(P) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7]))) = P + bL
	gt = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(P)>>4)))) = uint8(bK)
	y = P
bC:
	Q = bI + y
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	kU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kV
	bM = b + 2208
	h = *(*float64)(unsafe.Add(a, uint32(bM)))
	cN = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto w
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bD
	}
	cP = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cP) {
		goto bE
	}
	cQ = cP
bF:
	aa = cQ
ab:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = gy + y
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	if aa == 0 {
		goto bG
	}
	cS = aa
bH:
	*(*int64)(unsafe.Add(a, uint32(bQ+gx)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(y)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cT
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kY
	Fn804(m, b+5696, b+2192, b+2176)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = k0
	goto e
bB:
	gu = Fn1760(m, bL, bK)
	a = m.M
	y = gu
	goto bC
w:
	aa = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto ab
bD:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto w
	}
bI:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bJ:
	aa = base.I64_extend_i32_u(bP) | -2212217395085312
	goto ab
bE:
	cQ = 9221120237041090560
	goto bF
ac:
	gv = 0
	bN = Fn1738(m, gv, 4)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, _consts[4]))
	au = bN + gw
	cR = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(h, float64(0))
	if uint64(cR) < 4294967296 {
		goto bK
	}
	bO = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bO
	bP = bN
	goto bJ
bK:
	bO = 1
	goto bL
bG:
	cS = -2243003720663040
	goto bH
f:
	nX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nY
	Fn1867(m, b+5696, b+1328, 83192, 1108848)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dA
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nZ
	if base.I32_wrap_i64(dA) != 1 {
		goto bM
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n1
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	pG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_add(pG, float64(1))
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = n4
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dB
	if base.I32_wrap_i64(dB) == 0 {
		goto az
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = n8
	Fn529(m, b+5696, b+1296, 83192, b+1280, 1108920, 1)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = oc
	Fn1867(m, b+5696, b+1264, 83048, 1108992)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dC
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = od
	if base.I32_wrap_i64(dC) != 1 {
		goto bO
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = of
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	pH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_add(pH, float64(-1))
	oi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = oi
	dD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dD
	if base.I32_wrap_i64(dD) == 0 {
		goto ay
	}
	oj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = om
	Fn529(m, b+5696, b+1232, 83048, b+1216, 1109064, 1)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = oo
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	et = float64(0)
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.F64_eq(eu, et) != 0 {
		goto bQ
	}
	ev = et
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ev
	if base.F64_ne(eu, float64(0)) != 0 {
		goto bS
	}
	op = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = os
	Fn26(m, b+5696, l2, b+1200, b+1184)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
bS:
	ot = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ou
	Fn1867(m, b+5696, b+1168, 83192, 1109136)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dE
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ov
	if base.I32_wrap_i64(dE) != 1 {
		goto bT
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ox
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	pI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_add(pI, float64(-1))
	oA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = oA
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dF
	if base.I32_wrap_i64(dF) == 0 {
		goto ax
	}
	oB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oE
	Fn529(m, b+5696, b+1136, 83192, b+1120, 1109208, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = oG
	goto b
bV:
	Fn1758(m, 42, 67216)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn1758(m, 42, 67216)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn1758(m, 42, 67216)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn1758(m, 42, 67216)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	mF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mG
	Fn1867(m, b+5696, b+1600, 68192, 1107264)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if mH != 1 {
		goto b
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_ne(pp, float64(5)) != 0 {
		goto b
	}
	mI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mJ
	Fn1867(m, b+5696, b+1584, 83040, 1107336)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aW
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dd
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l6))) = dd
	if base.I32_wrap_i64(aW) != 7 {
		goto bZ
	}
	pq = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(pq) == 0 {
		goto b
	}
bZ:
	mK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mL
	Fn1867(m, b+5696, b+1568, 83216, 1107408)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = df
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dg
	dh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = de
	z = b + 1552
	t = b + 1536
	he = m.G0
	i = he - 32
	m.G0 = i
	di = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if di != 1 {
		goto b0
	}
	mM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	pr = *(*float64)(unsafe.Add(a, uint32(z)))
	ps = *(*float64)(unsafe.Add(a, uint32(t)))
	U = base.B2i32(mM == 1) & base.F64_eq(pr, ps)
x:
	m.G0 = i + 32
	if U != 0 {
		goto f
	}
	mR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mS
	Fn1867(m, b+5696, b+1520, 83216, 1107480)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dk
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(l7))) = dk
	mT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mU
	Fn1867(m, b+5696, b+1504, 4208, 1107552)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dl
	dm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	A = b + 1488
	u = b + 1472
	hi = m.G0
	j = hi - 32
	m.G0 = j
	dn = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if dn != 1 {
		goto b1
	}
	mV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	pv = *(*float64)(unsafe.Add(a, uint32(A)))
	pw = *(*float64)(unsafe.Add(a, uint32(u)))
	V = base.B2i32(mV == 1) & base.F64_eq(pv, pw)
y:
	m.G0 = j + 32
	if V != 0 {
		goto f
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = m1
	Fn1867(m, b+5696, b+1456, 83144, 1107624)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dp
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(l8))) = dp
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dq
	dr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dq
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = m3
	B = b + 1440
	v = b + 1424
	hl = m.G0
	k = hl - 32
	m.G0 = k
	ds = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if ds != 1 {
		goto b2
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	pz = *(*float64)(unsafe.Add(a, uint32(B)))
	pA = *(*float64)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(m4 == 1) & base.F64_eq(pz, pA)
z:
	m.G0 = k + 32
	if W != 0 {
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if hn == 0 {
		goto bV
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dt
	du = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = du
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = du
	Fn529(m, b+5696, b+1408, 83144, b+1392, 1107696, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[3]))
	hr = *(*int32)(unsafe.Add(a, _consts[4]))
	pD = *(*float64)(unsafe.Add(a, uint32(l8)))
	ay = base.I32_trunc_sat_f64_u(pD)
	X = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	hs = base.B2i32(X != 72)
	p = float64(0)
	b0 = hp
b3:
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = p
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dv
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nb
	if X != 72 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	ht = *(*int32)(unsafe.Add(a, uint32(hr+ay)))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(ht)
b5:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if ng != 1 {
		goto b6
	}
	pE = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.F64_lt(p, pE) != 0 {
		goto ad
	}
	goto f
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 2
	bR = base.I32_trunc_sat_f64_u(bf)
	if bR != 0 {
		goto b7
	}
	ef = float64(0)
b8:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = ef
	if bR == 0 {
		goto aD
	}
	goto aC
b7:
	ef = float64(1)
	goto b8
j:
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lt
	Fn1867(m, b+5696, b+2016, 83192, 1106184)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c2
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lu
	if base.I32_wrap_i64(c2) != 1 {
		goto b9
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lw
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	ph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_add(ph, float64(1))
	lz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = lz
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c3
	if base.I32_wrap_i64(c3) == 0 {
		goto bY
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = lD
	Fn529(m, b+3456, b+1984, 83192, b+1968, 1106256, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lF
	Fn1867(m, b+5696, b+1952, 83824, 1106328)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l2)
	gP = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = gP + l2
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+1968)))
	pi = *(*float64)(unsafe.Add(a, uint32(bS)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c6
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lI
	Fn1180(m, b+5696, b+1936, b+1920, b+1904)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lK
	Fn1867(m, b+3440, b+1888, 83824, 1106688)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lM
	Fn1181(m, b+5696, b+1872)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if c0 != 7 {
		goto cb
	}
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto ae
	}
cb:
	lN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lO
	Fn1867(m, b+5696, b+1856, 83048, 1106760)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	pj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = pj
	if base.I32_wrap_i64(c7) != 1 {
		goto cc
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lQ
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	pk = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_add(pk, float64(-1))
	lT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lT
	c8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c8
	if base.I32_wrap_i64(c8) == 0 {
		goto bX
	}
	lU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lX
	Fn529(m, b+3392, b+1824, 83048, b+1808, 1106832, 1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	pl = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.F64_ne(pl, float64(0)) != 0 {
		goto ae
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ma
	Fn26(m, b+5696, l2, b+1792, b+1776)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
ae:
	mb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mc
	Fn1867(m, b+3424, b+1760, 83192, 1106904)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if gY != 1 {
		goto ce
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = me
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_add(ek, float64(-1))
	mh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mh
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c9
	if base.I32_wrap_i64(c9) == 0 {
		goto bW
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ml
	Fn529(m, b+5696, b+1728, 83192, b+1712, 1106976, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = ek
	goto J
aE:
	if c1 == 0 {
		goto j
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lr
	av = b + 2032
	aR = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if aR != 1 {
		goto cg
	}
	ei = *(*float64)(unsafe.Add(a, uint32(av)))
	ej = float64(0)
	R = base.F64_gt(ei, ej) | base.F64_lt(ei, ej)
A:
	if R != 0 {
		goto J
	}
	goto j
cg:
	bg = *(*float64)(unsafe.Add(a, uint32(av)))
	if aR&-129 == 67 {
		gI = 0
		gJ = *(*int32)(unsafe.Add(a, _consts[4]))
		gK = *(*int32)(unsafe.Add(a, uint32(gJ+base.I32_trunc_sat_f64_u(bg))))
		R = base.B2i32(gK != gI)
		goto A
	}
	if aR == 4 {
		R = base.F64_ne(bg, float64(0))
		goto A
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(bg) != 0)
	goto A
b9:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ly
	Fn477(m, b+5696, b+2000)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto ca
cc:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lS
	Fn477(m, b+3328, b+1840)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto cd
ce:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mg
	Fn477(m, b+5696, b+1744)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto cf
K:
	mv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mw
	Fn1867(m, b+5696, b+1648, 82392, 1107192)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mx
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	po = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(dc) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(po) != 0))
	goto k
aG:
	if aS == 0 {
		goto k
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mu
	aw = b + 1664
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aT != 1 {
		goto ch
	}
	en = *(*float64)(unsafe.Add(a, uint32(aw)))
	eo = float64(0)
	S = base.F64_gt(en, eo) | base.F64_lt(en, eo)
B:
	if S == 0 {
		goto k
	}
	goto K
ch:
	bh = *(*float64)(unsafe.Add(a, uint32(aw)))
	if aT&-129 == 67 {
		g3 = 0
		g4 = *(*int32)(unsafe.Add(a, _consts[4]))
		g5 = *(*int32)(unsafe.Add(a, uint32(g4+base.I32_trunc_sat_f64_u(bh))))
		S = base.B2i32(g5 != g3)
		goto B
	}
	if aT == 4 {
		S = base.F64_ne(bh, float64(0))
		goto B
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0)
	goto B
L:
	mB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mC
	Fn283(m, b+5696, l2, b+1616)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mE
	goto b
aH:
	if aU == 0 {
		goto b
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mA
	ax = b + 1632
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if aV != 1 {
		goto ci
	}
	er = *(*float64)(unsafe.Add(a, uint32(ax)))
	es = float64(0)
	T = base.F64_gt(er, es) | base.F64_lt(er, es)
C:
	if T == 0 {
		goto b
	}
	goto L
ci:
	bi = *(*float64)(unsafe.Add(a, uint32(ax)))
	if aV&-129 == 67 {
		g7 = 0
		g8 = *(*int32)(unsafe.Add(a, _consts[4]))
		g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(bi))))
		T = base.B2i32(g9 != g7)
		goto C
	}
	if aV == 4 {
		T = base.F64_ne(bi, float64(0))
		goto C
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(bi) != 0)
	goto C
b0:
	bU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bV = base.I32_wrap_i64(di)
	if bV&-129 != 67 {
		goto cj
	}
	if bU&-129 == 67 {
		mN = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = mN
		mO = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = mO
		mP = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(i))) = mP
		mQ = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = mQ
		hf = Fn1850(m, i+16, i)
		a = m.M
		U = hf
		goto x
	}
cj:
	if bV != bU {
		U = 0
		goto x
	}
	pt = *(*float64)(unsafe.Add(a, uint32(z)))
	pu = *(*float64)(unsafe.Add(a, uint32(t)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(pt) == base.I32_trunc_sat_f64_u(pu))
	goto x
b1:
	bW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bX = base.I32_wrap_i64(dn)
	if bX&-129 != 67 {
		goto ck
	}
	if bW&-129 == 67 {
		mW = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = mW
		mX = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(j))) = mY
		mZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = mZ
		hj = Fn1850(m, j+16, j)
		a = m.M
		V = hj
		goto y
	}
ck:
	if bX != bW {
		V = 0
		goto y
	}
	px = *(*float64)(unsafe.Add(a, uint32(A)))
	py = *(*float64)(unsafe.Add(a, uint32(u)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(px) == base.I32_trunc_sat_f64_u(py))
	goto y
b2:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = base.I32_wrap_i64(ds)
	if bZ&-129 != 67 {
		goto cl
	}
	if bY&-129 == 67 {
		m5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = m5
		m6 = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = m6
		m7 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k))) = m7
		m8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = m8
		hm = Fn1850(m, k+16, k)
		a = m.M
		W = hm
		goto z
	}
cl:
	if bZ != bY {
		W = 0
		goto z
	}
	pB = *(*float64)(unsafe.Add(a, uint32(B)))
	pC = *(*float64)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(pB) == base.I32_trunc_sat_f64_u(pC))
	goto z
b4:
	nc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nd
	Fn1167(m, b+5696, b+1376)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = nf
	goto b5
ad:
	if X != 72 {
		goto cm
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto af
	}
	q = base.I32_trunc_sat_f64_u(p)
cn:
	if 2147483646 < uint32(q) {
		goto ag
	}
	if base.F64_ne(p, base.F64_convert_i32_u(q)) != 0 {
		goto ag
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	az = b2 + ay
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(hx) <= uint32(q) {
		goto co
	}
	hy = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(q) < uint32(hy) {
		goto cp
	}
co:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dw
i:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dy
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nl
	if base.I32_wrap_i64(dy) != 0 {
		goto cq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(ay)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dz
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nm
	Fn1040(m, b+5696, b+1008, q)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = no
cq:
	np = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nq
D:
	nJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nO
	Fn105(m, b+5696, l2, b+992, b+976, b+960)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if b0&1 == 0 {
		hF = 0
		hG = Fn1738(m, hF, 6)
		a = m.M
		hH = *(*int32)(unsafe.Add(a, _consts[4]))
		b3 = hG + hH
		*(*int32)(unsafe.Add(a, uint32(b3)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b3))) = hq + 289
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	nR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	Fn28(m, b+5696, b+944, l2, b+928, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nW
	pF = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	p = base.F64_add(pF, float64(1))
	b0 = 1
	goto b3
b6:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = nk
	hv = Fn1862(m, b+1360, b+1344)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv != -1 {
		goto f
	}
	goto ad
cm:
	if X&-129 != 67 {
		goto cr
	}
	nx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nA
	Fn584(m, b+5696, b+1072, b+1056)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nC
	goto D
af:
	if base.F64_gt(p, float64(0)) != 0 {
		goto cs
	}
	b1 = 0
ct:
	q = b1
	goto cn
cs:
	b1 = -1
	goto ct
ag:
	nr = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nu
	Fn1160(m, b+5696, b+1040, b+1024)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nw
	goto D
cp:
	hz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = *(*int64)(unsafe.Add(a, uint32(b2+hz+q<<3)))
	if s == 0 {
		dx = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dx
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dx
		goto i
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
		goto i
	}
	if s&4398046511104 != 0 {
		Fn1739(m, b+5696, s)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
cr:
	nD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nG
	Fn1160(m, b+5696, b+1104, b+1088)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nI
	goto D
bM:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = n3
	Fn477(m, b+5696, b+1312)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto bN
bO:
	og = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = oh
	Fn477(m, b+5696, b+1248)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto bP
bQ:
	ev = float64(1)
	goto bR
bT:
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oz
	Fn477(m, b+5696, b+1152)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto bU
av:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto aw
}
func Fn32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var iI, b, iJ, iK, iL, c, cu, iM, cv, iN, cw, cx, iO, iP, iQ, cy int32
	var H, I, iR, iS, iT, iU, iV, cz, k, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, cA, i4, i5, i6, i7, cB, i8, i9, ja, jb, J, jc, jd, je, jf int32
	var jg, jh, K, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, cC, cD, cE, jx, cF, aU, jy, jz, jA, jB, jC, jD, cG, cH int32
	var cI, aV, L, jE, jF, jG, B, N, cJ, jH, cK, jI, aW, cL, cM, jJ int32
	var jK, cN, jL, jM, jN, jO, cO, cP, cQ, aX, O, jP, jQ, jR, P, Q int32
	var jS, jT, jU, jV, jW, jX, aY, jY, jZ, j0, R, j1, j2, cR, cS, cT int32
	var cU, cV, j3, j4, j5, cW, cX, cY, j6, j7, j8, j9, cZ, c0, c1, aZ int32
	var S, ka, kb, kc, T, U, kd, ke, kf, kg, kh, c2, c3, c4, a0, c5 int32
	var ki, kj, kk, c6, c7, c8, kl, km, kn, ko, c9, da, db, a1, V, kp int32
	var kq, kr, W, X, ks, kt, ku, kv, kw, dc, dd, de, a2, kx, ky, kz int32
	var Y, kA, kB, kC, df, dg, dh, kD, kE, kF, kG, di, dj, dk, a3, Z int32
	var kH, kI, kJ, aa, ab, kK, kL, kM, kN, kO, dl, dm, dn, kP, kQ, kR int32
	var do, dp, dq, kS, kT, kU, kV, dr, ds, dt, a4, ac, kW, kX, kY, ad int32
	var ae, kZ, k0, k1, k2, k3, k4, du, dv, dw, a5, af, k5, k6, k7, ag int32
	var ah, k8, k9, la, C, lb, lc, ld, le, lf, lg, lh, li, dx, dy, dz int32
	var a6, dA, lj, lk, ll, dB, dC, dD, lm, ln, lo, lp, dE, dF, dG, a7 int32
	var ai, lq, lr, ls, aj, ak, lt, lu, lv, lw, lx, dH, dI, dJ, a8, ly int32
	var lz, lA, al, lB, lC, lD, dK, dL, dM, lE, lF, lG, lH, dN, dO, dP int32
	var a9, am, lI, lJ, lK, an, ao, lL, lM, lN, lO, lP, lQ, dQ, dR, dS int32
	var ba, ap, lR, lS, lT, aq, ar, lU, lV, lW, as, lX, lY, lZ, l5, l6 int32
	var l7, dT, dU, dV, bb, at, l8, l9, ma, D, au, dW, mb, dX, mc, bc int32
	var dY, dZ, md, me, d0, mf, mg, mh, mi, d1, d2, d3, bd, av, mj, mk int32
	var ml, E, aw, d4, mm, d5, mn, be, d6, d7, mo, mp, d8, mq, mr, ms int32
	var mt, d9, ea, eb, bf, ax, mu, mv, mw, ay, az, mx, my, mz, mA, mB int32
	var mC, ec, ed, ee, bg, aA, mD, mE, mF, F, aB, ef, mG, eg, mH, bh int32
	var eh, ei, mI, mJ, ej, mK, mL, mM, mN, ek, el, em, bi, aC, mO, mP int32
	var mQ, G, aD, en, mR, eo, mS, bj, ep, eq, mT, mU, er, mV, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, bk, m8, m9, na, aE, nb int32
	var nc, nd, es, et, eu, bl, aF, ne, nf, ng, aG, aH, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, ev, ew, ex, bm, aI, nq, nr, ns, aJ, aK, nt int32
	var nu, nv, nw, nx, ny, nz, ey, ez, eA, bn, aL, nA, nB, nC, aM, aN int32
	var nD, nE, nF, nG, bo, nH, nI, nJ, aO int32
	var d, nK, nL, eB, nM, nN, nO, nP, nQ, eC, nR, eD, nS, nT, nU, nV int64
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, l, n7, n8, n9, oa int64
	var ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, eE, eF, on, eG int64
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, eH, oB, eI int64
	var oC, oD, eJ, oE, oF, eK, eL, eM, eN, eO, oG, oH, oI, bp, oJ, oK int64
	var oL, oM, oN, oO, bq, oP, oQ, oR, br, oS, oT, eP, oU, oV, oW, oX int64
	var oY, oZ, eQ, o0, o1, o2, o3, o4, o5, bs, o6, o7, o8, bt, o9, pa int64
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, eR, eS, pn, po int64
	var pp, pq, pr, ps, pt, pu, pv, pw, px, eT, py, pz, pA, eU, pB, pC int64
	var pD, pE, pF, eV, pG, pH, pI, eW, pJ, pK, pL, pM, pN, eX, pO, pP int64
	var pQ, eY, pR, pS, pT, eZ, e0, pU, pV, pW, pX, e, pY, pZ, p0, p1 int64
	var e1, e2, p2, p3, e3, e4, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd int64
	var qe, qf, e5, e6, e7, e8, e9, aP, fa, fb, qg, qh, qi, qj, qk, ql int64
	var qm, qn, qo, qp, qq, bu, bv, fc, fd, qr, qs, qt, qu, fe, qv, qw int64
	var qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM int64
	var qN, qO, qP, qQ, qR, qS, qT, qU, qV, bw, bx, ff, fg, qW, qX, qY int64
	var qZ, fh, q0, q1, by, q2, q3, fi, q4, q5, q6, fj, fk, q7, q8, fl int64
	var q9, ra, rb, fm, rc, rd, re, rf, rg, rh, ri, rj, rk, bz, bA, fn int64
	var fo, rl, rm, rn, ro, fp, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, bB, bC, fq, fr, rA, rB, rC, rD, rE, rF, fs, rG, rH, rI, ft int64
	var rJ, rK, fu, rL, rM, rN, fv, rO, rP, rQ, rR, rS, rT, rU, rV, rW int64
	var bD, bE, fw, fx, rX, rY, rZ, r0, fy, r1, r2, r3, r4, r5, r6, r7 int64
	var r8, r9, sa, sb, fz, fA, fB, fC, sc, sd, se, sf, sg, sh, si, sj int64
	var fD, sk, sl, sm, bF, sn, so, sp, bG, fE, sq, sr, fF, ss, st, su int64
	var fG, sv, sw, sx, sy, sz, sA, sB, sC, sD, bH, bI, fH, fI, sE, sF int64
	var sG, sH, fJ, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, fK, fL int64
	var fM, fN, sT, sU, sV, sW, sX, sY, sZ, s0, fO, s1, s2, s3, fP, s4 int64
	var s5, fQ, s6, s7, s8, fR, s9, ta, tb, tc, td, te, tf, tg, th, bJ int64
	var bK, fS, fT, ti, tj, tk, tl, fU, tm, tn, to, tp, tq, tr, ts, tt int64
	var tu, tv, tw, fV, fW, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, bL int64
	var bM, fX, fY, tH, tI, tJ, tK, fZ, tL, tM, tN, tO, tP, tQ, tR, tS int64
	var tT, tU, tV, f0, f1, f2, f3, tW, tX, tY, tZ, t0, t1, t2, t3, f4 int64
	var t4, t5, t6, f5, t7, t8, f6, t9, ua, ub, f7, uc, ud, ue, uf, ug int64
	var uh, ui, uj, uk, bN, bO, f8, f9, ul, um, un, uo, ga, up, uq, ur int64
	var us, ut, uu, uv, uw, ux, uy, uz, gb, gc, gd, ge, uA, uB, uC, uD int64
	var uE, uF, uG, uH, gf, uI, uJ, uK, bP, uL, uM, uN, bQ, gg, gh, uO int64
	var uP, gi, uQ, uR, uS, gj, uT, uU, uV, uW, uX, uY, uZ, u0, u1, bR int64
	var bS, gk, gl, u2, u3, u4, u5, gm, u6, u7, u8, u9, va, vb, vc, vd int64
	var ve, vf, vg, gn, gp, gq, gr, vh, vi, vj, vk, vl, vm, vn, vo, vp int64
	var vq, bT, bU, gs, gt, vr, vs, vt, vu, gu, vv, vw, vx, vy, vz, vA int64
	var vB, vC, vD, vE, vF, gv, gw, gx, gy, vG, vH, vI, vJ, vK, vL, gz int64
	var gA, vM, vN, vO, vP, vQ, vR, gB, gC, vS, vT, gD, gE, vU, vV, vW int64
	var vX, vY, vZ, v0, v1, v2, v3, v4, v5, gF, gG, gH, gI, gJ, aQ, gK int64
	var gL, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, bV, bW, wh, wi int64
	var wj, wk, wl, wm, wn, wo, gM, gN, gO, gP, gQ, aR, gR, gS, wp, wq int64
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, bX, bY, gT, gU, wA, wB, wC int64
	var wD, gV, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, gW, gX, wP int64
	var wQ, gY, gZ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, g0 int64
	var g1, g2, g3, g4, aS, g5, g6, w3, w4, w5, w6, w7, w8, w9, xa, xb int64
	var xc, xd, bZ, b0, xe, xf, xg, xh, xi, xj, xk, xl, g7, g8, g9, ha int64
	var hb, aT, hc, hd, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx int64
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, he int64
	var hf, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, hg, hh, hi, hj, xX int64
	var xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, hk, hl, x9, ya, yb int64
	var yc, yd, ye, yf, yg, yh, yi, hm, hn, yj, yk, yl, ym, yn, yo, ho int64
	var yp, yq, b1, yr, ys, yt, yu, b2, b3, hp, hq, yv, yw, yx, yy, hr int64
	var yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, hs, ht, hu, hv, yK int64
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, b4, b5, hw int64
	var hx, yY, yZ, y0, y1, hy, y2, y3, y4, y5, y6, y7, y8, y9, za, zb int64
	var zc, hz, hA, hB, hC, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, b6 int64
	var b7, hD, hE, zn, zo, zp, zq, hF, zr, zs, zt, zu, zv, zw, zx, zy int64
	var zz, zA, zB, hG, hH, hI, hJ, zC, zD, zE, zF, zG, zH, zI, zJ, zK int64
	var zL, b8, zM, zN, zO, b9, zP, zQ int64
	var zR, zS, n, zT, zU, hK, zV, zW, hL, hM, hN, hO, hP, ca, zX, hQ float64
	var zY, hR, hS, hT, hU, hV, cb, o, hW, cc, hX, zZ, f, z0, hY, hZ float64
	var h0, h1, h2, cd, p, h3, ce, h4, q, h5, cf, h6, z1, r, h7, cg float64
	var h8, s, h9, ch, ia, z2, t, ib, ci, ic, id, ie, ig, ih, cj, u float64
	var ii, ck, ij, z3, v, ik, cl, il, w, im, cm, in, z4, z5, x, io float64
	var cn, ip, y, iq, co, ir, z6, z, is, cp, it, iu, iv, iw, ix, cq float64
	var A, iy, cr, iz, z7, z8, z9, g, Aa, h, Ab, Ac, i, Ad, j, iA float64
	var iB, iC, iD, cs, Ae, Af, Ag, iE, iF, iG, iH, ct float64
	_ = iR
	iI = m.G0
	b = iI - 10192
	m.G0 = b
	if 33030144 <= uint32(b+6048) {
		goto x
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iJ-(b+6048)) < 131073 {
		goto x
	}
	Fn390(m, b+6048)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
x:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	nK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = nL
	Fn1867(m, b+6032, b+4720, 82376, 1121376)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	cu = c + l1
	zR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(cu)+2056)) = zR
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(cu)+2064)) = uint8(eB)
	if uint32(base.I32_wrap_i64(eB)) < 3 {
		goto b
	}
	iM = 0
	cv = *(*int32)(unsafe.Add(a, _consts[50]))
	if cv == iM {
		goto b
	}
	if uint32(l1) < uint32(cv) {
		goto W
	}
	iN = *(*int32)(unsafe.Add(a, _consts[51]))
	cw = int32(uint32(l1) >> 5)
	cx = iN + cw&134217472 + cw&224
	nM = *(*int64)(unsafe.Add(a, uint32(cx)))
	nN = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if nM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nN^-1) == 0 {
		goto b
	}
W:
	iO = *(*int32)(unsafe.Add(a, _consts[52]))
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(iO+int32(uint32(l1)>>9)))) = uint8(iP)
b:
	nO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nP
	Fn1867(m, l0, b+4704, 83744, 1121448)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eC
	zS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	cy = base.I32_trunc_sat_f64_u(zS)
	H = c + cy
	I = base.I32_wrap_i64(eC)
	iR = base.B2i32(I != 72)
	n = float64(0)
X:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nR
	eD = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eD
	if I != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 1
	iS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(iS)
Z:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if nW != 1 {
		goto aa
	}
	zT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if base.F64_lt(n, zT) != 0 {
		goto y
	}
ab:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oB
	cA = base.I32_wrap_i64(eH)
	if cA == 72 {
		goto ac
	}
	if cA == 0 {
		goto ad
	}
	eI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = eI
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = oD
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eI
	Fn529(m, b+5984, b+4592, 304, b+4576, 1127352, 1)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oF
ae:
	oH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = oI
	Fn1867(m, b+8144, b+4560, 83040, 1127424)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bp
	oK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = oK
	if base.I32_wrap_i64(bp) == 7 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
ag:
	oL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = oO
	Fn25(m, l0, b+4544, b+4528)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
ah:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bq
	oP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oP
	if 1 < uint64(bq+-1) {
		goto ai
	}
	hM = *(*float64)(unsafe.Add(a, uint32(l0)))
	hN = float64(0)
	if base.F64_gt(hM, hN)|base.F64_lt(hM, hN) == 1 {
		goto z
	}
c:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bs
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = o6
	if 1 < uint64(bs+-1) {
		goto aj
	}
	hS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	hT = float64(0)
	if base.F64_gt(hS, hT)|base.F64_lt(hS, hT) == 1 {
		goto A
	}
d:
	pj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = pm
	Fn1867(m, b+8144, b+4336, 83160, 1129224)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eR
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = po
	Fn1867(m, b+5968, b+4320, 80136, 1129296)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = pu
	Fn84(m, b+8144, l1, b+4304, b+4288, b+4272)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = pw
	Fn1867(m, b+8144, b+4256, 80112, 1129368)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = px
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eT
	py = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pA
	Fn1867(m, b+8144, b+4240, 80136, 1129440)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pB
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eU
	pC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = pE
	Fn1867(m, b+8144, b+4224, 83904, 1129512)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pF
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eV
	pG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = pI
	Fn1867(m, b+8144, b+4208, 83160, 1129584)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pJ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eW
	pK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = pM
	Fn1867(m, b+8144, b+4192, 85896, 1129656)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pN
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eX
	pO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = pQ
	Fn1867(m, b+8144, b+4176, 82800, 1129728)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pR
	if eY == 1 {
		cC = l0
		goto ak
	}
	pS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = pT
	Fn489(m, b+8144, b+4160)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cC = b + 8144
ak:
	o = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
am:
	jx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jx == 0 {
		goto an
	}
	cF = 1
	aU = int32(uint32(cE)>>7) & cF
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = eZ
	e0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = e0
	pU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = e0
	Fn529(m, b+8144, b+4144, 85896, b+4128, 1129800, cF)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pX
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e != 72 {
		goto ao
	}
	zZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jz = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(zZ))+12))
	if jz == 0 {
		goto ap
	}
	pY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = p1
	Fn1867(m, b+8144, b+3968, 68168, 1129872)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e1
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = p3
	Fn1867(m, b+8144, b+3952, 84352, 1129944)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e4
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = p6
	Fn1159(m, b+8144, b+3936, b+3920, b+3904)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = p9
aq:
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qm
	z0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	jM = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z0))+12))
	if jM == 0 {
		goto ar
	}
	qn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = qq
	Fn1867(m, b+8144, b+3824, 68168, 1130088)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bu
	fc = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = fc
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bu
	qr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = qr
	Fn1159(m, b+8144, b+3808, b+3792, b+3776)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qu
as:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qB
at:
	hY = base.F64_convert_i32_u(aU)
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 1 < uint64(fh+-1) {
		goto au
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	h0 = float64(0)
	if base.F64_gt(hZ, h0)|base.F64_lt(hZ, h0) == 1 {
		goto B
	}
C:
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = t3
	Fn1867(m, b+8144, b+2448, 82800, 1131096)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = f4
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = t4
	if f4 == 1 {
		dx = b + 6032
		goto av
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = t6
	Fn489(m, b+8144, b+2432)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	dx = b + 8144
av:
	x = *(*float64)(unsafe.Add(a, uint32(dx)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	dz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	a6 = 1
	dA = int32(uint32(dz) >> (uint(a6) % 32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u((dA ^ -1) & a6)
	if dA&a6 != 0 {
		goto ay
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if lj == 0 {
		goto az
	}
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = f5
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = t8
	f6 = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = f5
	Fn807(m, b+5776, b+2416, b+2400, 2012170045)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if t9 == 1 {
		dB = b + 5776
		goto aA
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ub
	Fn489(m, b+8128, b+2384)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dB = b + 8128
aA:
	y = *(*float64)(unsafe.Add(a, uint32(dB)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	dD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_s(dD | 2)
	f7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = f7
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f7
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ue
	Fn529(m, b+8144, b+2368, 82800, b+2352, 1131168, 1)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ug
	if e != 72 {
		goto aD
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ln = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z6))+12))
	if ln == 0 {
		goto aE
	}
	uh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = uk
	Fn1867(m, b+8144, b+2272, 68168, 1131240)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bN
	f8 = 4680655084302893056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = f8
	f9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bN
	ul = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	um = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = um
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ul
	Fn1159(m, b+8144, b+2256, b+2240, b+2224)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uo
aF:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uv
aG:
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uF
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hY
	if aU == 0 {
		goto aH
	}
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = uH
	Fn1867(m, b+8144, b+2176, 82800, 1131312)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gf
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uI
	if gf == 1 {
		dH = b + 5952
		goto aI
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = uK
	Fn489(m, b+8144, b+2160)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	dH = b + 8144
aI:
	z = *(*float64)(unsafe.Add(a, uint32(dH)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	dJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(int32(uint32(dJ^-1)>>8) & 1)
aH:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bP
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uL
	if 1 < uint64(bP+-1) {
		goto aL
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	iv = float64(0)
	if base.F64_gt(iu, iv)|base.F64_lt(iu, iv) == 1 {
		goto D
	}
e:
	if e != 72 {
		goto aM
	}
	z8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z8))+12))
	if lO == 0 {
		goto aN
	}
	vn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = vq
	Fn1867(m, b+8144, b+1824, 68168, 1131528)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bT
	gs = 4680976691454017536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = gs
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bT
	vr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = vr
	Fn1159(m, b+8144, b+1808, b+1792, b+1776)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vu
aO:
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vB
	as = b + 5936
E:
	vK = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vL
	gz = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = gz
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gA
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = vN
	Fn1172(m, b+6016, b+1728, b+1712)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if e != 72 {
		goto aP
	}
	z9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z9))+12))
	if lY == 0 {
		goto aQ
	}
	vO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = vR
	Fn1867(m, b+8144, b+1344, 68168, 1131600)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gB
	vS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = vT
	Fn1867(m, b+8144, b+1328, 84208, 1131672)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gE
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vX
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = vW
	Fn1159(m, b+8144, b+1312, b+1296, b+1280)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = vZ
aR:
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wc
	Aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	mg = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Aa))+12))
	if mg == 0 {
		goto aS
	}
	wd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = we
	wf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = wg
	Fn1867(m, b+8144, b+1200, 68168, 1131816)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bV
	wh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = wk
	Fn1159(m, b+8144, b+1184, b+1168, b+1152)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wm
aT:
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wv
	Ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	mr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ab))+12))
	if mr == 0 {
		goto aU
	}
	ww = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = wz
	Fn1867(m, b+8144, b+1088, 68168, 1131888)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bX
	gT = 4680634743337779200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gT
	gU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	wA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wB
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wA
	Fn1159(m, b+8144, b+1072, b+1056, b+1040)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wD
aV:
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wK
	Ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	my = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ac))+12))
	if my == 0 {
		goto aW
	}
	wL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = wO
	Fn1867(m, b+8144, b+992, 68168, 1131960)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gW
	wP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wQ
	Fn1867(m, b+8144, b+976, 85192, 1132032)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gZ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = wT
	Fn1159(m, b+8144, b+960, b+944, b+928)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wW
aX:
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w9
	Ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	mL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ad))+12))
	if mL == 0 {
		goto aY
	}
	xa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = xd
	Fn1867(m, b+8144, b+848, 68168, 1132176)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	xe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = xh
	Fn1159(m, b+8144, b+832, b+816, b+800)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = xj
aZ:
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xs
a0:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 1 < uint64(ho+-1) {
		goto a1
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	iB = float64(0)
	if base.F64_gt(iA, iB)|base.F64_lt(iA, iB) == 1 {
		goto F
	}
G:
	if e != 72 {
		goto a2
	}
	Af = *(*float64)(unsafe.Add(a, uint32(l3)))
	nn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Af))+12))
	if nn == 0 {
		goto a3
	}
	yU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yX
	Fn1867(m, b+8144, b+464, 68168, 1134192)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = b4
	hw = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = hw
	hx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	yY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = yZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = yY
	Fn1159(m, b+8144, b+448, b+432, b+416)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = y1
a4:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = y8
a5:
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zi
a6:
	nw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nw != 72 {
		goto a7
	}
	Ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	nx = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ag))+12))
	if nx == 0 {
		goto a8
	}
	zj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zm
	Fn1867(m, b+8144, b+304, 68168, 1134264)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b6
	hD = 4680586364826157056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = hD
	hE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	zn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	zo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = zo
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = zn
	Fn1159(m, b+8144, b+288, b+272, b+256)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = zq
a9:
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zx
ba:
	zG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = zL
	Fn310(m, b+8144, b+208, b+192)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zM
	if 1 < uint64(b8+-1) {
		goto bb
	}
	iE = *(*float64)(unsafe.Add(a, uint32(l0)))
	iF = float64(0)
	if base.F64_gt(iE, iF)|base.F64_lt(iE, iF) == 1 {
		goto H
	}
f:
	m.G0 = b + 10192
	return
a:
	return
Y:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = nT
	Fn1167(m, b+8144, b+4688)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = nV
	goto Z
y:
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = n6
	if I != 72 {
		goto bc
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto I
	}
	k = base.I32_trunc_sat_f64_u(n)
bd:
	if 2147483646 < uint32(k) {
		goto J
	}
	if base.F64_ne(n, base.F64_convert_i32_u(k)) != 0 {
		goto J
	}
	iW = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(iW) <= uint32(k) {
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(iX) <= uint32(k) {
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+iY+k<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = l
h:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eF
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = on
	if base.I32_wrap_i64(eF) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(cy)
	eG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eG
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oo
	Fn1040(m, b+5920, b+64, k)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
bf:
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oq
i:
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l4)))
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ow
	Fn355(m, b+8144, l1, b+48, b+32, b+16, b)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oA
	zU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	hK = base.F64_add(zU, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hK
	n = hK
	goto X
aa:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = n0
	iU = Fn1862(m, b+4672, b+4656)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU != -1 {
		goto ab
	}
	goto y
g:
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = eE
	goto h
bc:
	if I&-129 != 67 {
		goto bg
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oe
	Fn584(m, b+8144, b+128, b+112)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = og
	goto i
I:
	if base.F64_gt(n, float64(0)) != 0 {
		goto bh
	}
	cz = 0
bi:
	k = cz
	goto bd
bh:
	cz = -1
	goto bi
J:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oa
	Fn1160(m, b+5936, b+96, b+80)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto i
be:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
bg:
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ok
	Fn1160(m, b+8144, b+160, b+144)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = om
	goto i
ad:
	Fn1758(m, 42, 67216)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	zV = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(zV))
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = eK
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = eM
	eN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = eN
	eO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eO
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = oG
	Fn610(m, b+8144, b+4640, b+4624, b+4608)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	zW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	cB = base.I32_trunc_sat_f64_u(zW)
	if cB != 0 {
		goto bj
	}
	hL = float64(0)
bk:
	*(*float64)(unsafe.Add(a, uint32(l0))) = hL
	if cB == 0 {
		goto ah
	}
	goto ag
bj:
	hL = float64(1)
	goto bk
bl:
	Fn1758(m, 42, 67216)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn1758(m, 42, 67216)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn1758(m, 42, 67216)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn1758(m, 42, 67216)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn1758(m, 42, 67216)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn1758(m, 42, 67216)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1758(m, 42, 67216)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn1758(m, 42, 67216)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = oT
	Fn1867(m, b+8144, b+4496, 83048, 1127496)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eP
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oU
	if base.I32_wrap_i64(eP) != 1 {
		goto br
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = oW
bs:
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = oZ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 1
	zX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_add(zX, float64(-1))
	if base.I32_wrap_i64(eQ) == 0 {
		goto bq
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = o3
	Fn529(m, b+8144, b+4464, 83048, b+4448, 1127568, 1)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 2
	hQ = float64(0)
	zY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.F64_eq(zY, hQ) != 0 {
		goto bt
	}
	hR = hQ
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = hR
	goto c
ai:
	if bq == 0 {
		goto c
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = oR
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if br != 1 {
		goto bv
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	hP = float64(0)
	J = base.F64_gt(hO, hP) | base.F64_lt(hO, hP)
j:
	if J == 0 {
		goto c
	}
	goto z
bv:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if br&-129 == 67 {
		i9 = 0
		ja = *(*int32)(unsafe.Add(a, _consts[4]))
		jb = *(*int32)(unsafe.Add(a, uint32(ja+base.I32_trunc_sat_f64_u(ca))))
		J = base.B2i32(jb != i9)
		goto j
	}
	if br == 4 {
		J = base.F64_ne(ca, float64(0))
		goto j
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ca) != 0)
	goto j
br:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = oY
	Fn477(m, b+8144, b+4480)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto bs
bt:
	hR = float64(1)
	goto bu
A:
	if 33030144 <= uint32(b+8144) {
		goto K
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ji-(b+8144)) < 131073 {
		goto K
	}
	Fn390(m, b+8144)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
K:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = pa
	Fn1867(m, b+8128, b+4416, 4208, 1110720)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = pc
	Fn1867(m, b+8112, b+4400, 83104, 1110792)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = pi
	Fn58(m, b+8096, l1, b+4384, b+4368, b+4352)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto d
aj:
	if bs == 0 {
		goto d
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = o8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	if bt != 1 {
		goto bw
	}
	hU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	hV = float64(0)
	K = base.F64_gt(hU, hV) | base.F64_lt(hU, hV)
k:
	if K == 0 {
		goto d
	}
	goto A
bw:
	cb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	if bt&-129 == 67 {
		jf = 0
		jg = *(*int32)(unsafe.Add(a, _consts[4]))
		jh = *(*int32)(unsafe.Add(a, uint32(jg+base.I32_trunc_sat_f64_u(cb))))
		K = base.B2i32(jh != jf)
		goto k
	}
	if bt == 4 {
		K = base.F64_ne(cb, float64(0))
		goto k
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(cb) != 0)
	goto k
al:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		cD = 0
		goto bx
	}
	hW = float64(4.294967296e+09)
	cc = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), hW)), o)
	if base.F64_lt(cc, float64(0)) != 0 {
		goto by
	}
	hX = cc
bz:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hX))
bx:
	cE = cD
	goto am
by:
	hX = base.F64_add(cc, hW)
	goto bz
ao:
	qC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = qF
	Fn1867(m, b+5888, b+4112, 68168, 1268472)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = qJ
	Fn1867(m, b+5856, b+4096, 84352, 1268544)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qN = *(*int64)(unsafe.Add(a, uint32(l3)))
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qM
	Fn1159(m, b+8144, b+4080, b+4064, b+4048)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qV
	Fn1867(m, b+8144, b+4032, 68168, 1268616)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bw
	ff = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bw
	qW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = qW
	Fn1159(m, b+8144, b+4016, b+4000, b+3984)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qZ
	goto at
ap:
	qa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qb
	Fn1867(m, b+8144, b+3888, 84352, 1130016)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qd
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	cH = 72
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[6]))))
	aV = cG * 12
	L = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	jE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	if uint32(jE) <= uint32(L) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7]))) = L + cI
	jF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(jF+int32(uint32(L)>>4)))) = uint8(cH)
	B = L
bB:
	N = c + B
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = qf
	cJ = b + 3872
	f = *(*float64)(unsafe.Add(a, uint32(cJ)))
	e5 = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	e6 = e5 + -1
	if 3 < uint64(e6) {
		goto l
	}
	switch base.I32_wrap_i64(e6) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bC
	}
	e7 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(e7) {
		goto bD
	}
	e8 = e7
bE:
	aP = e8
L:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[4]))
	cN = jK + B
	*(*int32)(unsafe.Add(a, uint32(cN))) = 1
	if aP == 0 {
		goto bF
	}
	fa = aP
bG:
	*(*int64)(unsafe.Add(a, uint32(cN+jJ)+16)) = fa
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	fb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(B)
	qg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qh = *(*int64)(unsafe.Add(a, uint32(l3)))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = qg
	Fn804(m, b+8144, b+3856, b+3840)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qk
	goto aq
bA:
	jG = Fn1760(m, cI, cH)
	a = m.M
	B = jG
	goto bB
l:
	aP = e5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto L
bC:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
bH:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bI:
	aP = base.I64_extend_i32_u(cM) | -2212217395085312
	goto L
bD:
	e8 = 9221120237041090560
	goto bE
M:
	jH = 0
	cK = Fn1738(m, jH, 4)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = cK + jI
	e9 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(f, float64(0))
	if uint64(e9) < 4294967296 {
		goto bJ
	}
	cL = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cL
	cM = cK
	goto bI
bJ:
	cL = 1
	goto bK
bF:
	fa = -2243003720663040
	goto bG
ar:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	cP = 72
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<1)+uint32(_consts[6]))))
	aX = cO * 12
	O = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7])))
	jP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[8])))
	if uint32(jP) <= uint32(O) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7]))) = O + cQ
	jQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(O)>>4)))) = uint8(cP)
	P = O
bM:
	Q = c + P
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = -536561674272240
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	fe = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = fe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_convert_i32_u(P)
	qv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qw = *(*int64)(unsafe.Add(a, uint32(l3)))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = qw
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = qv
	Fn804(m, b+8144, b+3760, b+3744)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qz
	goto as
bL:
	jR = Fn1760(m, cQ, cP)
	a = m.M
	P = jR
	goto bM
B:
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = q3
	Fn1867(m, b+8144, b+3712, 82800, 1130160)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fi
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = q4
	if fi == 1 {
		cR = b + 6032
		goto bN
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = q6
	Fn489(m, b+8144, b+3696)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	cR = b + 8144
bN:
	p = *(*float64)(unsafe.Add(a, uint32(cR)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bO
	}
	cT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	cU = int32(uint32(cT) >> 2)
	cV = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u((cU ^ -1) & cV)
	if cU&cV != 0 {
		goto bQ
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if j3 == 0 {
		goto bp
	}
	fj = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = fj
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = fk
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fk
	Fn807(m, b+8144, b+3680, b+3664, 2012170045)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fl
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = q9
	if fl == 1 {
		cW = b + 5920
		goto bR
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = rb
	Fn489(m, b+8128, b+3648)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cW = b + 8128
bR:
	q = *(*float64)(unsafe.Add(a, uint32(cW)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	cY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_s(cY | 4)
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fm
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fm
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = re
	Fn529(m, b+8144, b+3632, 82800, b+3616, 1130232, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rg
	if e != 72 {
		goto bU
	}
	z1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z1))+12))
	if j7 == 0 {
		goto bV
	}
	rh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rk
	Fn1867(m, b+8144, b+3536, 68168, 1130304)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bz
	fn = 4680640790651731968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = fn
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bz
	rl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = rl
	Fn1159(m, b+8144, b+3520, b+3504, b+3488)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ro
bW:
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rv
bX:
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = rD
bQ:
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = rF
	Fn1867(m, b+8144, b+3440, 82800, 1130376)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fs
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rG
	if fs == 1 {
		c2 = b + 5968
		goto bY
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = rI
	Fn489(m, b+8144, b+3424)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	c2 = b + 8144
bY:
	r = *(*float64)(unsafe.Add(a, uint32(c2)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bZ
	}
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	a0 = 1
	c5 = int32(uint32(c4) >> (uint(a0) % 32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u((c5 ^ -1) & a0)
	if c5&a0 != 0 {
		goto b1
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if ki == 0 {
		goto bo
	}
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ft
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = rK
	fu = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ft
	Fn807(m, b+5872, b+3408, b+3392, 2012170045)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if rL == 1 {
		c6 = b + 5872
		goto b2
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = rN
	Fn489(m, b+8128, b+3376)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	c6 = b + 8128
b2:
	s = *(*float64)(unsafe.Add(a, uint32(c6)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	c8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
b4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = base.F64_convert_i32_s(c8 | 2)
	fv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = fv
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fv
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = rQ
	Fn529(m, b+8144, b+3360, 82800, b+3344, 1130448, 1)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rS
	if e != 72 {
		goto b5
	}
	z2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	km = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z2))+12))
	if km == 0 {
		goto b6
	}
	rT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = rW
	Fn1867(m, b+8144, b+3264, 68168, 1130520)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bD
	fw = 4680655084302893056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = fw
	fx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bD
	rX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = rX
	Fn1159(m, b+8144, b+3248, b+3232, b+3216)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r0
b7:
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r7
b8:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = sh
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hY
	if aU == 0 {
		goto b9
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = sj
	Fn1867(m, b+8144, b+3168, 82800, 1130592)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fD
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sk
	if fD == 1 {
		dc = b + 5920
		goto ca
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = sm
	Fn489(m, b+8144, b+3152)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	dc = b + 8144
ca:
	t = *(*float64)(unsafe.Add(a, uint32(dc)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto cb
	}
	de = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(int32(uint32(de^-1)>>8) & 1)
b9:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bF
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sn
	if 1 < uint64(bF+-1) {
		goto cd
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ie = float64(0)
	if base.F64_gt(id, ie)|base.F64_lt(id, ie) == 1 {
		goto N
	}
m:
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = s0
	Fn1867(m, b+8144, b+2880, 82800, 1130808)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fO
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = s1
	if fO == 1 {
		dl = b + 5888
		goto ce
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = s3
	Fn489(m, b+8144, b+2864)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dl = b + 8144
ce:
	v = *(*float64)(unsafe.Add(a, uint32(dl)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	dn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
cg:
	if dn&8 != 0 {
		goto ch
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if kP == 0 {
		goto bm
	}
	fP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fP
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = s5
	fQ = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fP
	Fn807(m, b+5808, b+2688, b+2672, 2012170045)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if s6 == 1 {
		do = b + 5808
		goto ci
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = s8
	Fn489(m, b+8128, b+2656)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	do = b + 8128
ci:
	w = *(*float64)(unsafe.Add(a, uint32(do)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto cj
	}
	dq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
ck:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = base.F64_convert_i32_s(dq | 8)
	fR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = fR
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ta
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fR
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = tb
	Fn529(m, b+8144, b+2640, 82800, b+2624, 1130880, 1)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = td
	if e != 72 {
		goto cl
	}
	z4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z4))+12))
	if kT == 0 {
		goto cm
	}
	te = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = th
	Fn1867(m, b+8144, b+2544, 68168, 1130952)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bJ
	fS = 4680898626128445440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fS
	fT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bJ
	ti = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = tj
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ti
	Fn1159(m, b+8144, b+2528, b+2512, b+2496)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = tl
cn:
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ts
	C = b + 5840
n:
	t0 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = t1
	as = b + 5872
	goto E
au:
	if fh == 0 {
		goto C
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = q1
	aY = b + 3728
	by = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if by != 1 {
		goto co
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(aY)))
	h2 = float64(0)
	R = base.F64_gt(h1, h2) | base.F64_lt(h1, h2)
o:
	if R == 0 {
		goto C
	}
	goto B
co:
	cd = *(*float64)(unsafe.Add(a, uint32(aY)))
	if by&-129 == 67 {
		jY = 0
		jZ = *(*int32)(unsafe.Add(a, _consts[4]))
		j0 = *(*int32)(unsafe.Add(a, uint32(jZ+base.I32_trunc_sat_f64_u(cd))))
		R = base.B2i32(j0 != jY)
		goto o
	}
	if by == 4 {
		R = base.F64_ne(cd, float64(0))
		goto o
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(cd) != 0)
	goto o
bO:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		cS = 0
		goto cp
	}
	h3 = float64(4.294967296e+09)
	ce = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), h3)), p)
	if base.F64_lt(ce, float64(0)) != 0 {
		goto cq
	}
	h4 = ce
cr:
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h4))
cp:
	cT = cS
	goto bP
cq:
	h4 = base.F64_add(ce, h3)
	goto cr
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cX = 0
		goto cs
	}
	h5 = float64(4.294967296e+09)
	cf = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), h5)), q)
	if base.F64_lt(cf, float64(0)) != 0 {
		goto ct
	}
	h6 = cf
cu:
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h6))
cs:
	cY = cX
	goto bT
ct:
	h6 = base.F64_add(cf, h5)
	goto cu
bU:
	rw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = rz
	Fn1867(m, b+8144, b+3600, 68168, 1268688)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bC
	fq = 4680640790651731968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = fq
	fr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bB
	rA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = rA
	Fn1159(m, b+5952, b+3584, b+3568, b+3552)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto bX
bV:
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	c0 = 72
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[6]))))
	aZ = cZ * 12
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	ka = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[8])))
	if uint32(ka) <= uint32(S) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7]))) = S + c1
	kb = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(S)>>4)))) = uint8(c0)
	T = S
cw:
	U = c + T
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = -536561674268768
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	fp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = fp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_convert_i32_u(T)
	rp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	rq = *(*int64)(unsafe.Add(a, uint32(l3)))
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = rp
	Fn804(m, b+8144, b+3472, b+3456)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rt
	goto bW
cv:
	kc = Fn1760(m, c1, c0)
	a = m.M
	T = kc
	goto cw
bZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		c3 = 0
		goto cx
	}
	h7 = float64(4.294967296e+09)
	cg = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), h7)), r)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto cy
	}
	h8 = cg
cz:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h8))
cx:
	c4 = c3
	goto b0
cy:
	h8 = base.F64_add(cg, h7)
	goto cz
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		c7 = 0
		goto cA
	}
	h9 = float64(4.294967296e+09)
	ch = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), h9)), s)
	if base.F64_lt(ch, float64(0)) != 0 {
		goto cB
	}
	ia = ch
cC:
	c7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ia))
cA:
	c8 = c7
	goto b4
cB:
	ia = base.F64_add(ch, h9)
	goto cC
b5:
	r8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = sb
	Fn1867(m, b+5824, b+3328, 68168, 1268760)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fA
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = fB
	fC = 4680655084302893056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fz
	sc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sd
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = sc
	Fn1159(m, b+8144, b+3312, b+3296, b+3280)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sf
	goto b8
b6:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	da = 72
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c9<<1)+uint32(_consts[6]))))
	a1 = c9 * 12
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	kp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	if uint32(kp) <= uint32(V) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7]))) = V + db
	kq = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(kq+int32(uint32(V)>>4)))) = uint8(da)
	W = V
cE:
	X = c + W
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = -536561674268560
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	fy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = fy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(W)
	r1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = r1
	Fn804(m, b+8144, b+3200, b+3184)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r5
	goto b7
cD:
	kr = Fn1760(m, db, da)
	a = m.M
	W = kr
	goto cE
cb:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		dd = 0
		goto cF
	}
	ib = float64(4.294967296e+09)
	ci = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ib)), t)
	if base.F64_lt(ci, float64(0)) != 0 {
		goto cG
	}
	ic = ci
cH:
	dd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ic))
cF:
	de = dd
	goto cc
cG:
	ic = base.F64_add(ci, ib)
	goto cH
N:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if kA == 0 {
		goto bn
	}
	fE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = fE
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = sr
	fF = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fE
	Fn807(m, b+5840, b+3120, b+3104, 2012170045)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if ss == 1 {
		df = b + 5840
		goto cI
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = su
	Fn489(m, b+8128, b+3088)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	df = b + 8128
cI:
	u = *(*float64)(unsafe.Add(a, uint32(df)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto cJ
	}
	dh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = base.F64_convert_i32_s(dh | 256)
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = fG
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = fG
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = sx
	Fn529(m, b+8144, b+3072, 82800, b+3056, 1130664, 1)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = sz
	if e != 72 {
		goto cL
	}
	z3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z3))+12))
	if kE == 0 {
		goto cM
	}
	sA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = sD
	Fn1867(m, b+8144, b+2976, 68168, 1130736)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bH
	fH = 4680712808663351296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = fH
	fI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bH
	sE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sF
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sE
	Fn1159(m, b+8144, b+2960, b+2944, b+2928)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = sH
cN:
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sO
cO:
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sY
	goto m
cd:
	if bF == 0 {
		goto m
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = sp
	a2 = b + 3136
	bG = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if bG != 1 {
		goto cP
	}
	ig = *(*float64)(unsafe.Add(a, uint32(a2)))
	ih = float64(0)
	Y = base.F64_gt(ig, ih) | base.F64_lt(ig, ih)
p:
	if Y == 0 {
		goto m
	}
	goto N
cP:
	cj = *(*float64)(unsafe.Add(a, uint32(a2)))
	if bG&-129 == 67 {
		kx = 0
		ky = *(*int32)(unsafe.Add(a, _consts[4]))
		kz = *(*int32)(unsafe.Add(a, uint32(ky+base.I32_trunc_sat_f64_u(cj))))
		Y = base.B2i32(kz != kx)
		goto p
	}
	if bG == 4 {
		Y = base.F64_ne(cj, float64(0))
		goto p
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(cj) != 0)
	goto p
cJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		dg = 0
		goto cQ
	}
	ii = float64(4.294967296e+09)
	ck = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ii)), u)
	if base.F64_lt(ck, float64(0)) != 0 {
		goto cR
	}
	ij = ck
cS:
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ij))
cQ:
	dh = dg
	goto cK
cR:
	ij = base.F64_add(ck, ii)
	goto cS
cL:
	sP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = sS
	Fn1867(m, b+5792, b+3040, 68168, 1268832)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = fL
	fM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fM
	fN = 4680712808663351296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fK
	sT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = sT
	Fn1159(m, b+8144, b+3024, b+3008, b+2992)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sW
	goto cO
cM:
	di = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dj = 72
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[6]))))
	a3 = di * 12
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[7])))
	kH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	if uint32(kH) <= uint32(Z) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[7]))) = Z + dk
	kI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(kI+int32(uint32(Z)>>4)))) = uint8(dj)
	aa = Z
cU:
	ab = c + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = -536561674267720
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	fJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = base.F64_convert_i32_u(aa)
	sI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	sJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = sJ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = sI
	Fn804(m, b+8144, b+2912, b+2896)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = sM
	goto cN
cT:
	kJ = Fn1760(m, dk, dj)
	a = m.M
	aa = kJ
	goto cU
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		dm = 0
		goto cV
	}
	ik = float64(4.294967296e+09)
	cl = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), ik)), v)
	if base.F64_lt(cl, float64(0)) != 0 {
		goto cW
	}
	il = cl
cX:
	dm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(il))
cV:
	dn = dm
	goto cg
cW:
	il = base.F64_add(cl, ik)
	goto cX
ch:
	if e != 72 {
		goto cY
	}
	z5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	k2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z5))+12))
	if k2 == 0 {
		goto cZ
	}
	tD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = tG
	Fn1867(m, b+8144, b+2784, 68168, 1131024)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bL
	fX = 4680975591942389760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = fX
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bL
	tH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = tH
	Fn1159(m, b+8144, b+2768, b+2752, b+2736)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = tK
c0:
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = tR
	C = b + 5856
	goto n
cj:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		dp = 0
		goto c1
	}
	im = float64(4.294967296e+09)
	cm = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), im)), w)
	if base.F64_lt(cm, float64(0)) != 0 {
		goto c2
	}
	in = cm
c3:
	dp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(in))
c1:
	dq = dp
	goto ck
c2:
	in = base.F64_add(cm, im)
	goto c3
cl:
	tt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = tw
	Fn1867(m, b+5760, b+2608, 68168, 1268904)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	fV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = fV
	fW = 4680898626128445440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = fW
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = tA
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = tz
	Fn1159(m, b+8144, b+2592, b+2576, b+2560)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = tC
	C = b + 5840
	goto n
cm:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ds = 72
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[6]))))
	a4 = dr * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	kW = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[8])))
	if uint32(kW) <= uint32(ac) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7]))) = ac + dt
	kX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(kX+int32(uint32(ac)>>4)))) = uint8(ds)
	ad = ac
c5:
	ae = c + ad
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = -536561674265016
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	fU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = fU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = base.F64_convert_i32_u(ad)
	tm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tn = *(*int64)(unsafe.Add(a, uint32(l3)))
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = to
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tm
	Fn804(m, b+8144, b+2480, b+2464)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = tq
	goto cn
c4:
	kY = Fn1760(m, dt, ds)
	a = m.M
	ad = kY
	goto c5
cY:
	tS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = tV
	Fn1867(m, b+8144, b+2848, 68168, 1268976)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = f1
	f2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = f2
	f3 = 4680975591942389760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f0
	tW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = tW
	Fn1159(m, b+8144, b+2832, b+2816, b+2800)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = tZ
	C = b + 5856
	goto n
cZ:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dv = 72
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1)+uint32(_consts[6]))))
	a5 = du * 12
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	if uint32(k5) <= uint32(af) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7]))) = af + dw
	k6 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(k6+int32(uint32(af)>>4)))) = uint8(dv)
	ag = af
c7:
	ah = c + ag
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = -536561674263896
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	fZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(ag)
	tL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	tM = *(*int64)(unsafe.Add(a, uint32(l3)))
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = tN
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = tL
	Fn804(m, b+8144, b+2720, b+2704)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = tP
	goto c0
c6:
	k7 = Fn1760(m, dw, dv)
	a = m.M
	ag = k7
	goto c7
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		dy = 0
		goto c8
	}
	io = float64(4.294967296e+09)
	cn = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), io)), x)
	if base.F64_lt(cn, float64(0)) != 0 {
		goto c9
	}
	ip = cn
da:
	dy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ip))
c8:
	dz = dy
	goto ax
c9:
	ip = base.F64_add(cn, io)
	goto da
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		dC = 0
		goto db
	}
	iq = float64(4.294967296e+09)
	co = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), iq)), y)
	if base.F64_lt(co, float64(0)) != 0 {
		goto dc
	}
	ir = co
dd:
	dC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ir))
db:
	dD = dC
	goto aC
dc:
	ir = base.F64_add(co, iq)
	goto dd
aD:
	uw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = uz
	Fn1867(m, b+8144, b+2336, 68168, 1269048)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gc
	gd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = gd
	ge = 4680655084302893056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gb
	uA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	uB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = uA
	Fn1159(m, b+8144, b+2320, b+2304, b+2288)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uD
	goto aG
aE:
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dF = 72
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[6]))))
	a7 = dE * 12
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	lq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8])))
	if uint32(lq) <= uint32(ai) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7]))) = ai + dG
	lr = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(lr+int32(uint32(ai)>>4)))) = uint8(dF)
	aj = ai
df:
	ak = c + aj
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = -536561674268560
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	ga = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ga
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_u(aj)
	up = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	uq = *(*int64)(unsafe.Add(a, uint32(l3)))
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = uq
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = up
	Fn804(m, b+8144, b+2208, b+2192)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ut
	goto aF
de:
	ls = Fn1760(m, dG, dF)
	a = m.M
	aj = ls
	goto df
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		dI = 0
		goto dg
	}
	is = float64(4.294967296e+09)
	cp = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), is)), z)
	if base.F64_lt(cp, float64(0)) != 0 {
		goto dh
	}
	it = cp
di:
	dI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(it))
dg:
	dJ = dI
	goto aK
dh:
	it = base.F64_add(cp, is)
	goto di
D:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if lB == 0 {
		goto bl
	}
	gg = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = gg
	gh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = gh
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = uP
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gh
	Fn807(m, b+8144, b+2128, b+2112, 2012170045)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gi
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = uQ
	if gi == 1 {
		dK = b + 5776
		goto dj
	}
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = uS
	Fn489(m, b+8128, b+2096)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	dK = b + 8128
dj:
	A = *(*float64)(unsafe.Add(a, uint32(dK)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto dk
	}
	dM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
dl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = base.F64_convert_i32_s(dM | 256)
	gj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gj
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = uU
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gj
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = uV
	Fn529(m, b+8144, b+2080, 82800, b+2064, 1131384, 1)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = uX
	if e != 72 {
		goto dm
	}
	z7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(z7))+12))
	if lF == 0 {
		goto dn
	}
	uY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = u1
	Fn1867(m, b+8144, b+1984, 68168, 1131456)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bR
	gk = 4680712808663351296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = gk
	gl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bR
	u2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = u2
	Fn1159(m, b+8144, b+1968, b+1952, b+1936)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = u5
do:
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vc
dp:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = vm
	goto e
aL:
	if bP == 0 {
		goto e
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = uN
	a8 = b + 2144
	bQ = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if bQ != 1 {
		goto dq
	}
	iw = *(*float64)(unsafe.Add(a, uint32(a8)))
	ix = float64(0)
	al = base.F64_gt(iw, ix) | base.F64_lt(iw, ix)
q:
	if al == 0 {
		goto e
	}
	goto D
dq:
	cq = *(*float64)(unsafe.Add(a, uint32(a8)))
	if bQ&-129 == 67 {
		ly = 0
		lz = *(*int32)(unsafe.Add(a, _consts[4]))
		lA = *(*int32)(unsafe.Add(a, uint32(lz+base.I32_trunc_sat_f64_u(cq))))
		al = base.B2i32(lA != ly)
		goto q
	}
	if bQ == 4 {
		al = base.F64_ne(cq, float64(0))
		goto q
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(cq) != 0)
	goto q
dk:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		dL = 0
		goto dr
	}
	iy = float64(4.294967296e+09)
	cr = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), iy)), A)
	if base.F64_lt(cr, float64(0)) != 0 {
		goto ds
	}
	iz = cr
dt:
	dL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(iz))
dr:
	dM = dL
	goto dl
ds:
	iz = base.F64_add(cr, iy)
	goto dt
dm:
	vd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = vg
	Fn1867(m, b+8144, b+2048, 68168, 1269120)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gp
	gq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gq
	gr = 4680712808663351296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gn
	vh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = vh
	Fn1159(m, b+8144, b+2032, b+2016, b+2000)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vk
	goto dp
dn:
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dO = 72
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[6]))))
	a9 = dN * 12
	am = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	lI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	if uint32(lI) <= uint32(am) {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7]))) = am + dP
	lJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(lJ+int32(uint32(am)>>4)))) = uint8(dO)
	an = am
dv:
	ao = c + an
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = -536561674267720
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	gm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = gm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = base.F64_convert_i32_u(an)
	u6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = u6
	Fn804(m, b+8144, b+1920, b+1904)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = va
	goto do
du:
	lK = Fn1760(m, dP, dO)
	a = m.M
	an = lK
	goto dv
aM:
	vC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = vF
	Fn1867(m, b+8144, b+1888, 68168, 1269192)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gw
	gx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = gx
	gy = 4680976691454017536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gv
	vG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = vH
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = vG
	Fn1159(m, b+8144, b+1872, b+1856, b+1840)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vJ
	as = b + 5936
	goto E
aN:
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dR = 72
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dQ<<1)+uint32(_consts[6]))))
	ba = dQ * 12
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	lR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	if uint32(lR) <= uint32(ap) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7]))) = ap + dS
	lS = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(lS+int32(uint32(ap)>>4)))) = uint8(dR)
	aq = ap
dx:
	ar = c + aq
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = -536561674263880
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq + 16
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	gu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = gu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = base.F64_convert_i32_u(aq)
	vv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	vw = *(*int64)(unsafe.Add(a, uint32(l3)))
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = vw
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = vv
	Fn804(m, b+8144, b+1760, b+1744)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = vz
	goto aO
dw:
	lT = Fn1760(m, dS, dR)
	a = m.M
	aq = lT
	goto dx
aP:
	xt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xw
	Fn1867(m, b+8144, b+1696, 68168, 1269264)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = xA
	Fn1867(m, b+5744, b+1680, 84208, 1269336)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	xE = *(*int64)(unsafe.Add(a, uint32(l3)))
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xG
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = xE
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = xD
	Fn1159(m, b+8144, b+1664, b+1648, b+1632)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = xM
	Fn1867(m, b+8144, b+1616, 68168, 1269408)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = he
	xN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	xO = *(*int64)(unsafe.Add(a, uint32(l3)))
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = xO
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = xN
	Fn1159(m, b+8144, b+1600, b+1584, b+1568)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = xW
	Fn1867(m, b+8144, b+1552, 68168, 1269480)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hh
	hi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = hi
	hj = 4680634743337779200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hg
	xX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	xY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = xY
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = xX
	Fn1159(m, b+8144, b+1536, b+1520, b+1504)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = x4
	Fn1867(m, b+8144, b+1488, 68168, 1269552)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = x8
	Fn1867(m, b+8144, b+1472, 85192, 1269624)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hl
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = yb
	Fn1159(m, b+8144, b+1456, b+1440, b+1424)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = yi
	Fn1867(m, b+8144, b+1408, 68168, 1269696)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hm
	yj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yk = *(*int64)(unsafe.Add(a, uint32(l3)))
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = yk
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = yj
	Fn1159(m, b+8144, b+1392, b+1376, b+1360)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yo
	goto a0
aQ:
	v0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v1
	Fn1867(m, b+8144, b+1264, 84208, 1131744)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = v3
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dU = 72
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<1)+uint32(_consts[6]))))
	bb = dT * 12
	at = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(l8) <= uint32(at) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = at + dV
	l9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(at)>>4)))) = uint8(dU)
	D = at
dz:
	au = c + D
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = v5
	dW = b + 1248
	g = *(*float64)(unsafe.Add(a, uint32(dW)))
	gF = *(*int64)(unsafe.Add(a, uint32(dW)+8))
	gG = gF + -1
	if 3 < uint64(gG) {
		goto r
	}
	switch base.I32_wrap_i64(gG) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto dA
	}
	gH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(gH) {
		goto dB
	}
	gI = gH
dC:
	aQ = gI
O:
	md = 0
	me = *(*int32)(unsafe.Add(a, _consts[4]))
	d0 = me + D
	*(*int32)(unsafe.Add(a, uint32(d0))) = 1
	if aQ == 0 {
		goto dD
	}
	gK = aQ
dE:
	*(*int64)(unsafe.Add(a, uint32(d0+md)+16)) = gK
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = gL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = base.F64_convert_i32_u(D)
	v6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v6
	Fn804(m, b+8144, b+1232, b+1216)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wa
	goto aR
dy:
	ma = Fn1760(m, dV, dU)
	a = m.M
	D = ma
	goto dz
r:
	aQ = gF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto O
dA:
	if base.F64_ge(g, float64(0)) == 0 {
		goto dF
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto r
	}
dF:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	dZ = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
dG:
	aQ = base.I64_extend_i32_u(dZ) | -2212217395085312
	goto O
dB:
	gI = 9221120237041090560
	goto dC
P:
	mb = 0
	dX = Fn1738(m, mb, 4)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, _consts[4]))
	bc = dX + mc
	gJ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(g, float64(0))
	if uint64(gJ) < 4294967296 {
		goto dH
	}
	dY = 2
dI:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dY
	dZ = dX
	goto dG
dH:
	dY = 1
	goto dI
dD:
	gK = -2243003720663040
	goto dE
aS:
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	d2 = 72
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1)+uint32(_consts[6]))))
	bd = d1 * 12
	av = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	mj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	if uint32(mj) <= uint32(av) {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7]))) = av + d3
	mk = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(av)>>4)))) = uint8(d2)
	E = av
dK:
	aw = c + E
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = wo
	d4 = b + 1136
	h = *(*float64)(unsafe.Add(a, uint32(d4)))
	gM = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	gN = gM + -1
	if 3 < uint64(gN) {
		goto s
	}
	switch base.I32_wrap_i64(gN) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto dL
	}
	gO = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(gO) {
		goto dM
	}
	gP = gO
dN:
	aR = gP
Q:
	mo = 0
	mp = *(*int32)(unsafe.Add(a, _consts[4]))
	d8 = mp + E
	*(*int32)(unsafe.Add(a, uint32(d8))) = 1
	if aR == 0 {
		goto dO
	}
	gR = aR
dP:
	*(*int64)(unsafe.Add(a, uint32(d8+mo)+16)) = gR
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	gS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = gS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = base.F64_convert_i32_u(E)
	wp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wq = *(*int64)(unsafe.Add(a, uint32(l3)))
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = wr
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wp
	Fn804(m, b+8144, b+1120, b+1104)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wt
	goto aT
dJ:
	ml = Fn1760(m, d3, d2)
	a = m.M
	E = ml
	goto dK
s:
	aR = gM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto Q
dL:
	if base.F64_ge(h, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto s
	}
dQ:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	d7 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
dR:
	aR = base.I64_extend_i32_u(d7) | -2212217395085312
	goto Q
dM:
	gP = 9221120237041090560
	goto dN
R:
	mm = 0
	d5 = Fn1738(m, mm, 4)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, _consts[4]))
	be = d5 + mn
	gQ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(be))) = base.F64_lt(h, float64(0))
	if uint64(gQ) < 4294967296 {
		goto dS
	}
	d6 = 2
dT:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = d6
	d7 = d5
	goto dR
dS:
	d6 = 1
	goto dT
dO:
	gR = -2243003720663040
	goto dP
aU:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ea = 72
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[6]))))
	bf = d9 * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	mu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	if uint32(mu) <= uint32(ax) {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7]))) = ax + eb
	mv = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(mv+int32(uint32(ax)>>4)))) = uint8(ea)
	ay = ax
dV:
	az = c + ay
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = -536561674268856
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = gV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = base.F64_convert_i32_u(ay)
	wE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wF = *(*int64)(unsafe.Add(a, uint32(l3)))
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = wG
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = wF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = wE
	Fn804(m, b+8144, b+1024, b+1008)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = wI
	goto aV
dU:
	mw = Fn1760(m, eb, ea)
	a = m.M
	ay = mw
	goto dV
aW:
	wX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = wY
	Fn1867(m, b+8144, b+912, 85192, 1132104)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = w0
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ed = 72
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<1)+uint32(_consts[6]))))
	bg = ec * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	mD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	if uint32(mD) <= uint32(aA) {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7]))) = aA + ee
	mE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(mE+int32(uint32(aA)>>4)))) = uint8(ed)
	F = aA
dX:
	aB = c + F
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w2
	ef = b + 896
	i = *(*float64)(unsafe.Add(a, uint32(ef)))
	g0 = *(*int64)(unsafe.Add(a, uint32(ef)+8))
	g1 = g0 + -1
	if 3 < uint64(g1) {
		goto t
	}
	switch base.I32_wrap_i64(g1) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto dY
	}
	g2 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(g2) {
		goto dZ
	}
	g3 = g2
d0:
	aS = g3
S:
	mI = 0
	mJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ej = mJ + F
	*(*int32)(unsafe.Add(a, uint32(ej))) = 1
	if aS == 0 {
		goto d1
	}
	g5 = aS
d2:
	*(*int64)(unsafe.Add(a, uint32(ej+mI)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	g6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = g6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = base.F64_convert_i32_u(F)
	w3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w5
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w3
	Fn804(m, b+8144, b+880, b+864)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w7
	goto aX
dW:
	mF = Fn1760(m, ee, ed)
	a = m.M
	F = mF
	goto dX
t:
	aS = g0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto S
dY:
	if base.F64_ge(i, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto t
	}
d3:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	ei = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
d4:
	aS = base.I64_extend_i32_u(ei) | -2212217395085312
	goto S
dZ:
	g3 = 9221120237041090560
	goto d0
T:
	mG = 0
	eg = Fn1738(m, mG, 4)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = eg + mH
	g4 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(bh))) = base.F64_lt(i, float64(0))
	if uint64(g4) < 4294967296 {
		goto d5
	}
	eh = 2
d6:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eh
	ei = eg
	goto d4
d5:
	eh = 1
	goto d6
d1:
	g5 = -2243003720663040
	goto d2
aY:
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	el = 72
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<1)+uint32(_consts[6]))))
	bi = ek * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[7])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[8])))
	if uint32(mO) <= uint32(aC) {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[7]))) = aC + em
	mP = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(mP+int32(uint32(aC)>>4)))) = uint8(el)
	G = aC
d8:
	aD = c + G
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = xl
	en = b + 784
	j = *(*float64)(unsafe.Add(a, uint32(en)))
	g7 = *(*int64)(unsafe.Add(a, uint32(en)+8))
	g8 = g7 + -1
	if 3 < uint64(g8) {
		goto u
	}
	switch base.I32_wrap_i64(g8) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto d9
	}
	g9 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(g9) {
		goto ea
	}
	ha = g9
eb:
	aT = ha
U:
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[4]))
	er = mU + G
	*(*int32)(unsafe.Add(a, uint32(er))) = 1
	if aT == 0 {
		goto ec
	}
	hc = aT
ed:
	*(*int64)(unsafe.Add(a, uint32(er+mT)+16)) = hc
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	hd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = hd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = base.F64_convert_i32_u(G)
	xm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	xn = *(*int64)(unsafe.Add(a, uint32(l3)))
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = xo
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = xm
	Fn804(m, b+8144, b+768, b+752)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = xq
	goto aZ
d7:
	mQ = Fn1760(m, em, el)
	a = m.M
	G = mQ
	goto d8
u:
	aT = g7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto U
d9:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ee
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto u
	}
ee:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	eq = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
ef:
	aT = base.I64_extend_i32_u(eq) | -2212217395085312
	goto U
ea:
	ha = 9221120237041090560
	goto eb
V:
	mR = 0
	eo = Fn1738(m, mR, 4)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, _consts[4]))
	bj = eo + mS
	hb = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(j, float64(0))
	if uint64(hb) < 4294967296 {
		goto eg
	}
	ep = 2
eh:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ep
	eq = eo
	goto ef
eg:
	ep = 1
	goto eh
ec:
	hc = -2243003720663040
	goto ed
F:
	if e != 72 {
		goto ei
	}
	Ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	nb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ae))+12))
	if nb == 0 {
		goto ej
	}
	yr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = yu
	Fn1867(m, b+8144, b+656, 68168, 1132248)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = b2
	hp = 4680977790965645312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = hp
	hq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b2
	yv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = yw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = yv
	Fn1159(m, b+8144, b+640, b+624, b+608)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = yy
ek:
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = yF
el:
	yO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = yR
	Fn313(m, b+8144, l1, b+560, b+544)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yT
	goto a6
a1:
	if ho == 0 {
		goto G
	}
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = yq
	bk = b + 736
	b1 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	if b1 != 1 {
		goto em
	}
	iC = *(*float64)(unsafe.Add(a, uint32(bk)))
	iD = float64(0)
	aE = base.F64_gt(iC, iD) | base.F64_lt(iC, iD)
v:
	if aE == 0 {
		goto G
	}
	goto F
em:
	cs = *(*float64)(unsafe.Add(a, uint32(bk)))
	if b1&-129 == 67 {
		m8 = 0
		m9 = *(*int32)(unsafe.Add(a, _consts[4]))
		na = *(*int32)(unsafe.Add(a, uint32(m9+base.I32_trunc_sat_f64_u(cs))))
		aE = base.B2i32(na != m8)
		goto v
	}
	if b1 == 4 {
		aE = base.F64_ne(cs, float64(0))
		goto v
	}
	aE = base.B2i32(base.I32_trunc_sat_f64_u(cs) != 0)
	goto v
ei:
	yG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = yJ
	Fn1867(m, b+8144, b+720, 68168, 1269768)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ht
	hu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = hu
	hv = 4680977790965645312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hs
	yK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = yK
	Fn1159(m, b+8144, b+704, b+688, b+672)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = yN
	goto el
ej:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	et = 72
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(es<<1)+uint32(_consts[6]))))
	bl = es * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	ne = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	if uint32(ne) <= uint32(aF) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7]))) = aF + eu
	nf = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(nf+int32(uint32(aF)>>4)))) = uint8(et)
	aG = aF
eo:
	aH = c + aG
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = -536561674263864
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG + 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	hr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = hr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = base.F64_convert_i32_u(aG)
	yz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	yA = *(*int64)(unsafe.Add(a, uint32(l3)))
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = yB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = yz
	Fn804(m, b+8144, b+592, b+576)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = yD
	goto ek
en:
	ng = Fn1760(m, eu, et)
	a = m.M
	aG = ng
	goto eo
a2:
	y9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = y9
	za = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = zc
	Fn1867(m, b+8144, b+528, 68168, 1270920)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hA
	hB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = hB
	hC = 4680353268361068544
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hz
	zd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ze = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ze
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = zd
	Fn1159(m, b+8144, b+512, b+496, b+480)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = zg
	goto a5
a3:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ew = 72
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ev<<1)+uint32(_consts[6]))))
	bm = ev * 12
	aI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	nq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[8])))
	if uint32(nq) <= uint32(aI) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7]))) = aI + ex
	nr = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(nr+int32(uint32(aI)>>4)))) = uint8(ew)
	aJ = aI
eq:
	aK = c + aJ
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ + 16
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	hy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = hy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_convert_i32_u(aJ)
	y2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y2
	Fn804(m, b+8144, b+400, b+384)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = y6
	goto a4
ep:
	ns = Fn1760(m, ex, ew)
	a = m.M
	aJ = ns
	goto eq
a7:
	zy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zB
	Fn1867(m, b+8144, b+368, 68168, 1270992)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hH
	hI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = hI
	hJ = 4680586364826157056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hG
	zC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	zD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = zC
	Fn1159(m, b+8144, b+352, b+336, b+320)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zF
	goto ba
a8:
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ez = 72
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[6]))))
	bn = ey * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	if uint32(nA) <= uint32(aL) {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7]))) = aL + eA
	nB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(nB+int32(uint32(aL)>>4)))) = uint8(ez)
	aM = aL
es:
	aN = c + aM
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = -536561674269560
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM + 16
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	hF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = hF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(aM)
	zr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	zs = *(*int64)(unsafe.Add(a, uint32(l3)))
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zt
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = zs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = zr
	Fn804(m, b+8144, b+240, b+224)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = zv
	goto a9
er:
	nC = Fn1760(m, eA, ez)
	a = m.M
	aM = nC
	goto es
H:
	zP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zQ
	goto f
bb:
	if b8 == 0 {
		goto f
	}
	zN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = zO
	bo = b + 176
	b9 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if b9 != 1 {
		goto et
	}
	iG = *(*float64)(unsafe.Add(a, uint32(bo)))
	iH = float64(0)
	aO = base.F64_gt(iG, iH) | base.F64_lt(iG, iH)
w:
	if aO == 0 {
		goto f
	}
	goto H
et:
	ct = *(*float64)(unsafe.Add(a, uint32(bo)))
	if b9&-129 == 67 {
		nH = 0
		nI = *(*int32)(unsafe.Add(a, _consts[4]))
		nJ = *(*int32)(unsafe.Add(a, uint32(nI+base.I32_trunc_sat_f64_u(ct))))
		aO = base.B2i32(nJ != nH)
		goto w
	}
	if b9 == 4 {
		aO = base.F64_ne(ct, float64(0))
		goto w
	}
	aO = base.B2i32(base.I32_trunc_sat_f64_u(ct) != 0)
	goto w
}
func Fn58(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, z, p, ah, ai, aj, ak, q, h, al, j int32
	var am, A, an, ao, ap, aq, B, f, ar, as, at, C, au, av, aw, ax int32
	var ay, az, aA, D, aB, E, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN int32
	var c, F, aO, k, r, i, G, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, H, I, J, a1, a2, l, a3, a4, a5, a6, K, a7, a8 int64
	var a9, ba, bb, g, bc, s, L, bd, be, t, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, N, O int64
	var bz, bA, P, d, n, bB, bC, bD, bE, bF, bG, o, bH, bI, Q, bJ int64
	var bK, bL, bM, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, S, T, bW int64
	var bX, bY, bZ, b0, b1, u, b2, b3, U, v, V int64
	var b4, b5, w, W, X, Y, e, b6, b7, Z, b8, x, b9, ca, aa, y float64
	var ab float64
	_, _ = af, am
	ac = m.G0
	b = ac - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+784)) < 131073 {
		goto f
	}
	Fn390(m, b+784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if F != 7 {
		goto m
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b4) == 0 {
		goto c
	}
m:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	k = F
	w = b5
	r = aO
	i = 0
g:
	p = base.I32_trunc_sat_f64_u(w)
	G = r & 4294967295
	if G != 7 {
		goto n
	}
	if p == 0 {
		goto o
	}
n:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	Fn1867(m, b+768, b+576, 83104, 1096176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	Fn51(m, b+2848, l1, b+560, b+544)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn529(m, b+752, b+528, 83120, b+512, 1096248, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	Fn1867(m, b+2848, b+496, 83144, 1096320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	W = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = W
	q = base.I32_trunc_sat_f64_u(W)
	h = base.I32_wrap_i64(H)
	if h != 7 {
		goto q
	}
	if q == 0 {
		o = i
		goto h
	}
q:
	if k == 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	Fn529(m, b+2848, b+480, 83144, b+464, 1096392, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	X = float64(0)
	if p != 0 {
		goto s
	}
	Y = X
t:
	j = z + q
	am = base.B2i32(h != 72)
	e = X
	l = i
	A = base.B2i32(i == 6)
u:
	if h != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(an)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = K
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if a7 != K {
		goto x
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_lt(e, b6) != 0 {
		goto i
	}
	o = l
h:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	Fn1867(m, b+2848, b+128, 83048, 1110360)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = b9
	if base.I32_wrap_i64(Q) != 1 {
		goto y
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bK
z:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(ca, float64(-1))
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	if base.I32_wrap_i64(R) == 0 {
		goto A
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn529(m, b+2848, b+96, 83048, b+80, 1110432, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	Fn1867(m, b+2848, b+64, 83048, 1110504)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aa
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = T
	if S != T {
		goto B
	}
	if base.F64_gt(aa, float64(0)) == 0 {
		goto d
	}
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2864
	return
a:
	return
A:
	Fn1758(m, 42, 67216)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto c
r:
	Fn1758(m, 42, 67216)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 67216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Y = float64(1)
	goto t
v:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	Fn1167(m, b+2848, b+448)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a6
	goto w
i:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = e
	if h != 72 {
		goto D
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(e)
E:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) <= uint32(f) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(as) <= uint32(f) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+at+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto F
	}
	t = 1
	x = base.F64_reinterpret_i64(g)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = x
e:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	if G == 7 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4607182418800017408
H:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn1867(m, b+2848, b+288, 83160, 1096464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	Fn51(m, b+2848, l1, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
I:
	if A&1 != 0 {
		P = l
		goto J
	}
	aA = 0
	D = Fn1738(m, aA, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	E = D + aB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 289
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(D)
	P = 6
J:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	Fn28(m, b+2848, b+240, l1, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	l = P
	A = 1
	goto u
x:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	ap = Fn1862(m, b+432, b+416)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		o = l
		goto h
	}
	goto i
D:
	if h&-129 != 67 {
		goto K
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	Fn584(m, b+2848, b+368, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bo
	goto e
j:
	if base.F64_gt(e, float64(0)) != 0 {
		goto L
	}
	B = 0
M:
	f = B
	goto E
L:
	B = -1
	goto M
k:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	Fn1160(m, b+704, b+336, b+320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(q)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	Fn1040(m, b+2848, b+304, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	t = be
	x = b8
	goto l
F:
	if g&4398046511104 == 0 {
		goto N
	}
	C = b + 2848
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	s = bc
	Z = b7
O:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		x = Z
		goto l
	}
	goto b
N:
	s = int64(uint64(g)>>43) & 255
	Z = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto O
K:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn1160(m, b+2848, b+400, b+384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	goto e
G:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = Y
	if p == 0 {
		goto I
	}
	goto H
y:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	Fn477(m, b+2832, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto z
d:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	Fn1867(m, b+2848, b+16, 83104, 1110576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l4))) = y
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn1867(m, b+2848, b, 4208, 1110648)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*float64)(unsafe.Add(a, uint32(l3))) = ab
	v = U & 4294967295
	if v != 7 {
		k = v
		w = y
		r = u
		i = o
		goto g
	}
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		k = v
		w = y
		r = u
		i = o
		goto g
	}
	goto C
B:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	aJ = Fn1862(m, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto c
	}
	goto d
	goto d
}
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, ad, f, ae, af, ag, ah, w, x, ai, y, g, h int32
	var aj, ak, al, am, an, z, d, ao, ap, aq, A, ar, as, at, au, av int32
	var aw, n, ax, ay, az, i, aA, aB, aC, aD, j, aE, aF int32
	var k, aG, aH, o, B, aI, aJ, aK, aL, aM, C, D, aN, aO, aP, aQ int64
	var aR, aS, E, aT, aU, aV, aW, aX, e, aY, p, F, aZ, a0, q, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, G int64
	var H, I, bh, bi, bj, r, bk, bl, bm, s, bn, bo, bp, bq, J, l int64
	var br, bs, bt, bu, bv, bw, bx, K, L, by, bz, bA, bB, N int64
	var O, bC, P, Q, c, bD, bE, R, bF, t, bG, S, T, U, V, u float64
	var W, X, Y, Z, v float64
	_ = aj
	aa = m.G0
	b = aa - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+512)) < 131073 {
		goto g
	}
	Fn390(m, b+512)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn1867(m, b+2560, b+384, 83144, 1096752)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	O = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = O
	f = base.I32_trunc_sat_f64_u(O)
	B = o & 4294967295
	if B != 7 {
		goto o
	}
	if f == 0 {
		goto b
	}
o:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	Fn1867(m, b+2560, b+368, 83048, 1096824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bC
	if B != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+f)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ag)
q:
	P = *(*float64)(unsafe.Add(a, uint32(b)+480))
	C = *(*int64)(unsafe.Add(a, uint32(b)+472))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if D != 1 {
		goto r
	}
	if C != 1 {
		goto b
	}
	if base.F64_ne(P, Q) != 0 {
		goto b
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	g = y + f
	h = base.I32_wrap_i64(o)
	aj = base.B2i32(h != 72)
	c = float64(0)
s:
	if h != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ak)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = c
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aT != E {
		goto v
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_lt(c, bD) != 0 {
		goto i
	}
w:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	Fn1867(m, b+2560, b+256, 83104, 1097256)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn58(m, b+2560, l1, b+240, b+224, b+208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2576
	return
a:
	return
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	Fn1167(m, b+464, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
r:
	w = base.I32_wrap_i64(C)
	x = base.I32_wrap_i64(D)
	if x&-129 != 67 {
		goto x
	}
	if w&-129 == 67 {
		goto y
	}
x:
	if x != w {
		goto b
	}
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(Q) {
		goto h
	}
	goto b
y:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	ai = Fn1850(m, b+336, b+320)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto h
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn1167(m, b+480, b+304)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto u
i:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	if h != 72 {
		goto z
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	d = base.I32_trunc_sat_f64_u(c)
A:
	if 2147483646 < uint32(d) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ao) <= uint32(d) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ap) <= uint32(d) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+aq+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto B
	}
	q = 1
	t = base.F64_reinterpret_i64(e)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = t
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn1867(m, b+2560, b+80, 83048, 1096896)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	if I != 1 {
		goto b
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ne(bG, float64(1)) != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn1867(m, b+2560, b+64, 82856, 1096968)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	if 1 < uint64(r+-1) {
		goto C
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+432))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto b
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn25(m, b+400, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(J+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+400))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto b
	}
n:
	c = base.F64_add(c, float64(1))
	goto s
v:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	am = Fn1862(m, b+288, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto w
	}
	goto i
z:
	if h&-129 != 67 {
		goto E
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn584(m, b+2560, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	goto d
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	z = 0
G:
	d = z
	goto A
F:
	z = -1
	goto G
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn1160(m, b+432, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(f)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn1040(m, b+2560, b+96, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	q = a0
	t = bF
	goto l
B:
	if e&4398046511104 == 0 {
		goto H
	}
	A = b + 2560
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	p = aY
	R = bE
I:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		t = R
		goto l
	}
	goto c
H:
	p = int64(uint64(e)>>43) & 255
	R = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto I
E:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	Fn1160(m, b+2560, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	goto d
C:
	if r == 0 {
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	n = b + 48
	s = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if s != 1 {
		goto J
	}
	U = *(*float64)(unsafe.Add(a, uint32(n)))
	V = float64(0)
	i = base.F64_gt(U, V) | base.F64_lt(U, V)
e:
	if i != 0 {
		goto b
	}
	goto m
J:
	u = *(*float64)(unsafe.Add(a, uint32(n)))
	if s&-129 == 67 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[4]))
		az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(az != ax)
		goto e
	}
	if s == 4 {
		i = base.F64_ne(u, float64(0))
		goto e
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto e
D:
	if J == 0 {
		goto n
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	if l != 1 {
		goto K
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	Z = float64(0)
	j = base.F64_gt(Y, Z) | base.F64_lt(Y, Z)
f:
	if j != 0 {
		goto b
	}
	goto n
K:
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	if l&-129 == 67 {
		aB = 0
		aC = *(*int32)(unsafe.Add(a, _consts[4]))
		aD = *(*int32)(unsafe.Add(a, uint32(aC+base.I32_trunc_sat_f64_u(v))))
		j = base.B2i32(aD != aB)
		goto f
	}
	if l == 4 {
		j = base.F64_ne(v, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
}
func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var io, b, ip, iq, e, d, aT, ir, is, it, S, iu, iv, iw, T, ix int32
	var iy, iz, iA, iB, U, iC, iD, iE, V, c6, c7, aU, iF, aV, aW, iG int32
	var iH, iI, iJ, iK, iL, A, c8, c9, da, aX, iM, aY, aZ, iN, iO, iP int32
	var iQ, iR, iS, B, db, dc, dd, a0, iT, a1, a2, iU, iV, iW, iX, iY int32
	var iZ, C, i0, i1, i2, a3, i3, i4, i5, W, i6, i7, i8, a4, i9, ja int32
	var jb, X, a5, jc, jd, a6, je, jf, jg, Y, jh, ji, jj, a7, jk, jl int32
	var jm, Z, jn, a8, jo, jp, jq, aa, jr, js, jt, ju, a9, jv, jw, jx int32
	var ab, jy, jz, jA, jB, ba, jC, jD, jE, ac, jF, jG, de, df, bb, ad int32
	var jH, jI, jJ, jK, ae, jL, jM, af, dg, dh, di, jN, jO, jP, jQ, bc int32
	var jR, jS, jT, ag, jU, jV, jW, dj, dk, dl, bd, jX, be, bf, jY, jZ int32
	var j0, j1, j2, j3, D, j4, j5, j6, j7, j8, j9, ka, dm, kb, dn, kc int32
	var kd, ke, kf, kg, bg, kh, ki, kj, ah, kk, E, kl, km, kn, ko, kp int32
	var kq, kr, t, ks, g, kt, do, bh, ku, dp, kv, kw, kx, ky, kz, kA int32
	var u, kB, h, kC, dq, bi, kD, dr, ds, bj, ai, kE, kF, kG, kH, F int32
	var kI, dt, aj, du, kJ, dv, dw, bk, ak, kK, kL, kM, kN, al, kO, kP int32
	var am, dx, dy, dz, i, kQ, kR, dA, kS, kT, j, kU, G, bl, dB, bm int32
	var kV, kW, kX, bn, bo, bp, kY, kZ, dC, dD, k0, k1, k2, dE, dF, dG int32
	var bq, k3, br, bs, k4, k5, k6, k7, k8, k9, H, la, lb, lc, ld, dH int32
	var dI, bt, an, le, lf, lg, lh, I, li, dJ, ao, dK, lj, dL, dM, bu int32
	var ap, lk, ll, lm, ln, aq, lo, lp, ar, dN, dO, dP, k, lq, lr, dQ int32
	var ls, lt, l, lu, J, bv, dR, bw, lv, lw, lx, bx, by, bz, ly, lz int32
	var dS, dT, lA, lB, lC, lD, bA, lE, lF, lG, as, lH, lI, lJ, dU, dV int32
	var bB, at, lK, lL, lM, lN, v, dW, lO, au, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l7, bC, l8, l9, ma, av, mb, mc, md, me, bD int32
	var mf, mg, mh, aw, mi, mj, mk, dX, dY, dZ, bE, ml, bF, bG, mm, mn int32
	var mo, mp, mq, mr, K, ms, mt, mu, mv, mw, mx, my, d0, mz, d1, mA int32
	var mB, mC, mD, mE, bH, mF, mG, mH, ax, mI, L, mJ, mK, mL, mM, mN int32
	var mO, mP, w, mQ, n, mR, d2, bI, mS, d3, mT, mU, mV, mW, mX, mY int32
	var x, mZ, o, m0, d4, bJ, m1, d5, d6, bK, ay, m2, m3, m4, m5, N int32
	var m6, d7, az, d8, bL, m7, m8, m9, aA, na, d9, ea, bM, aB, nb, nc int32
	var nd, ne, aC, nf, ng, aD, eb, ec, ed, p, nh, ni, ee, nj, nk, q int32
	var nl, O, bN, ef, bO, nm, nn, no, bP, bQ, bR, np, nq, eg, eh, nr int32
	var ns, nt, ei, ej, ek, bS, nu, bT, bU, nv, nw, nx, ny, nz, nA, P int32
	var nB, nC, nD, nE, nF, nG, nH, el, em, bV, aE, nI, nJ, nK, nL, Q int32
	var nM, en, aF, eo, nN, nO, nP, nQ, nR, nS, ep, eq, bW, aG, nT, nU int32
	var nV, nW, aH, nX, nY, aI, er, es, et, r, nZ, n0, eu, n1, n2, s int32
	var n3, R, bX, ev, bY, n4, n5, n6, bZ, b0, b1, n7, n8, ew, ex, n9 int32
	var oa, ob, oc, b2, od, oe, of, aJ, og, oh, oi, ey, ez, b3, aK, oj int32
	var ok, ol, om, y, eA, on, aL, oo, op, oq, or, os, ot, ou int32
	var c, ov, ow, b4, ox, z, oy, oz, oA, b5, oB, oC, oD, oE, oF, oG int64
	var eB, eC, eD, oH, oI, b6, eE, oJ, oK, b7, oL, oM, eF, oN, oO, eG int64
	var oP, oQ, eH, oR, oS, b8, b9, eI, eJ, oT, oU, oV, oW, ca, oX, eK int64
	var oY, oZ, cb, o0, o1, eL, eM, o2, o3, eN, eO, o4, o5, eP, eQ, eR int64
	var o6, o7, cc, eS, o8, o9, eT, pa, pb, eU, pc, pd, eV, cd, pe, pf int64
	var pg, ce, ph, pi, cf, cg, eW, eX, pj, pk, pl, pm, ch, pn, po, pp int64
	var ci, pq, pr, eY, ps, pt, cj, pu, pv, eZ, pw, px, ck, cl, e0, e1 int64
	var py, pz, pA, pB, cm, pC, pD, pE, cn, pF, pG, e2, e3, pH, pI, e4 int64
	var e5, co, cp, pJ, pK, pL, pM, cq, pN, pO, pP, cr, pQ, pR, e6, e7 int64
	var e8, pS, pT, e9, fa, pU, pV, pW, pX, fb, pY, pZ, p0, p1, p2, p3 int64
	var p4, aM, fc, p5, p6, cs, p7, p8, fd, p9, fe, qa, qb, qc, qd, qe int64
	var qf, ff, qg, qh, qi, qj, qk, ql, fg, qm, qn, fh, fi, qo, qp, fj int64
	var qq, fk, qr, qs, fl, qt, qu, qv, qw, qx, qy, fm, qz, qA, qB, qC int64
	var qD, qE, qF, fn, fo, fp, fq, fr, qG, qH, qI, qJ, qK, aN, fs, qL int64
	var qM, ct, ft, fu, qN, qO, fv, qP, fw, fx, qQ, qR, qS, qT, fy, fz int64
	var qU, qV, qW, qX, qY, qZ, fA, fB, q0, q1, q2, q3, fC, fD, q4, q5 int64
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, rs, rt, fE, fF, ru, rv, cu, rw, rx, ry int64
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, fG, fH, rJ, rK, rL, rM int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, fI, fJ, se, fK, sf int64
	var sg, sh, si, aO, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, fL int64
	var su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var sK, sL, sM, sN, sO, fM, fN, sP, fO, sQ, sR, sS, sT, sU, aP, sV int64
	var sW, sX, sY, fP, fQ, sZ, s0, s1, s2, fR, fS, s3, s4, fT, s5, s6 int64
	var cv, s7, s8, fU, s9, ta, tb, fV, tc, td, te, tf, fW, fX, tg, th int64
	var fY, fZ, cw, ti, tj, tk, tl, tm, tn, to, f0, f1, f2, f3, tp, tq int64
	var tr, ts, tt, tu, f4, f5, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE int64
	var tF, tG, tH, tI, tJ, tK, cx, cy, f6, f7, tL, tM, tN, tO, cz, tP int64
	var tQ, tR, cA, tS, tT, f8, tU, tV, f9, ga, gb, tW, tX, tY, tZ, t0 int64
	var aQ, gc, t1, t2, cB, t3, t4, gd, t5, ge, t6, t7, t8, t9, ua, ub int64
	var uc, gf, ud, ue, uf, ug, uh, ui, gg, gh, uj, uk, ul, um, gi, un int64
	var uo, gj, up, gk, uq, ur, gl, us, ut, uu, uv, uw, ux, gm, uy, uz int64
	var uA, uB, uC, uD, uE, gn, gp, gq, gr, gs, uF, uG, uH, uI, uJ, cC int64
	var uK, uL, uM, cD, gt, uN, uO, gu, gv, uP, uQ, gw, gx, uR, uS, gy int64
	var uT, uU, gz, uV, uW, gA, gB, gC, uX, uY, uZ, u0, u1, u2, u3, u4 int64
	var u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk int64
	var vl, vm, gD, gE, vn, vo, cE, vp, vq, vr, vs, vt, vu, vv, vw, vx int64
	var vy, vz, vA, vB, gF, gG, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL int64
	var vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1 int64
	var v2, gH, v3, v4, cF, gI, v5, v6, v7, v8, v9, wa, wb, wc, gJ, gK int64
	var wd, gL, we, wf, wg, wh, aR, wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	var wr, ws, gM, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF int64
	var wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV int64
	var wW, gN, gO, gP, gQ, wX, wY, wZ, w0, w1, w2, gR, gS, w3, w4, w5 int64
	var w6, w7, w8, w9, xa, xb, xc, xd, gT, gU, xe, gV, xf, xg, xh, xi int64
	var xj, aS, xk, xl, xm, xn, gW, gX, xo, xp, xq, xr, gY, gZ, xs, xt int64
	var g0, xu, xv, cG, xw, xx, g1, xy, xz, xA, g2, xB, xC, xD, xE, g3 int64
	var g4, xF, xG, g5, g6, cH, xH, xI, xJ, xK, xL, xM, xN, g7, xO, cI int64
	var cJ, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, g8 int64
	var f, cK, cL, g9, ha, cM, xZ, cN, hb, hc, hd, he, cO, hf, hg, hh float64
	var hi, cP, hj, hk, hl, hm, cQ, x0, x1, x2, hn, ho, hp, hq, hr, hs float64
	var cR, ht, hu, hv, hw, cS, x3, hx, hy, hz, hA, cT, hB, hC, hD, hE float64
	var cU, hF, hG, cV, hH, hI, hJ, hK, cW, hL, hM, hN, hO, cX, x4, hP float64
	var hQ, hR, hS, cY, x5, x6, x7, x8, x9, ya, yb, yc, hT, hU, hV, hW float64
	var cZ, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, hX, hY, hZ float64
	var h0, c0, yp, h1, yq, yr, h2, h3, h4, h5, c1, ys, h6, h7, h8, h9 float64
	var c2, yt, yu, yv, yw, yx, yy, yz, yA, ia, ib, ic, id, c3, yB, yC float64
	var yD, yE, ie, ig, ih, ii, c4, yF, yG, yH, yI, yJ, yK, yL, yM, ij float64
	var ik, il, im, c5, yN, in, yO float64
	io = m.G0
	b = io - 7152
	m.G0 = b
	if 33030144 <= uint32(b+5088) {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ip-(b+5088)) < 131073 {
		goto U
	}
	Fn390(m, b+5088)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
U:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 37
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	d = e + l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	cK = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = base.I64_extend_i32_u(aT) & 255
	if 1 < uint32((aT+-1)&255) {
		goto aD
	}
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto V
	}
	cN = cL
	z = 7
W:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = z
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = oy
	if 1 < uint64(z+-1) {
		goto aE
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	hc = float64(0)
	if base.F64_gt(hb, hc)|base.F64_lt(hb, hc) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	yO = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = yO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g7
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xO
	Fn1867(m, b+7136, b+80, 70632, 1141896)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cI
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	xR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = xW
	Fn1696(m, b+7136, b+64, b+48, b+32, b+16, b)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
c:
	ou = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ou == 0 {
		goto aF
	}
	xX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xY
b:
	m.G0 = b + 7152
	return
a:
	return
Z:
	cN = float64(0)
	z = 7
	goto W
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = f
	ox = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	xZ = *(*float64)(unsafe.Add(a, uint32(d)+600))
	cN = xZ
	z = ox
	goto W
aD:
	if aT&255 == 0 {
		goto Z
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ow
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	if b4 != 1 {
		goto aG
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	ha = float64(0)
	S = base.F64_gt(g9, ha) | base.F64_lt(g9, ha)
n:
	if S == 0 {
		goto Z
	}
	goto V
aG:
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if b4&-129 == 67 {
		ir = 0
		is = *(*int32)(unsafe.Add(a, _consts[4]))
		it = *(*int32)(unsafe.Add(a, uint32(is+base.I32_trunc_sat_f64_u(cM))))
		S = base.B2i32(it != ir)
		goto n
	}
	if b4 == 4 {
		S = base.F64_ne(cM, float64(0))
		goto n
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(cM) != 0)
	goto n
X:
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = oC
	Fn1867(m, b+5056, b+4160, 80112, 1138008)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = oG
	Fn1867(m, b+7136, b+4144, 80136, 1138080)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = eB
	eD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(eD+-1) {
		goto aH
	}
	hf = *(*float64)(unsafe.Add(a, uint32(l5)))
	hg = float64(0)
	if base.F64_gt(hf, hg)|base.F64_lt(hf, hg) == 1 {
		goto aa
	}
	goto c
aE:
	if z == 0 {
		goto Y
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = oA
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if b5 != 1 {
		goto aI
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	he = float64(0)
	T = base.F64_gt(hd, he) | base.F64_lt(hd, he)
o:
	if T == 0 {
		goto Y
	}
	goto X
aI:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if b5&-129 == 67 {
		iu = 0
		iv = *(*int32)(unsafe.Add(a, _consts[4]))
		iw = *(*int32)(unsafe.Add(a, uint32(iv+base.I32_trunc_sat_f64_u(cO))))
		T = base.B2i32(iw != iu)
		goto o
	}
	if b5 == 4 {
		T = base.F64_ne(cO, float64(0))
		goto o
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(cO) != 0)
	goto o
aa:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(eE+-1) {
		goto aJ
	}
	hj = *(*float64)(unsafe.Add(a, uint32(l4)))
	hk = float64(0)
	if base.F64_gt(hj, hk)|base.F64_lt(hj, hk) == 1 {
		goto ab
	}
	goto c
aH:
	if eD == 0 {
		goto c
	}
	oH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = oI
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if b6 != 1 {
		goto aK
	}
	hh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	hi = float64(0)
	U = base.F64_gt(hh, hi) | base.F64_lt(hh, hi)
p:
	if U == 0 {
		goto c
	}
	goto aa
aK:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	if b6&-129 == 67 {
		iz = 0
		iA = *(*int32)(unsafe.Add(a, _consts[4]))
		iB = *(*int32)(unsafe.Add(a, uint32(iA+base.I32_trunc_sat_f64_u(cP))))
		U = base.B2i32(iB != iz)
		goto p
	}
	if b6 == 4 {
		U = base.F64_ne(cP, float64(0))
		goto p
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(cP) != 0)
	goto p
ab:
	oL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = oM
	c6 = 91400
	c7 = 5
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if eF&-129 == 67 {
		goto aL
	}
	A = 0
g:
	if A != 0 {
		goto aM
	}
	oN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oO
	c8 = b + 2576
	c9 = 71296
	da = 5
	eG = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	if eG&-129 == 67 {
		goto aN
	}
	B = 0
h:
	if B != 0 {
		goto aO
	}
	oP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = oQ
	db = b + 2032
	dc = 71368
	dd = 6
	eH = *(*int64)(unsafe.Add(a, uint32(db)+8))
	if eH&-129 == 67 {
		goto aP
	}
	C = 0
i:
	if C == 0 {
		goto aQ
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oS
	Fn1867(m, b+7136, b+2016, 91592, 1140168)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b8
	Fn1867(m, b+4736, b+2000, 66672, 1272072)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eI
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oW
	Fn1159(m, b+7136, b+1984, b+1968, b+1952)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ca
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = oX
	if 1 < uint64(ca+-1) {
		goto aR
	}
	hn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	ho = float64(0)
	if base.F64_gt(hn, ho)|base.F64_lt(hn, ho) == 1 {
		goto ac
	}
ad:
	el = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el<<1)+uint32(_consts[6]))))
	bV = el * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7])))
	nI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[8])))
	if uint32(nI) <= uint32(aE) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7]))) = aE + em
	nJ = *(*int32)(unsafe.Add(a, _consts[9]))
	nK = 72
	*(*uint8)(unsafe.Add(a, uint32(nJ+int32(uint32(aE)>>4)))) = uint8(nK)
	Q = aE
aT:
	nM = 0
	en = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = en + Q
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = nM
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 4
	eo = Q + 16
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	base.MemoryFill(m, en+eo, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = base.F64_convert_i32_u(Q)
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = wW
	Fn1867(m, b+7136, b+1920, 91496, 1140240)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gN
	Fn1867(m, b+7136, b+1904, 82768, 1140312)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gP
	wX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	wY = *(*int64)(unsafe.Add(a, uint32(l4)))
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = wX
	Fn1164(m, b+7136, b+1888, b+1872, b+1856)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = w2
	Fn1867(m, b+7136, b+1840, 82784, 1140384)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gR
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = w4
	Fn1179(m, b+7136, b+1824, b+1808)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f
	w5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = w5
	yJ = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = yJ
	w6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = w9
	nS = 3
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(ep<<1)+uint32(_consts[6]))))
	bW = ep * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7])))
	nT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[8])))
	if uint32(nT) <= uint32(aG) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7]))) = aG + eq
	nU = *(*int32)(unsafe.Add(a, _consts[9]))
	nV = 7
	*(*uint8)(unsafe.Add(a, uint32(nU+int32(uint32(aG)>>4)))) = uint8(nV)
	aH = aG
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(aH)
	nX = 0
	nY = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = nY + aH
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(nS)
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(nX)
	*(*int64)(unsafe.Add(a, uint32(aI)+4)) = 65536
	er = aH + 16
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto aW
	}
	et = es
aX:
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = et
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = xb
	yK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	r = e + base.I32_trunc_sat_f64_u(yK)
	nZ = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(nZ)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4679651230186733568
	yL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = yL
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(xc)
	yM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = yM
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(xd)
	n0 = 3
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(n0)
	eu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	if eu != 0 {
		goto aY
	}
	n1 = 0
	n2 = m.G0
	s = n2 - 32
	m.G0 = s
	n3 = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[265])))
	bX = Fn1828(m, R, R)
	a = m.M
	ev = R << 3
	if ev == n1 {
		goto aZ
	}
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	n4 = *(*int32)(unsafe.Add(a, uint32(bY+bX)+4))
	base.MemoryCopy(m, bY+n4, bY+91632, ev)
aZ:
	if R < 1 {
		goto a0
	}
	n5 = 0
	n6 = *(*int32)(unsafe.Add(a, _consts[4]))
	bZ = 91632
	b0 = n5
	b1 = n6
a1:
	gT = *(*int64)(unsafe.Add(a, uint32(b1+bZ)))
	if gT&-8796093022208 != -1618481116086272 {
		ew = b1
		goto a2
	}
	n7 = Fn1837(m, base.I32_wrap_i64(gT))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(n7)
	gU = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gU
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gU
	xe = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = xe
	Fn1834(m, bX, b0, s)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, _consts[4]))
	ew = n8
a2:
	ex = b0 + 1
	if R != ex {
		bZ = bZ + 8
		b0 = ex
		b1 = ew
		goto a1
	}
a0:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = base.F64_convert_i32_u(bX)
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gV
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = xh
	Fn721(m, b+7136, b+1792, 1055568, b+1776)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
a3:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = xj
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = aS
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = xl
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aS
	xm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = xn
	Fn1166(m, b+7136, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = gX
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xp
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gW
	Fn222(m, b+7136, l1, b+1696, b+1680)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = xr
	Fn1867(m, b+7136, b+1664, 91592, 1140456)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gY
	xs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = xt
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(g0+-1) {
		goto a4
	}
	ij = *(*float64)(unsafe.Add(a, uint32(l6)))
	ik = float64(0)
	if base.F64_gt(ij, ik)|base.F64_lt(ij, ik) == 1 {
		goto ae
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = f
	xC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	yN = *(*float64)(unsafe.Add(a, uint32(d)+408))
	in = yN
	cH = xC
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = in
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	xK = *(*int64)(unsafe.Add(a, uint32(l4)))
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = xL
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = xK
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = xJ
	Fn1162(m, b+7136, b+1536, b+1520, b+1504)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
d:
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xN
	Fn267(m, b+7136, l1, b+96)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto c
aJ:
	if eE == 0 {
		goto c
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = oK
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if b7 != 1 {
		goto a6
	}
	hl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	hm = float64(0)
	V = base.F64_gt(hl, hm) | base.F64_lt(hl, hm)
r:
	if V == 0 {
		goto c
	}
	goto ab
a6:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	if b7&-129 == 67 {
		iC = 0
		iD = *(*int32)(unsafe.Add(a, _consts[4]))
		iE = *(*int32)(unsafe.Add(a, uint32(iD+base.I32_trunc_sat_f64_u(cQ))))
		V = base.B2i32(iE != iC)
		goto r
	}
	if b7 == 4 {
		V = base.F64_ne(cQ, float64(0))
		goto r
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(cQ) != 0)
	goto r
s:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = tK
	Fn1867(m, b+7136, b+3888, 91424, 1138368)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cx
	Fn1867(m, b+4912, b+3872, 66672, 1271928)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = f6
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = tO
	Fn1159(m, b+7136, b+3856, b+3840, b+3824)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cz
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = tP
	if 1 < uint64(cz+-1) {
		goto a7
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	h3 = float64(0)
	if base.F64_gt(h2, h3)|base.F64_lt(h2, h3) == 1 {
		goto af
	}
ag:
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = tV
	Fn1867(m, b+7136, b+3792, 91424, 1138440)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = f
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	ys = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ys
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = f9
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = gb
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = tY
	Fn1162(m, b+7136, b+3776, b+3760, b+3744)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = t0
	Fn1867(m, b+7136, b+3728, 80168, 1138512)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aQ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aQ
	if 1 < uint64(aQ+-1) {
		goto a8
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	h7 = float64(0)
	if base.F64_gt(h6, h7)|base.F64_lt(h6, h7) == 1 {
		goto ah
	}
e:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[6]))))
	bK = d5 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[8])))
	if uint32(m2) <= uint32(ay) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7]))) = ay + d6
	m3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m4 = 72
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(ay)>>4)))) = uint8(m4)
	N = ay
ba:
	m6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[4]))
	az = d7 + N
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = m6
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 4
	d8 = N + 16
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	base.MemoryFill(m, d7+d8, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(N)
	v2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	yE = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = v2
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if 1 < uint64(gH+-1) {
		goto bb
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	ig = float64(0)
	if base.F64_gt(ie, ig)|base.F64_lt(ie, ig) == 1 {
		goto ai
	}
aj:
	v5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = v6
bc:
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = wa
	na = 3
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[6]))))
	bM = d9 * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[7])))
	nb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[8])))
	if uint32(nb) <= uint32(aB) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[7]))) = aB + ea
	nc = *(*int32)(unsafe.Add(a, _consts[9]))
	nd = 7
	*(*uint8)(unsafe.Add(a, uint32(nc+int32(uint32(aB)>>4)))) = uint8(nd)
	aC = aB
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = base.F64_convert_i32_u(aC)
	nf = 0
	ng = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = ng + aC
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(na)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(nf)
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = 65536
	eb = aC + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto bf
	}
	ed = ec
bg:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ed
	yF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	p = e + base.I32_trunc_sat_f64_u(yF)
	nh = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(nh)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4679651230186733568
	yG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = yG
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(wb)
	yH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = yH
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(wc)
	ni = 3
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ni)
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	if ee != 0 {
		goto bh
	}
	nj = 0
	nk = m.G0
	q = nk - 32
	m.G0 = q
	nl = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[267])))
	bN = Fn1828(m, O, O)
	a = m.M
	ef = O << 3
	if ef == nj {
		goto bi
	}
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	nm = *(*int32)(unsafe.Add(a, uint32(bO+bN)+4))
	base.MemoryCopy(m, bO+nm, bO+91472, ef)
bi:
	if O < 1 {
		goto bj
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = 91472
	bQ = nn
	bR = no
bk:
	gJ = *(*int64)(unsafe.Add(a, uint32(bR+bP)))
	if gJ&-8796093022208 != -1618481116086272 {
		eg = bR
		goto bl
	}
	np = Fn1837(m, base.I32_wrap_i64(gJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(np)
	gK = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gK
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gK
	wd = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = wd
	Fn1834(m, bN, bQ, q)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, _consts[4]))
	eg = nq
bl:
	eh = bQ + 1
	if O != eh {
		bP = bP + 8
		bQ = eh
		bR = eg
		goto bk
	}
bj:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = base.F64_convert_i32_u(bN)
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gL
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = wg
	Fn721(m, b+7136, b+2896, 1055424, b+2880)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
bm:
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = wh
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aR
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aR
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = wm
	Fn1166(m, b+4832, b+2864, b+2848, b+2832, b+2816)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = wq
	Fn222(m, b+7136, l1, b+2800, b+2784)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ws
	ei = b + 2768
	ej = 91448
	ek = 4
	gM = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	if gM&-129 == 67 {
		goto bn
	}
	P = 0
j:
	if P == 0 {
		goto bo
	}
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = wu
	Fn1867(m, b+4800, b+2752, 82520, 1139232)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = wy
	Fn1179(m, b+7136, b+2736, b+2720)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = wA
bp:
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = wU
	goto d
t:
	tF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = tG
	goto s
u:
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = tC
	Fn1037(m, b+7136, b+3920, b+3904)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = tE
	goto s
ak:
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	if tx != 1 {
		goto u
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	if ty != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 1
	yq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_add(yq, yr)
	goto s
v:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dH<<1)+uint32(_consts[6]))))
	bt = dH * 12
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7])))
	le = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[8])))
	if uint32(le) <= uint32(an) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7]))) = an + dI
	lf = *(*int32)(unsafe.Add(a, _consts[9]))
	lg = 72
	*(*uint8)(unsafe.Add(a, uint32(lf+int32(uint32(an)>>4)))) = uint8(lg)
	I = an
br:
	li = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = dJ + I
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = li
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 4
	dK = I + 16
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	base.MemoryFill(m, dJ+dK, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+I))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = base.F64_convert_i32_u(I)
	sG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = sG
	yl = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = yl
	sH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = sK
	lj = 3
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(dL<<1)+uint32(_consts[6]))))
	bu = dL * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	lk = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	if uint32(lk) <= uint32(ap) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7]))) = ap + dM
	ll = *(*int32)(unsafe.Add(a, _consts[9]))
	lm = 7
	*(*uint8)(unsafe.Add(a, uint32(ll+int32(uint32(ap)>>4)))) = uint8(lm)
	aq = ap
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(aq)
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = lp + aq
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(lj)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(lo)
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 65536
	dN = aq + 16
	dO = 2147483647
	if uint32(dN) < uint32(dO) {
		goto bu
	}
	dP = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dP
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = sM
	ym = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	k = e + base.I32_trunc_sat_f64_u(ym)
	lq = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(lq)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4679651230186733568
	yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = yn
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(sN)
	yo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = yo
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(sO)
	lr = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(lr)
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	if dQ != 0 {
		goto bw
	}
	ls = 0
	lt = m.G0
	l = lt - 32
	m.G0 = l
	lu = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[269])))
	bv = Fn1828(m, J, J)
	a = m.M
	dR = J << 3
	if dR == ls {
		goto bx
	}
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	lv = *(*int32)(unsafe.Add(a, uint32(bw+bv)+4))
	base.MemoryCopy(m, bw+lv, bw+91568, dR)
bx:
	if J < 1 {
		goto by
	}
	lw = 0
	lx = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = 91568
	by = lw
	bz = lx
bz:
	fM = *(*int64)(unsafe.Add(a, uint32(bz+bx)))
	if fM&-8796093022208 != -1618481116086272 {
		dS = bz
		goto bA
	}
	ly = Fn1837(m, base.I32_wrap_i64(fM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(ly)
	fN = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fN
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fN
	sP = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = sP
	Fn1834(m, bv, by, l)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, _consts[4]))
	dS = lz
bA:
	dT = by + 1
	if J != dT {
		bx = bx + 8
		by = dT
		bz = dS
		goto bz
	}
by:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = base.F64_convert_i32_u(bv)
	fO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fO
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = sS
	Fn721(m, b+7136, b+2464, 1055496, b+2448)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
bB:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = sU
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aP
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aP
	sX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = sY
	Fn1166(m, b+7136, b+2432, b+2416, b+2400, b+2384)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = fQ
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fP
	Fn222(m, b+7136, l1, b+2368, b+2352)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = s2
	Fn1867(m, b+7136, b+2336, 91528, 1139592)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fR
	s3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = s4
	fT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(fT+-1) {
		goto bC
	}
	hX = *(*float64)(unsafe.Add(a, uint32(l6)))
	hY = float64(0)
	if base.F64_gt(hX, hY)|base.F64_lt(hX, hY) == 1 {
		goto al
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = f
	td = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	yp = *(*float64)(unsafe.Add(a, uint32(d)+408))
	h1 = yp
	cw = td
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = h1
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	tl = *(*int64)(unsafe.Add(a, uint32(l4)))
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = tk
	Fn1162(m, b+7136, b+2208, b+2192, b+2176)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = to
	Fn1867(m, b+7136, b+2160, 91496, 1139952)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f0
	Fn1867(m, b+7136, b+2144, 83064, 1140024)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f2
	tp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	tq = *(*int64)(unsafe.Add(a, uint32(l4)))
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tp
	Fn1164(m, b+7136, b+2128, b+2112, b+2096)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = tu
	Fn1867(m, b+7136, b+2080, 82784, 1140096)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f4
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = tw
	Fn1179(m, b+7136, b+2064, b+2048)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto d
aQ:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = px
	Fn1867(m, b+7136, b+1488, 91656, 1140816)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	Fn1867(m, b+4736, b+1472, 66672, 1272144)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e0
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pB
	Fn1159(m, b+7136, b+1456, b+1440, b+1424)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cm
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pC
	if 1 < uint64(cm+-1) {
		goto bE
	}
	hH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	hI = float64(0)
	if base.F64_gt(hH, hI)|base.F64_lt(hH, hI) == 1 {
		goto am
	}
an:
	jG = 2
	de = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[6]))))
	bb = de * 12
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	jH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(jH) <= uint32(ad) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = ad + df
	jI = *(*int32)(unsafe.Add(a, _consts[9]))
	jJ = 7
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(ad)>>4)))) = uint8(jJ)
	ae = ad
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(ae)
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[4]))
	af = jM + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(jG)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(jL)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	dg = ae + 16
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto bH
	}
	di = dh
bI:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = di
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = e7
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pT
	Fn1867(m, b+7136, b+1264, 91656, 1140960)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e9
	pU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	pV = *(*int64)(unsafe.Add(a, uint32(l5)))
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pU
	Fn1162(m, b+7136, b+1248, b+1232, b+1216)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = f
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fb
	x4 = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = x4
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p0
	Fn1162(m, b+7136, b+1200, b+1184, b+1168)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p4
	Fn1867(m, b+7136, b+1152, 80168, 1141032)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aM
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = aM
	if 1 < uint64(aM+-1) {
		goto bJ
	}
	hP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	hQ = float64(0)
	if base.F64_gt(hP, hQ)|base.F64_lt(hP, hQ) == 1 {
		goto ao
	}
f:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[6]))))
	bj = dr * 12
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7])))
	kE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	if uint32(kE) <= uint32(ai) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7]))) = ai + ds
	kF = *(*int32)(unsafe.Add(a, _consts[9]))
	kG = 72
	*(*uint8)(unsafe.Add(a, uint32(kF+int32(uint32(ai)>>4)))) = uint8(kG)
	F = ai
bL:
	kI = 0
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = dt + F
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = kI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	du = F + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	base.MemoryFill(m, dt+du, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+F))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(F)
	r5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	yg = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = yg
	r6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = r5
	kJ = 3
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[263])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[6]))))
	bk = dv * 12
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if uint32(kK) <= uint32(ak) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = ak + dw
	kL = *(*int32)(unsafe.Add(a, _consts[9]))
	kM = 7
	*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(ak)>>4)))) = uint8(kM)
	al = ak
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(al)
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[4]))
	am = kP + al
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(kJ)
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(kO)
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = 65536
	dx = al + 16
	dy = 2147483647
	if uint32(dx) < uint32(dy) {
		goto bO
	}
	dz = dy
bP:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dz
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = sb
	yh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	i = e + base.I32_trunc_sat_f64_u(yh)
	kQ = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4679651230186733568
	yi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = yi
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(sc)
	yj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = yj
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(sd)
	kR = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(kR)
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	if dA != 0 {
		goto bQ
	}
	kS = 0
	kT = m.G0
	j = kT - 32
	m.G0 = j
	kU = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[272])))
	bl = Fn1828(m, G, G)
	a = m.M
	dB = G << 3
	if dB == kS {
		goto bR
	}
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	kV = *(*int32)(unsafe.Add(a, uint32(bm+bl)+4))
	base.MemoryCopy(m, bm+kV, bm+91696, dB)
bR:
	if G < 1 {
		goto bS
	}
	kW = 0
	kX = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = 91696
	bo = kW
	bp = kX
bT:
	fI = *(*int64)(unsafe.Add(a, uint32(bp+bn)))
	if fI&-8796093022208 != -1618481116086272 {
		dC = bp
		goto bU
	}
	kY = Fn1837(m, base.I32_wrap_i64(fI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(kY)
	fJ = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fJ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fJ
	se = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = se
	Fn1834(m, bl, bo, j)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, _consts[4]))
	dC = kZ
bU:
	dD = bo + 1
	if G != dD {
		bn = bn + 8
		bo = dD
		bp = dC
		goto bT
	}
bS:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(bl)
	fK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fK
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sh
	Fn721(m, b+7136, b+336, 1055640, b+320)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
bV:
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = si
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = aO
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sn
	Fn1166(m, l4, b+304, b+288, b+272, b+256)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sr
	Fn222(m, b+7136, l1, b+240, b+224)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = st
	dE = b + 208
	dF = 71248
	dG = 4
	fL = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	if fL&-129 == 67 {
		goto bW
	}
	H = 0
k:
	if H == 0 {
		goto bX
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sv
	Fn1867(m, b+4848, b+192, 82504, 1141752)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sz
	Fn1179(m, b+7136, b+176, b+160)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto d
ac:
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jr == 0 {
		goto bY
	}
	pu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pv
	goto b
aR:
	if ca == 0 {
		goto ad
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pt
	a8 = b + 1936
	cj = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if cj != 1 {
		goto bZ
	}
	hF = *(*float64)(unsafe.Add(a, uint32(a8)))
	hG = float64(0)
	aa = base.F64_gt(hF, hG) | base.F64_lt(hF, hG)
y:
	if aa == 0 {
		goto ad
	}
	goto ac
aO:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = pi
	Fn1867(m, b+7136, b+2560, 91528, 1139520)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cf
	Fn1867(m, b+4736, b+2544, 66672, 1272000)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eW
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = pm
	Fn1159(m, b+7136, b+2528, b+2512, b+2496)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ch
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pn
	if 1 < uint64(ch+-1) {
		goto b0
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	hC = float64(0)
	if base.F64_gt(hB, hC)|base.F64_lt(hB, hC) == 1 {
		goto ap
	}
	goto v
aM:
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(eK+-1) {
		goto b1
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l6)))
	hq = float64(0)
	if base.F64_gt(hp, hq)|base.F64_lt(hp, hq) == 1 {
		goto aq
	}
z:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if 1 < uint64(eR+-1) {
		goto b2
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	hu = float64(0)
	if base.F64_gt(ht, hu)|base.F64_lt(ht, hu) == 1 {
		goto ar
	}
	goto t
aL:
	x0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	aU = base.I32_trunc_sat_f64_u(x0)
	if c6 == aU {
		A = 1
		goto g
	}
	iF = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = aV + aU
	iG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if iG != c7 {
		goto b3
	}
	if eF == 195 {
		goto b4
	}
	iH = Fn1848(m, c6, aU, c7)
	a = m.M
	A = iH
	goto g
b3:
	A = iF
	goto g
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[273])))
	iK = *(*int32)(unsafe.Add(a, uint32(aW+5)))
	iL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[274])))
	A = base.B2i32(iI == iJ) & base.B2i32(iK == iL)
	goto g
aN:
	x1 = *(*float64)(unsafe.Add(a, uint32(c8)))
	aX = base.I32_trunc_sat_f64_u(x1)
	if c9 == aX {
		B = 1
		goto h
	}
	iM = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = aY + aX
	iN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if iN != da {
		goto b5
	}
	if eG == 195 {
		goto b6
	}
	iO = Fn1848(m, c9, aX, da)
	a = m.M
	B = iO
	goto h
b5:
	B = iM
	goto h
b6:
	iP = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	iQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[275])))
	iR = *(*int32)(unsafe.Add(a, uint32(aZ+5)))
	iS = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[276])))
	B = base.B2i32(iP == iQ) & base.B2i32(iR == iS)
	goto h
aP:
	x2 = *(*float64)(unsafe.Add(a, uint32(db)))
	a0 = base.I32_trunc_sat_f64_u(x2)
	if dc == a0 {
		C = 1
		goto i
	}
	iT = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = a1 + a0
	iU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if iU != dd {
		goto b7
	}
	if eH == 195 {
		goto b8
	}
	iV = Fn1848(m, dc, a0, dd)
	a = m.M
	C = iV
	goto i
b7:
	C = iT
	goto i
b8:
	iW = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	iX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[277])))
	iY = *(*int32)(unsafe.Add(a, uint32(a2+6)))
	iZ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[278])))
	C = base.B2i32(iW == iX) & base.B2i32(iY == iZ)
	goto i
aq:
	o0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = o1
	Fn1867(m, b+7136, b+4064, 71560, 1138152)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = eL
	o2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = o3
	Fn1867(m, b+7136, b+4048, 71576, 1138224)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = eN
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = o5
	Fn1867(m, b+7136, b+4032, 71272, 1138296)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = eP
	goto z
b1:
	if eK == 0 {
		goto z
	}
	oY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oZ
	a3 = b + 4080
	cb = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if cb != 1 {
		goto b9
	}
	hr = *(*float64)(unsafe.Add(a, uint32(a3)))
	hs = float64(0)
	W = base.F64_gt(hr, hs) | base.F64_lt(hr, hs)
A:
	if W == 0 {
		goto z
	}
	goto aq
b9:
	cR = *(*float64)(unsafe.Add(a, uint32(a3)))
	if cb&-129 == 67 {
		i3 = 0
		i4 = *(*int32)(unsafe.Add(a, _consts[4]))
		i5 = *(*int32)(unsafe.Add(a, uint32(i4+base.I32_trunc_sat_f64_u(cR))))
		W = base.B2i32(i5 != i3)
		goto A
	}
	if cb == 4 {
		W = base.F64_ne(cR, float64(0))
		goto A
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(cR) != 0)
	goto A
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if a5 < 6 {
		goto B
	}
	x3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	if base.B2i32(a5 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(x3) == 0) != 0 {
		goto B
	}
	if a5|128 == 195 {
		goto B
	}
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = eS
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = o9
	eT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eS
	Fn795(m, b+5040, b+4000, b+3984)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
ca:
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eU
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = pd
	eV = 4681018472895873024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = eU
	Fn740(m, b+5024, b+3968, b+3952)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = pe
	if 1 < uint64(cd+-1) {
		goto cb
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	hy = float64(0)
	if base.F64_gt(hx, hy)|base.F64_lt(hx, hy) != 1 {
		goto C
	}
	goto ak
b2:
	if eR == 0 {
		goto t
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = o7
	a4 = b + 4016
	cc = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if cc != 1 {
		goto cc
	}
	hv = *(*float64)(unsafe.Add(a, uint32(a4)))
	hw = float64(0)
	X = base.F64_gt(hv, hw) | base.F64_lt(hv, hw)
D:
	if X == 0 {
		goto t
	}
	goto ar
cc:
	cS = *(*float64)(unsafe.Add(a, uint32(a4)))
	if cc&-129 == 67 {
		i9 = 0
		ja = *(*int32)(unsafe.Add(a, _consts[4]))
		jb = *(*int32)(unsafe.Add(a, uint32(ja+base.I32_trunc_sat_f64_u(cS))))
		X = base.B2i32(jb != i9)
		goto D
	}
	if cc == 4 {
		X = base.F64_ne(cS, float64(0))
		goto D
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(cS) != 0)
	goto D
B:
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = pb
	goto ca
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = 0
	goto u
cb:
	if cd == 0 {
		goto C
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = pg
	a6 = b + 3936
	ce = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if ce != 1 {
		goto cd
	}
	hz = *(*float64)(unsafe.Add(a, uint32(a6)))
	hA = float64(0)
	Y = base.F64_gt(hz, hA) | base.F64_lt(hz, hA)
E:
	if Y != 0 {
		goto ak
	}
	goto C
cd:
	cT = *(*float64)(unsafe.Add(a, uint32(a6)))
	if ce&-129 == 67 {
		je = 0
		jf = *(*int32)(unsafe.Add(a, _consts[4]))
		jg = *(*int32)(unsafe.Add(a, uint32(jf+base.I32_trunc_sat_f64_u(cT))))
		Y = base.B2i32(jg != je)
		goto E
	}
	if ce == 4 {
		Y = base.F64_ne(cT, float64(0))
		goto E
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(cT) != 0)
	goto E
ap:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jn == 0 {
		goto ce
	}
	pq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pr
	goto b
b0:
	if ch == 0 {
		goto v
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = pp
	a7 = b + 2480
	ci = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if ci != 1 {
		goto cf
	}
	hD = *(*float64)(unsafe.Add(a, uint32(a7)))
	hE = float64(0)
	Z = base.F64_gt(hD, hE) | base.F64_lt(hD, hE)
F:
	if Z == 0 {
		goto v
	}
	goto ap
cf:
	cU = *(*float64)(unsafe.Add(a, uint32(a7)))
	if ci&-129 == 67 {
		jk = 0
		jl = *(*int32)(unsafe.Add(a, _consts[4]))
		jm = *(*int32)(unsafe.Add(a, uint32(jl+base.I32_trunc_sat_f64_u(cU))))
		Z = base.B2i32(jm != jk)
		goto F
	}
	if ci == 4 {
		Z = base.F64_ne(cU, float64(0))
		goto F
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(cU) != 0)
	goto F
ce:
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	*(*int64)(unsafe.Add(a, uint32(l0))) = eY
	goto b
bZ:
	cV = *(*float64)(unsafe.Add(a, uint32(a8)))
	if cj&-129 == 67 {
		jo = 0
		jp = *(*int32)(unsafe.Add(a, _consts[4]))
		jq = *(*int32)(unsafe.Add(a, uint32(jp+base.I32_trunc_sat_f64_u(cV))))
		aa = base.B2i32(jq != jo)
		goto y
	}
	if cj == 4 {
		aa = base.F64_ne(cV, float64(0))
		goto y
	}
	aa = base.B2i32(base.I32_trunc_sat_f64_u(cV) != 0)
	goto y
bY:
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto b
am:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = pG
	Fn1867(m, b+7136, b+1392, 91656, 1140888)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e2
	pH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pI
	Fn1160(m, b+4976, b+1376, b+1360)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e4
	Fn1867(m, b+7136, b+1344, 66672, 1272216)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = co
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = co
	pL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pM
	Fn1159(m, b+7136, b+1328, b+1312, b+1296)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cq
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = pN
	if 1 < uint64(cq+-1) {
		goto cg
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	hM = float64(0)
	if base.F64_gt(hL, hM)|base.F64_lt(hL, hM) == 1 {
		goto as
	}
	goto x
bE:
	if cm == 0 {
		goto an
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pE
	a9 = b + 1408
	cn = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if cn != 1 {
		goto ch
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(a9)))
	hK = float64(0)
	ab = base.F64_gt(hJ, hK) | base.F64_lt(hJ, hK)
G:
	if ab == 0 {
		goto an
	}
	goto am
ch:
	cW = *(*float64)(unsafe.Add(a, uint32(a9)))
	if cn&-129 == 67 {
		jv = 0
		jw = *(*int32)(unsafe.Add(a, _consts[4]))
		jx = *(*int32)(unsafe.Add(a, uint32(jw+base.I32_trunc_sat_f64_u(cW))))
		ab = base.B2i32(jx != jv)
		goto G
	}
	if cn == 4 {
		ab = base.F64_ne(cW, float64(0))
		goto G
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(cW) != 0)
	goto G
as:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jF == 0 {
		goto ci
	}
	pQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pR
	goto b
cg:
	if cq == 0 {
		goto x
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pP
	ba = b + 1280
	cr = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if cr != 1 {
		goto cj
	}
	hN = *(*float64)(unsafe.Add(a, uint32(ba)))
	hO = float64(0)
	ac = base.F64_gt(hN, hO) | base.F64_lt(hN, hO)
H:
	if ac == 0 {
		goto x
	}
	goto as
cj:
	cX = *(*float64)(unsafe.Add(a, uint32(ba)))
	if cr&-129 == 67 {
		jC = 0
		jD = *(*int32)(unsafe.Add(a, _consts[4]))
		jE = *(*int32)(unsafe.Add(a, uint32(jD+base.I32_trunc_sat_f64_u(cX))))
		ac = base.B2i32(jE != jC)
		goto H
	}
	if cr == 4 {
		ac = base.F64_ne(cX, float64(0))
		goto H
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(cX) != 0)
	goto H
ci:
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto b
bF:
	jK = Fn1760(m, df, 7)
	a = m.M
	ae = jK
	goto bG
bH:
	di = dg
	goto bI
ao:
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p8
	Fn1867(m, b+7136, b+1120, 80184, 1141104)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fd
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = 0
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = fe
	if fd != fe {
		goto ck
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if base.F64_gt(x5, float64(0)) == 0 {
		goto f
	}
cl:
	qe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qf
	dj = b + 1072
	dk = 71248
	dl = 4
	ff = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	if ff&-129 == 67 {
		goto cm
	}
	D = 0
l:
	if D == 0 {
		goto f
	}
	qg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ql
	Fn270(m, b+4928, l1, b+1056, b+1040, b+1024)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if j5 == 0 {
		goto cn
	}
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = fg
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qn
	fh = 4680246615733174272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fg
	Fn807(m, b+4752, b+1008, b+992, 914141616)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	if base.I32_wrap_i64(fi) != 72 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 1
	x7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(x7))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_convert_i32_u(j7)
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	x8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(x8, float64(2))
cq:
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if qt == 1 {
		dm = b + 4752
		goto cr
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qv
	Fn489(m, b+4624, b+928)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dm = b + 4624
cr:
	x9 = *(*float64)(unsafe.Add(a, uint32(dm)))
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if qw == 1 {
		dn = b + 4720
		goto cs
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qy
	Fn489(m, b+4608, b+912)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	dn = b + 4608
cs:
	ya = *(*float64)(unsafe.Add(a, uint32(dn)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_sub(x9, ya)
	fm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fm
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fm
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qB
	Fn529(m, b+7136, b+896, 80184, b+880, 1141176, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = qD
	yb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if base.F64_ge(yb, float64(0)) == 0 {
		goto f
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qF
	Fn1867(m, b+7136, b+864, 80472, 1141248)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fn
	Fn1867(m, b+7136, b+848, 71248, 1141320)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = f
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = fr
	yc = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fp
	qG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	qH = *(*int64)(unsafe.Add(a, uint32(l4)))
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qG
	Fn1162(m, b+7136, b+832, b+816, b+800)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qK
	Fn1867(m, b+7136, b+784, 82504, 1141392)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = aN
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = aN
	if 1 < uint64(aN+-1) {
		goto ct
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	hU = float64(0)
	if base.F64_gt(hT, hU)|base.F64_lt(hT, hU) == 1 {
		goto at
	}
I:
	fE = 4680406044919201792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = fE
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = fF
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rv
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fF
	Fn941(m, b+7136, b+528, b+512, 875467528, 1141608)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cu
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = rw
	dp = base.I32_wrap_i64(cu)
	switch dp + -58 {
	case 0, 9:
		goto cu
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto au
	default:
	}
	if dp != 195 {
		goto au
	}
cu:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rA
	Fn1068(m, b+7136, b+496, b+480)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = rC
av:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	if kx != 58 {
		goto cv
	}
	fG = 4680406044919201792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = fG
	fH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = fH
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rM
	Fn1051(m, b+7136, b+400, b+384, 875467528, b+368, 1)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rO
cw:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = rW
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if kA != 58 {
		goto d
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rY
	u = b + 352
	kB = m.G0
	h = kB - 32
	m.G0 = h
	kC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kC != 58 {
		bi = u
		goto cx
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = r2
	dq = h + 16
	Fn1847(m, dq, h)
	a = m.M
	bi = dq
cx:
	r3 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = r4
	m.G0 = h + 32
	goto d
bJ:
	if aM == 0 {
		goto f
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p6
	bc = b + 1136
	cs = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if cs != 1 {
		goto cy
	}
	hR = *(*float64)(unsafe.Add(a, uint32(bc)))
	hS = float64(0)
	ag = base.F64_gt(hR, hS) | base.F64_lt(hR, hS)
J:
	if ag == 0 {
		goto f
	}
	goto ao
cy:
	cY = *(*float64)(unsafe.Add(a, uint32(bc)))
	if cs&-129 == 67 {
		jR = 0
		jS = *(*int32)(unsafe.Add(a, _consts[4]))
		jT = *(*int32)(unsafe.Add(a, uint32(jS+base.I32_trunc_sat_f64_u(cY))))
		ag = base.B2i32(jT != jR)
		goto J
	}
	if cs == 4 {
		ag = base.F64_ne(cY, float64(0))
		goto J
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(cY) != 0)
	goto J
ck:
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qd
	jV = Fn1862(m, b+1104, b+1088)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV != -1 {
		goto f
	}
	goto cl
cm:
	x6 = *(*float64)(unsafe.Add(a, uint32(dj)))
	bd = base.I32_trunc_sat_f64_u(x6)
	if dk == bd {
		D = 1
		goto l
	}
	jX = 0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = be + bd
	jY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if jY != dl {
		goto cz
	}
	if ff == 195 {
		goto cA
	}
	jZ = Fn1848(m, dk, bd, dl)
	a = m.M
	D = jZ
	goto l
cz:
	D = jX
	goto l
cA:
	j0 = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	j2 = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	j3 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	D = base.B2i32(j0 == j1) & base.B2i32(j2 == j3)
	goto l
cn:
	Fn1758(m, 42, 67216)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = fk
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qs
	fl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fk
	Fn1037(m, b+4720, b+960, b+944)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto cq
co:
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qp
	Fn1167(m, b+7136, b+976)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fj
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = qq
	if fj != 1 {
		goto cB
	}
	goto cp
at:
	ft = 4680406044919201792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ft
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = fu
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fu
	Fn941(m, b+7136, b+752, b+736, 875467528, 1141464)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = fv
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = qP
	E = base.I32_wrap_i64(fv)
	switch E + -58 {
	case 0, 9:
		goto cC
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aw
	default:
	}
	if E != 195 {
		goto aw
	}
cC:
	fw = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = fw
	fx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fx
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fx
	Fn1068(m, b+7136, b+720, b+704)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = qT
cD:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	if ko != 58 {
		goto cE
	}
	fC = 4680406044919201792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = fC
	fD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = fD
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q7
	Fn1051(m, b+7136, b+592, b+576, 875467528, b+560, 1)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = q9
cF:
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = rh
	kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if kr == 58 {
		goto cG
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = rj
cH:
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = rt
	goto I
ct:
	if aN == 0 {
		goto I
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qM
	bg = b + 768
	ct = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	if ct != 1 {
		goto cI
	}
	hV = *(*float64)(unsafe.Add(a, uint32(bg)))
	hW = float64(0)
	ah = base.F64_gt(hV, hW) | base.F64_lt(hV, hW)
K:
	if ah == 0 {
		goto I
	}
	goto at
cI:
	cZ = *(*float64)(unsafe.Add(a, uint32(bg)))
	if ct&-129 == 67 {
		kh = 0
		ki = *(*int32)(unsafe.Add(a, _consts[4]))
		kj = *(*int32)(unsafe.Add(a, uint32(ki+base.I32_trunc_sat_f64_u(cZ))))
		ah = base.B2i32(kj != kh)
		goto K
	}
	if ct == 4 {
		ah = base.F64_ne(cZ, float64(0))
		goto K
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0)
	goto K
aw:
	if E < 6 {
		goto L
	}
	if E != 7 {
		goto cJ
	}
	yd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	if base.I32_trunc_sat_f64_u(yd) == 0 {
		goto L
	}
cJ:
	if E|128 == 195 {
		goto L
	}
	fy = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fy
	fz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = fz
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fz
	Fn795(m, b+7136, b+688, b+672)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = qX
cK:
	fA = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = fA
	fB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = fB
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fB
	Fn740(m, b+7136, b+656, b+640)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = q3
	goto cD
L:
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = qZ
	goto cK
cE:
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rd
	Fn529(m, b+7136, b+624, 82504, b+608, 1141536, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rf
	goto cF
cG:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rl
	t = b + 544
	ks = m.G0
	g = ks - 32
	m.G0 = g
	kt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kt != 58 {
		bh = t
		goto cL
	}
	rm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = rp
	do = g + 16
	Fn1847(m, do, g)
	a = m.M
	bh = do
cL:
	rq = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = rr
	m.G0 = g + 32
	goto cH
au:
	if cu != 1 {
		goto cM
	}
	if fi == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = 1
		ye = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
		yf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_add(ye, yf)
		goto av
	}
cM:
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rG
	Fn1037(m, b+7136, b+464, b+448)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = rI
	goto av
cv:
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rS
	Fn529(m, b+7136, b+432, 82504, b+416, 1141680, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rU
	goto cw
bK:
	kH = Fn1760(m, ds, 72)
	a = m.M
	F = kH
	goto bL
bM:
	kN = Fn1760(m, dw, 7)
	a = m.M
	al = kN
	goto bN
bO:
	dz = dx
	goto bP
bQ:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(dA)
	goto bV
bX:
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sB
	Fn1867(m, b+4848, b+144, 82784, 1141824)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sF
	Fn1179(m, b+7136, b+128, b+112)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto d
bW:
	yk = *(*float64)(unsafe.Add(a, uint32(dE)))
	bq = base.I32_trunc_sat_f64_u(yk)
	if dF == bq {
		H = 1
		goto k
	}
	k3 = 0
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = br + bq
	k4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if k4 != dG {
		goto cN
	}
	if fL == 195 {
		goto cO
	}
	k5 = Fn1848(m, dF, bq, dG)
	a = m.M
	H = k5
	goto k
cN:
	H = k3
	goto k
cO:
	k6 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	k7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[279])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	k9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[279])))
	H = base.B2i32(k6 == k7) & base.B2i32(k8 == k9)
	goto k
bq:
	lh = Fn1760(m, dI, 72)
	a = m.M
	I = lh
	goto br
bs:
	ln = Fn1760(m, dM, 7)
	a = m.M
	aq = ln
	goto bt
bu:
	dP = dN
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(dQ)
	goto bB
ax:
	lJ = 2
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[6]))))
	bB = dU * 12
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7])))
	lK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[8])))
	if uint32(lK) <= uint32(at) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7]))) = at + dV
	lL = *(*int32)(unsafe.Add(a, _consts[9]))
	lM = 72
	*(*uint8)(unsafe.Add(a, uint32(lL+int32(uint32(at)>>4)))) = uint8(lM)
	v = at
cQ:
	dW = 0
	lO = *(*int32)(unsafe.Add(a, _consts[4]))
	au = lO + v
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = lJ
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(au))) = dW
	te = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = tf
	Fn1867(m, b+7136, b+2272, 71168, 1139808)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fW
	Fn1834(m, v, 0, b+2256)
	a = m.M
	tg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = th
	Fn1867(m, b+7136, b+2240, 71256, 1139880)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fY
	Fn1834(m, v, 1, b+2224)
	a = m.M
	h1 = base.F64_convert_i32_u(v)
	cw = 72
	goto bD
al:
	s7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s8
	Fn1867(m, b+7136, b+2304, 71168, 1139664)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = fU
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = s9
	if fU&4294967167 == 67 {
		goto ax
	}
	ta = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tb
	Fn1867(m, b+7136, b+2288, 71256, 1139736)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = fV
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = tc
	if fV&4294967167 == 67 {
		goto ax
	}
	goto w
bC:
	if fT == 0 {
		goto w
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = s6
	bA = b + 2320
	cv = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if cv != 1 {
		goto cR
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(bA)))
	h0 = float64(0)
	as = base.F64_gt(hZ, h0) | base.F64_lt(hZ, h0)
M:
	if as == 0 {
		goto w
	}
	goto al
cR:
	c0 = *(*float64)(unsafe.Add(a, uint32(bA)))
	if cv&-129 == 67 {
		lE = 0
		lF = *(*int32)(unsafe.Add(a, _consts[4]))
		lG = *(*int32)(unsafe.Add(a, uint32(lF+base.I32_trunc_sat_f64_u(c0))))
		as = base.B2i32(lG != lE)
		goto M
	}
	if cv == 4 {
		as = base.F64_ne(c0, float64(0))
		goto M
	}
	as = base.B2i32(base.I32_trunc_sat_f64_u(c0) != 0)
	goto M
cP:
	lN = Fn1760(m, dV, 72)
	a = m.M
	v = lN
	goto cQ
af:
	mb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mb == 0 {
		goto cS
	}
	tS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tT
	goto b
a7:
	if cz == 0 {
		goto ag
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = tR
	bC = b + 3808
	cA = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	if cA != 1 {
		goto cT
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(bC)))
	h5 = float64(0)
	av = base.F64_gt(h4, h5) | base.F64_lt(h4, h5)
N:
	if av == 0 {
		goto ag
	}
	goto af
cT:
	c1 = *(*float64)(unsafe.Add(a, uint32(bC)))
	if cA&-129 == 67 {
		l8 = 0
		l9 = *(*int32)(unsafe.Add(a, _consts[4]))
		ma = *(*int32)(unsafe.Add(a, uint32(l9+base.I32_trunc_sat_f64_u(c1))))
		av = base.B2i32(ma != l8)
		goto N
	}
	if cA == 4 {
		av = base.F64_ne(c1, float64(0))
		goto N
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(c1) != 0)
	goto N
cS:
	f8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto b
ah:
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = t4
	Fn1867(m, b+7136, b+3696, 80184, 1138584)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = gd
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = 0
	ge = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = ge
	if gd != ge {
		goto cU
	}
	yt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if base.F64_gt(yt, float64(0)) == 0 {
		goto e
	}
cV:
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	if ua&4294967167 == 67 {
		goto e
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = uc
	dX = b + 3648
	dY = 91448
	dZ = 4
	gf = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	if gf&-129 == 67 {
		goto cW
	}
	K = 0
m:
	if K == 0 {
		goto e
	}
	ud = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ui
	Fn270(m, b+4896, l1, b+3632, b+3616, b+3600)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	if mt == 0 {
		goto cX
	}
	gg = 4680246615733174272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = gg
	gh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gh
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = uk
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = gh
	Fn807(m, b+7136, b+3584, b+3568, 914141616)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = um
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if base.I32_wrap_i64(gi) != 72 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 1
	yv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	mv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(yv))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = base.F64_convert_i32_u(mv)
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = 1
	yw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = base.F64_add(yw, float64(2))
c0:
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	if us == 1 {
		d0 = b + 5024
		goto c1
	}
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = uu
	Fn489(m, b+4624, b+3504)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	d0 = b + 4624
c1:
	yx = *(*float64)(unsafe.Add(a, uint32(d0)))
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	if uv == 1 {
		d1 = b + 4880
		goto c2
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ux
	Fn489(m, b+4608, b+3488)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	d1 = b + 4608
c2:
	yy = *(*float64)(unsafe.Add(a, uint32(d1)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_sub(yx, yy)
	gm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = gm
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = uz
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gm
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = uA
	Fn529(m, b+7136, b+3472, 80184, b+3456, 1138656, 1)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = uC
	yz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if base.F64_ge(yz, float64(0)) == 0 {
		goto e
	}
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = uE
	Fn1867(m, b+7136, b+3440, 80472, 1138728)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = gn
	Fn1867(m, b+7136, b+3424, 91400, 1138800)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = f
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	yA = *(*float64)(unsafe.Add(a, uint32(d)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = gq
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gs
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = uH
	Fn1162(m, b+7136, b+3408, b+3392, b+3376)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = uJ
	Fn1867(m, b+4864, b+3360, 82520, 1138872)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = cC
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = uK
	if 1 < uint64(cC+-1) {
		goto c3
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	ib = float64(0)
	if base.F64_gt(ia, ib)|base.F64_lt(ia, ib) == 1 {
		goto ay
	}
O:
	gD = 4680407144430829568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = gD
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = gE
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gE
	Fn941(m, b+7136, b+3104, b+3088, -1680793981, 1139088)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cE
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = vp
	d3 = base.I32_wrap_i64(cE)
	switch d3 + -58 {
	case 0, 9:
		goto c4
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto az
	default:
	}
	if d3 != 195 {
		goto az
	}
c4:
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = vt
	Fn1068(m, b+7136, b+3072, b+3056)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = vv
aA:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if mV != 58 {
		goto c5
	}
	gF = 4680407144430829568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = gF
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = gG
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = vD
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gG
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = vF
	Fn1051(m, b+7136, b+2976, b+2960, -1680793981, b+2944, 1)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = vH
c6:
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = vP
	mY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	if mY == 58 {
		goto c7
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vR
c8:
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = v1
	goto d
a8:
	if aQ == 0 {
		goto e
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = t2
	bD = b + 3712
	cB = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	if cB != 1 {
		goto c9
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(bD)))
	h9 = float64(0)
	aw = base.F64_gt(h8, h9) | base.F64_lt(h8, h9)
P:
	if aw == 0 {
		goto e
	}
	goto ah
c9:
	c2 = *(*float64)(unsafe.Add(a, uint32(bD)))
	if cB&-129 == 67 {
		mf = 0
		mg = *(*int32)(unsafe.Add(a, _consts[4]))
		mh = *(*int32)(unsafe.Add(a, uint32(mg+base.I32_trunc_sat_f64_u(c2))))
		aw = base.B2i32(mh != mf)
		goto P
	}
	if cB == 4 {
		aw = base.F64_ne(c2, float64(0))
		goto P
	}
	aw = base.B2i32(base.I32_trunc_sat_f64_u(c2) != 0)
	goto P
cU:
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = t9
	mj = Fn1862(m, b+3680, b+3664)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj != -1 {
		goto e
	}
	goto cV
cW:
	yu = *(*float64)(unsafe.Add(a, uint32(dX)))
	bE = base.I32_trunc_sat_f64_u(yu)
	if dY == bE {
		K = 1
		goto m
	}
	ml = 0
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = bF + bE
	mm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if mm != dZ {
		goto da
	}
	if gf == 195 {
		goto db
	}
	mn = Fn1848(m, dY, bE, dZ)
	a = m.M
	K = mn
	goto m
da:
	K = ml
	goto m
db:
	mo = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	mp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[280])))
	mq = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	mr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[280])))
	K = base.B2i32(mo == mp) & base.B2i32(mq == mr)
	goto m
cX:
	Fn1758(m, 42, 67216)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	gk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = gk
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ur
	gl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gk
	Fn1037(m, b+4880, b+3536, b+3520)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto c0
cY:
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = uo
	Fn1167(m, b+7136, b+3552)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = gj
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = up
	if gj != 1 {
		goto dc
	}
	goto cZ
ay:
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gt
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = uO
	gu = 4680407144430829568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = gt
	Fn941(m, b+4816, b+3328, b+3312, -1680793981, 1138944)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	switch L + -58 {
	case 0, 9:
		goto dd
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aB
	default:
	}
	if L != 195 {
		goto aB
	}
dd:
	gv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = gv
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = uQ
	gw = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gv
	Fn1068(m, b+4800, b+3296, b+3280)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
de:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	if mM != 58 {
		goto df
	}
	gB = 4680407144430829568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = gB
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = gC
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gC
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = u0
	Fn1051(m, b+7136, b+3168, b+3152, -1680793981, b+3136, 1)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = u2
dg:
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = va
	mP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	if mP == 58 {
		goto dh
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vc
di:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = vm
	goto O
c3:
	if cC == 0 {
		goto O
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = uM
	bH = b + 3344
	cD = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if cD != 1 {
		goto dj
	}
	ic = *(*float64)(unsafe.Add(a, uint32(bH)))
	id = float64(0)
	ax = base.F64_gt(ic, id) | base.F64_lt(ic, id)
Q:
	if ax == 0 {
		goto O
	}
	goto ay
dj:
	c3 = *(*float64)(unsafe.Add(a, uint32(bH)))
	if cD&-129 == 67 {
		mF = 0
		mG = *(*int32)(unsafe.Add(a, _consts[4]))
		mH = *(*int32)(unsafe.Add(a, uint32(mG+base.I32_trunc_sat_f64_u(c3))))
		ax = base.B2i32(mH != mF)
		goto Q
	}
	if cD == 4 {
		ax = base.F64_ne(c3, float64(0))
		goto Q
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(c3) != 0)
	goto Q
aB:
	if L < 6 {
		goto R
	}
	if L != 7 {
		goto dk
	}
	yB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.I32_trunc_sat_f64_u(yB) == 0 {
		goto R
	}
dk:
	if L|128 == 195 {
		goto R
	}
	gx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gx
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = uS
	gy = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gx
	Fn795(m, b+4784, b+3264, b+3248)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
dl:
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gz
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = uW
	gA = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gz
	Fn740(m, b+4800, b+3232, b+3216)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto de
R:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = uU
	goto dl
df:
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = u6
	Fn529(m, b+7136, b+3200, 82520, b+3184, 1139016, 1)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = u8
	goto dg
dh:
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ve
	w = b + 3120
	mQ = m.G0
	n = mQ - 32
	m.G0 = n
	mR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mR != 58 {
		bI = w
		goto dm
	}
	vf = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n))) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = vi
	d2 = n + 16
	Fn1847(m, d2, n)
	a = m.M
	bI = d2
dm:
	vj = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vk
	m.G0 = n + 32
	goto di
az:
	if cE != 1 {
		goto dn
	}
	if gi == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = 1
		yC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
		yD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_add(yC, yD)
		goto aA
	}
dn:
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = vz
	Fn1037(m, b+7136, b+3040, b+3024)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = vB
	goto aA
c5:
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = vL
	Fn529(m, b+7136, b+3008, 82520, b+2992, 1139160, 1)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = vN
	goto c6
c7:
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = vT
	x = b + 2928
	mZ = m.G0
	o = mZ - 32
	m.G0 = o
	m0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if m0 != 58 {
		bJ = x
		goto do
	}
	vU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(o))) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vX
	d4 = o + 16
	Fn1847(m, d4, o)
	a = m.M
	bJ = d4
do:
	vY = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = vZ
	m.G0 = o + 32
	goto c8
a9:
	m5 = Fn1760(m, d6, 72)
	a = m.M
	N = m5
	goto ba
ai:
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = gI
	goto bc
bb:
	if gH == 0 {
		goto aj
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = v4
	bL = b + 2912
	cF = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	if cF != 1 {
		goto dp
	}
	ih = *(*float64)(unsafe.Add(a, uint32(bL)))
	ii = float64(0)
	aA = base.F64_gt(ih, ii) | base.F64_lt(ih, ii)
S:
	if aA == 0 {
		goto aj
	}
	goto ai
dp:
	c4 = *(*float64)(unsafe.Add(a, uint32(bL)))
	if cF&-129 == 67 {
		m7 = 0
		m8 = *(*int32)(unsafe.Add(a, _consts[4]))
		m9 = *(*int32)(unsafe.Add(a, uint32(m8+base.I32_trunc_sat_f64_u(c4))))
		aA = base.B2i32(m9 != m7)
		goto S
	}
	if cF == 4 {
		aA = base.F64_ne(c4, float64(0))
		goto S
	}
	aA = base.B2i32(base.I32_trunc_sat_f64_u(c4) != 0)
	goto S
bd:
	ne = Fn1760(m, ea, 7)
	a = m.M
	aC = ne
	goto be
bf:
	ed = eb
	goto bg
bh:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ee)
	goto bm
bo:
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = wC
	Fn1867(m, b+4800, b+2704, 82784, 1139304)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = wG
	Fn1179(m, b+7136, b+2688, b+2672)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = wI
	Fn1867(m, b+4784, b+2656, 91496, 1139376)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = wK
	Fn1867(m, b+4768, b+2640, 91512, 1139448)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = wQ
	Fn1164(m, b+7136, b+2624, b+2608, b+2592)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = wS
	goto bp
bn:
	yI = *(*float64)(unsafe.Add(a, uint32(ei)))
	bS = base.I32_trunc_sat_f64_u(yI)
	if ej == bS {
		P = 1
		goto j
	}
	nu = 0
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	bU = bT + bS
	nv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if nv != ek {
		goto dq
	}
	if gM == 195 {
		goto dr
	}
	nw = Fn1848(m, ej, bS, ek)
	a = m.M
	P = nw
	goto j
dq:
	P = nu
	goto j
dr:
	nx = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[280])))
	nz = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	nA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[280])))
	P = base.B2i32(nx == ny) & base.B2i32(nz == nA)
	goto j
aS:
	nL = Fn1760(m, em, 72)
	a = m.M
	Q = nL
	goto aT
aU:
	nW = Fn1760(m, eq, 7)
	a = m.M
	aH = nW
	goto aV
aW:
	et = er
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(eu)
	goto a3
aC:
	oi = 2
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[6]))))
	b3 = ey * 12
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[7])))
	oj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[8])))
	if uint32(oj) <= uint32(aK) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[7]))) = aK + ez
	ok = *(*int32)(unsafe.Add(a, _consts[9]))
	ol = 72
	*(*uint8)(unsafe.Add(a, uint32(ok+int32(uint32(aK)>>4)))) = uint8(ol)
	y = aK
dt:
	eA = 0
	on = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = on + y
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = oi
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	xD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = xE
	Fn1867(m, b+7136, b+1600, 71168, 1140672)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g3
	Fn1834(m, y, 0, b+1584)
	a = m.M
	xF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xG
	Fn1867(m, b+7136, b+1568, 71256, 1140744)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g5
	Fn1834(m, y, 1, b+1552)
	a = m.M
	in = base.F64_convert_i32_u(y)
	cH = 72
	goto a5
ae:
	xw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xx
	Fn1867(m, b+7136, b+1632, 71168, 1140528)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = g1
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = xy
	if g1&4294967167 == 67 {
		goto aC
	}
	xz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = xA
	Fn1867(m, b+7136, b+1616, 71256, 1140600)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = g2
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = xB
	if g2&4294967167 == 67 {
		goto aC
	}
	goto q
a4:
	if g0 == 0 {
		goto q
	}
	xu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = xv
	b2 = b + 1648
	cG = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	if cG != 1 {
		goto du
	}
	il = *(*float64)(unsafe.Add(a, uint32(b2)))
	im = float64(0)
	aJ = base.F64_gt(il, im) | base.F64_lt(il, im)
T:
	if aJ == 0 {
		goto q
	}
	goto ae
du:
	c5 = *(*float64)(unsafe.Add(a, uint32(b2)))
	if cG&-129 == 67 {
		od = 0
		oe = *(*int32)(unsafe.Add(a, _consts[4]))
		of = *(*int32)(unsafe.Add(a, uint32(oe+base.I32_trunc_sat_f64_u(c5))))
		aJ = base.B2i32(of != od)
		goto T
	}
	if cG == 4 {
		aJ = base.F64_ne(c5, float64(0))
		goto T
	}
	aJ = base.B2i32(base.I32_trunc_sat_f64_u(c5) != 0)
	goto T
ds:
	om = Fn1760(m, ez, 72)
	a = m.M
	y = om
	goto dt
aF:
	g8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g8
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, al, am, an, bX, bY, Q, bZ, ao, b0, b1, R, ap, aq, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ar, as, at, ca, cb, au, j, av, aw, cc int64
	var ax, cd, ce, ay, cf, cg, ch, ci, cj, ck, cl, az, cm, aA, k, aB int64
	var aC, cn, co, cp, cq, cr, aD, l, aE, aF, cs, ct, cu, cv, cw, aG int64
	var n, aH, aI, cx, cy, cz, cA, cB, aJ, o, aK, aL, cC, cD, cE, cF int64
	var cG, aM, p, aN, aO, cH, cI, cJ, cK, cL, aP, q, aQ, aR, cM, cN int64
	var cO, cP, cQ, aS, r, aT, aU, cR, cS, cT, cU, cV, S, cW, aV, x int64
	var cX, cY, cZ, aW, s, c0, c1, c2, f, c3, c4, T, c5, c6, U, c7 int64
	var c8, c9, da, db, dc, dd, de, aX, df, aY, dg, dh, V, aZ, a0, di int64
	var dj, dk, dl, dm, dn int64
	var do, b, dp, W, dq, E, dr, a1, ds, dt, X, du, dv, dw, F, dx int32
	var Y, a2, dy, e, c, t, Z, dz, G, dA, a3, dB, dC, dD, dE, a4 int32
	var dF, dG, dH, dI, dJ, dK, dL, a5, dM, dN, dO, dP, a6, dQ, dR, dS int32
	var dT, a7, dU, dV, dW, dX, a8, dY, dZ, d0, d1, a9, d2, d3, d4, d5 int32
	var ba, d6, d7, d8, d9, bb, ea, H, u, eb, g, bc, ec, aa, bd, be int32
	var ab, bf, bg, ed, ee, ef, h, eg, eh, bh, ei, ej, bi, ek, el, bj int32
	var em, en, bk, bl, bm, ac, I, eo, ep, eq, ad, ae, er, es, et, J int32
	var eu, af, bn, ev int32
	var bo, bp, bq, br, ag, ew, ex, ey, ez, eA, eB, bs, v, eC, K, L float64
	var bt, N, bu, bv, bw, ah, bx, by, eD, y, z, A, B, C, bz, bA float64
	var D, bB, eE, ai, bC, bD, i, bE, bF, bG, O, P, eF, eG, bH, bI float64
	var bJ, eH, eI, bK, bL, bM, bN, aj, bO, w, bP, eJ, bQ, eK, bR, bS float64
	var bT, bU, bV, bW, ak, eL, eM float64
	_ = ec
	d = 0
	do = m.G0
	b = do - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dp != 0 {
		goto w
	}
	W = b + 768
	dq = m.G0
	E = dq - 16
	m.G0 = E
	dr = *(*int32)(unsafe.Add(a, _consts[281]))
	a1 = Fn558(m, dr, 1, E+8)
	a = m.M
	if a1 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[282])) = a1
y:
	m.G0 = E + 16
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dt = base.I32_div_s(ds, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bY), float64(1000)), base.F64_convert_i32_s(dt))
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	Fn571(m, b+688, b+80)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(Q) < uint64(ao+-1) {
		goto z
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto q
	}
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
A:
	m.G0 = b + 784
	return
w:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	ey = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(ey)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK != 0 {
		goto D
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	if base.I32_wrap_i64(aC) != 1 {
		goto E
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
F:
	v = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dN) < 2 {
		goto G
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(dO) {
		goto H
	}
G:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	if base.I32_wrap_i64(aF) != 1 {
		goto I
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
J:
	eC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	K = float64(0)
	if t < 3 {
		y = float64(1)
		z = K
		A = K
		B = K
		C = K
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dR) < 3 {
		goto K
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(dS) {
		goto L
	}
K:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aG
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	if base.I32_wrap_i64(aI) != 1 {
		goto M
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
N:
	L = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 3 {
		goto O
	}
	bt = float64(0)
	bu = bt
	bv = bt
P:
	bw = float64(0)
	y = L
	z = bu
	A = bv
	B = bw
	C = bw
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	cW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	H = b + 768
	u = b + 368
	eb = m.G0
	g = eb - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aV == S {
		goto Q
	}
	bz = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(H))) = bz
	if aV != 1 {
		goto S
	}
	bA = *(*float64)(unsafe.Add(a, uint32(u)))
	x = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	cX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cZ
	bc = Fn1863(m, g+16, g)
	a = m.M
	if bc != 2 {
		h = bc
		goto c
	}
	ec = base.B2i32(base.I32_wrap_i64(x) == 2)
	if base.I32_wrap_i64(x) == 2 {
		goto T
	}
	D = bA
U:
	if base.I32_wrap_i64(x) == 2 {
		goto V
	}
	aW = x
W:
	aa = base.I32_wrap_i64(aW)
	bd = aa & -129
	if bd != 67 {
		goto r
	}
	if aa != 1 {
		goto r
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto X
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	if h != 0 {
		goto Y
	}
	bB = float64(1)
Z:
	*(*float64)(unsafe.Add(a, uint32(H))) = bB
S:
	m.G0 = g + 32
	eE = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(eE, float64(0)) != 0 {
		bG = math.Float64frombits(uint64(0x7ff8000000000000))
		goto aa
	}
	ai = float64(0)
	if base.F64_gt(v, ai)|base.F64_lt(v, ai) != 1 {
		i = ai
		goto n
	}
	if base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ab
	}
	i = v
n:
	if base.F64_le(i, float64(99)) != 0 {
		goto ac
	}
	bE = i
ad:
	if base.F64_ge(i, float64(0)) != 0 {
		goto ae
	}
	bF = i
af:
	bG = bF
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = eC
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	Fn574(m, b+768, b+352, b+336, b+320)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = B
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	O = *(*float64)(unsafe.Add(a, uint32(b)+768))
	T = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c6
	Fn970(m, b+768, b+304, b+288, b+272, b+256)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+776))
	P = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bh = 1
	if base.I32_wrap_i64(T) != bh {
		bi = bh
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	if T != 1 {
		goto ah
	}
	bH = O
	bI = O
ai:
	bJ = base.F64_sub(bI, bH)
	bi = base.F64_ne(bJ, bJ)
ag:
	if base.I32_wrap_i64(U) != 1 {
		bj = 1
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	if U != 1 {
		goto ak
	}
	bK = P
	bL = P
al:
	bM = base.F64_sub(bL, bK)
	bj = base.F64_ne(bM, bM)
aj:
	bN = math.Float64frombits(uint64(0x7ff8000000000000))
	if bj|bi != 0 {
		w = bN
		goto s
	}
	aj = base.F64_add(base.F64_mul(O, float64(8.64e+07)), P)
	bO = base.F64_sub(aj, aj)
	if base.F64_ne(bO, bO) != 0 {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto s
	}
	w = aj
s:
	bP = base.F64_sub(w, w)
	if base.F64_ne(bP, bP) != 0 {
		bQ = bN
		goto am
	}
	eJ = Fn1753(m, w, 0)
	a = m.M
	bQ = base.F64_sub(w, eJ)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bQ
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	df = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	Fn841(m, b+768, b+176)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
an:
	eK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bR = eK
ao:
	en = 1
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[283])))
	bl = 10
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(en)%32))+uint32(_consts[6]))))
	ac = bk * 12
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	if uint32(eo) <= uint32(I) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = I + bm
	ep = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(I)>>4)))) = uint8(bl)
	ad = I
aq:
	*(*float64)(unsafe.Add(a, uint32(e+ad))) = bR
	bS = base.F64_convert_i32_u(ad)
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aY+-1) {
		goto ar
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto t
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = bS
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	al = *(*int64)(unsafe.Add(a, uint32(E)+8))
	am = 1000000000
	an = base.I64_div_u_s(al, am)
	*(*int64)(unsafe.Add(a, uint32(W))) = an
	bX = al - an*am
	*(*uint32)(unsafe.Add(a, uint32(W)+8)) = uint32(bX)
	goto y
q:
	ew = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ew) == 57224 {
		goto b
	}
	ap = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn807(m, b+768, b+48, b+32, 132808088)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if Y&-129 == 67 {
		goto b
	}
	if Y < 6 {
		goto b
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a2 = 0
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ex) != a2) == a2 {
		goto b
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn816(m, b+736, b+16, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
z:
	if ao == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	X = b + 64
	R = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if R != 1 {
		goto as
	}
	bq = *(*float64)(unsafe.Add(a, uint32(X)))
	br = float64(0)
	F = base.F64_gt(bq, br) | base.F64_lt(bq, br)
o:
	if F == 0 {
		goto b
	}
	goto q
as:
	ag = *(*float64)(unsafe.Add(a, uint32(X)))
	if R&-129 == 67 {
		du = 0
		dv = *(*int32)(unsafe.Add(a, _consts[4]))
		dw = *(*int32)(unsafe.Add(a, uint32(dv+base.I32_trunc_sat_f64_u(ag))))
		F = base.B2i32(dw != du)
		goto o
	}
	if R == 4 {
		F = base.F64_ne(ag, float64(0))
		goto o
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto o
a:
	return
C:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dD != 0 {
		goto at
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = au
i:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cc
	if base.I32_wrap_i64(aw) != 10 {
		goto au
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+704))
	eA = *(*float64)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ez))))
	bs = eA
av:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bs
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	cm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	Fn841(m, b+768, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto an
B:
	Z = b + 768
	dz = m.G0
	G = dz - 16
	m.G0 = G
	dA = *(*int32)(unsafe.Add(a, _consts[281]))
	a3 = Fn558(m, dA, 1, G+8)
	a = m.M
	if a3 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[282])) = a3
ax:
	m.G0 = G + 16
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dC = base.I32_div_s(dB, int32(1000000))
	bR = base.F64_add(base.F64_mul(base.F64_convert_i64_s(cb), float64(1000)), base.F64_convert_i32_s(dC))
	goto ao
aw:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0
	ar = *(*int64)(unsafe.Add(a, uint32(G)+8))
	as = 1000000000
	at = base.I64_div_u_s(ar, as)
	*(*int64)(unsafe.Add(a, uint32(Z))) = at
	ca = ar - at*as
	*(*uint32)(unsafe.Add(a, uint32(Z)+8)) = uint32(ca)
	goto ax
at:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+dE)))
	if j == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		goto i
	}
	if j&4398046511104 != 0 {
		a4 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
au:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ce
	ay = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	Fn795(m, b+672, b+560, b+544)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if cf&4294967167 != 67 {
		goto ay
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	Fn572(m, b+768, b+512)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
u:
	eB = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bs = eB
	goto av
ay:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dH == 1 {
		ci = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
		goto u
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	Fn477(m, b+768, b+528)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto u
D:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+dL)))
	if k == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		a5 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
E:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	Fn477(m, b+768, b+480)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto F
H:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dP)+8))
	if l == 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		a6 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
I:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cw
	Fn477(m, b+768, b+464)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto J
L:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dT)+16))
	if n == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
		goto h
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		a7 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
M:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	Fn477(m, b+768, b+448)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto N
az:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dZ) < 5 {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(d0) {
		goto aB
	}
aA:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aM
j:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	cH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	if base.I32_wrap_i64(aO) != 1 {
		goto aC
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cJ
aD:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 5 {
		goto aE
	}
	bx = float64(0)
	y = L
	z = bx
	A = N
	B = ah
	C = bx
	goto g
O:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dV) < 4 {
		goto aF
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(dW) {
		goto aG
	}
aF:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
k:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aL
	cC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	if base.I32_wrap_i64(aL) != 1 {
		goto aH
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
aI:
	N = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 5 <= uint32(t) {
		goto az
	}
	bu = float64(0)
	bv = N
	goto P
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dX)+24))
	if o == 0 {
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
		goto k
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
		goto k
	}
	if o&4398046511104 != 0 {
		a8 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aH:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	Fn477(m, b+768, b+432)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aI
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+d1)+32))
	if p == 0 {
		aN = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aN
		goto j
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
		goto j
	}
	if p&4398046511104 != 0 {
		a9 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
aC:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cL
	Fn477(m, b+768, b+416)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aD
aE:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d3) < 6 {
		goto aJ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(d4) {
		goto aK
	}
aJ:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aP
l:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	cM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cM
	if base.I32_wrap_i64(aR) != 1 {
		goto aL
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
aM:
	by = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 7 <= uint32(t) {
		goto aN
	}
	y = L
	z = by
	A = N
	B = ah
	C = float64(0)
	goto g
aK:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+d5)+40))
	if q == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aQ
		goto l
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
		goto l
	}
	if q&4398046511104 != 0 {
		ba = b + 768
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aL:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	Fn477(m, b+768, b+400)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aM
aN:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d7) < 7 {
		goto aO
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(d8) {
		goto aP
	}
aO:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aS
m:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	cR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cR
	if base.I32_wrap_i64(aU) != 1 {
		goto aQ
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
aR:
	eD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = L
	z = by
	A = N
	B = ah
	C = eD
	goto g
aP:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+d9)+48))
	if r == 0 {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
		goto m
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
		goto m
	}
	if r&4398046511104 != 0 {
		bb = b + 768
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aQ:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cV
	Fn477(m, b+768, b+384)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto aR
Q:
	bz = float64(1)
	goto R
T:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bA))
	goto U
v:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+bg)))
	h = base.B2i32(ef == ed)
	goto c
r:
	ab = 0
	if aa != 1 {
		h = ab
		goto c
	}
	if bd != 67 {
		h = ab
		goto c
	}
	if base.F64_ne(D, float64(0)) != 0 {
		h = ab
		goto c
	}
	bf = base.I32_trunc_sat_f64_u(D)
	if bf != 0 {
		bg = bf
		goto v
	}
	h = 1
	goto c
V:
	aW = 1
	goto W
X:
	be = base.I32_trunc_sat_f64_u(D)
	if be != 0 {
		bg = be
		goto v
	}
	h = 1
	goto c
Y:
	bB = float64(0)
	goto Z
ab:
	bC = float64(0)
	bD = base.F64_trunc(v)
	if base.F64_eq(bD, bC) != 0 {
		i = bC
		goto n
	}
	i = bD
	goto n
ac:
	bE = base.F64_add(i, float64(1900))
	goto ad
ae:
	bF = bE
	goto af
ah:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	Fn489(m, b+768, b+240)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = da
	eF = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn489(m, b+752, b+224)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bH = eG
	bI = eF
	goto ai
ak:
	db = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dc
	Fn489(m, b+768, b+208)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	eH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn489(m, b+752, b+192)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bK = eI
	bL = eH
	goto al
ap:
	eq = Fn1760(m, bm, bl)
	a = m.M
	ad = eq
	goto aq
t:
	eL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eL) == 57224 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bS
	aZ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn807(m, b+768, b+144, b+128, 132808088)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if af&-129 == 67 {
		goto d
	}
	if af < 6 {
		goto d
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bn = 0
	if base.B2i32(af != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eM) != bn) == bn {
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	Fn816(m, b+736, b+112, b+96)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto d
ar:
	if aY == 0 {
		goto d
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	ae = b + 160
	V = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if V != 1 {
		goto aS
	}
	bV = *(*float64)(unsafe.Add(a, uint32(ae)))
	bW = float64(0)
	J = base.F64_gt(bV, bW) | base.F64_lt(bV, bW)
p:
	if J == 0 {
		goto d
	}
	goto t
aS:
	ak = *(*float64)(unsafe.Add(a, uint32(ae)))
	if V&-129 == 67 {
		er = 0
		es = *(*int32)(unsafe.Add(a, _consts[4]))
		et = *(*int32)(unsafe.Add(a, uint32(es+base.I32_trunc_sat_f64_u(ak))))
		J = base.B2i32(et != er)
		goto p
	}
	if V == 4 {
		J = base.F64_ne(ak, float64(0))
		goto p
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto p
}
func Fn1827(m *base.Module, l0 int64) {
	b := m.M
	var e, c, a, f, g, d, h int32
	_ = h
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a))) = l0
	f = *(*int32)(unsafe.Add(b, _consts[284]))
	g = m.G0
	d = g - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	h = Fn1717(m, f, 33562071, a)
	b = m.M
	m.G0 = d + c
	base.Wasm_trap_unreachable()
	for {
	}
}
