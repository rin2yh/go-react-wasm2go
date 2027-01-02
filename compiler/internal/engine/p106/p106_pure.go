package p106

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p105"
	"unsafe"
)

func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bQ, b, bR, bS, bT, f, e, d, bU, bV, bW, C, bX, bY, bZ, b0 int32
	var D, b1, b2, b3, b4, E, b5, b6, b7, b8, F, b9, ca, cb, cc, G int32
	var cd, ce, cf, cg, ch, ci, H, I, cj, ck, cl, cm, J, cn, co, cp int32
	var cq, cr, K, cs, ct, cu, L, cv, cw, cx, cy, cz, cA, cB, N, O int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, P, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var Q, R, c7, c8, c9, S, T, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var c, dL, dM, U, dN, dO, V, dP, dQ, dR, dS, dT, W, dU, dV, X int64
	var Y, dW, dX, Z, aa, dY, dZ, ab, d0, d1, ac, ad, d2, d3, ae, d4 int64
	var d5, q, d6, af, d7, d8, ag, d9, ea, ah, ai, eb, ec, ed, ee, ef int64
	var aj, eg, eh, ak, ei, ej, al, ek, el, em, am, en, eo, an, ep, eq int64
	var ao, er, ap, es, et, aq, eu, ev, ar, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, i, eG, eH, eI, eJ, eK, eL, eM, eN, eO, as, at, r int64
	var eP, eQ, eR, eS, eT, eU, au, eV, eW, eX, av, aw, eY, eZ, j, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, ax, e9, fa, fb, fc, fd, fe, ff int64
	var ay, az, aA, fg, fh, aB, aC, fi, fj, fk, fl, fm, fn, fo, aD, aE int64
	var aF, fp, fq, aG, aH, fr, fs, ft, fu, fv, fw, fx, aI, aJ, aK, fy int64
	var fz, aL, aM, fA, fB, fC, fD, fE, fF, fG, aN, aO, aP, fH, fI, fJ int64
	var fK, fL, fM, fN, s, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, aR int64
	var fX, fY, aS, aT, aU, fZ, f0, aV, f1, f2, f3, f4, f5, f6, f7, aW int64
	var aX, aY, f8, f9, aZ, ga, gb, a0, gc, gd, ge, gf, gg, a1, a2, t int64
	var gh, a3, gi, gj, gk, k, a4, a5, gl, gm, gn, gp, a6, gq, gr, gs int64
	var gt, a7, a8, gu, gv, a9, ba, gw, gx, gy, l, bb, bc, gz, gA, gB int64
	var gC, gD, gE, gF, gG, gH, bd, be, bf, bg, gI, gJ, gK, bh, bi, bj int64
	var gL, gM, gN, gO, bk, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, bl, bm, u, hl, hm, hn, ho, bn, hp, hq, hr int64
	var hs, bo, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, bp, bq, v, hQ, hR, hS, hT int64
	var br, hU, hV, hW, bs, bt, bu, hX, hY, hZ, h0, g, h1, n, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, o, it, iu, iv, iw, bv, bw, w int64
	var ix, iy, iz, iA, bx, iB, iC, iD, iE, h, iF, p, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, by, bz, x, i2, i3, i4, i5 int64
	var i6, bA, bB, bC, bD, i7, i8, i9, bE, bF, bG, ja, jb, jc, bH, jd float64
	var bI, je, jf, jg, bJ, bK, bL, bM, bN, bO, y, z, bP, A, B float64
	bQ = m.G0
	b = bQ - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bR-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
g:
	c = 0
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
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dM
	Fn10157(m, b+3552, b+1872, 125304, 5762688)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i6)
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bU + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695368267869454336
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bM
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = br
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hW
	Fn10157(m, b+5616, b+704, 747848, 5763192)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn388(m, b+3392, l1, b+688)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto i
	}
j:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iE
	Fn10157(m, b+5616, b+528, 747848, 5763480)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iF
	if h == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		p = h
		B = A
		goto k
	}
M:
	p = 67
	B = float64(828408)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iH
O:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iM&4294967167 != 67 {
		goto P
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iO
Q:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iU
	Fn10157(m, b+3472, b+480, 724936, 5763552)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iW
	Fn9896(m, b+3456, b+464)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iX&4294967167 != 67 {
		goto R
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iZ
l:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bz
	x = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695362976469745664
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695363938542419968
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695364075981373440
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bM = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bJ
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gK
	Fn10157(m, b+5616, b+1040, 747848, 5763696)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	Fn388(m, b+3344, l1, b+1024)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bj+-1) {
		goto S
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto o
	}
p:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hs
	Fn10157(m, b+5616, b+864, 747848, 5763984)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bo
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ht
	if bo&4294967167 != 67 {
		goto T
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hv
U:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hA&4294967167 != 67 {
		goto V
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hC
W:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hI
	Fn10157(m, b+3488, b+816, 725136, 5764056)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hK
	Fn9896(m, b+3472, b+800)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hL&4294967167 != 67 {
		goto X
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hN
Y:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bq
	v = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695364419578757120
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695363938542419968
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695364075981373440
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bJ = float64(127448)
	goto n
d:
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	jg = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gy
	Fn10157(m, b+3488, b+368, 473728, 5763048)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	bb = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gC
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gD&4294967167 != 67 {
		goto Z
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gF
aa:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = be
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695362357994455040
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4695362564152885248
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gh
	a3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gi
	je = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = je
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gk
	Fn10157(m, b+3424, b+1696, 212688, 5764992)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a4 = 4694796659261964288
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a4
	a5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a4
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gp
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jf
	if a6&4294967167 != 67 {
		goto ab
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gr
ac:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695367580674686976
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gv
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	t = 67
	bI = float64(828960)
	goto r
ad:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gb
	Fn10157(m, b+5616, b+1568, 747848, 5765136)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a0
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gc
	if a0&4294967167 != 67 {
		goto ae
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ge
af:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695368474027884544
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aY
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f9
	aZ = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	c4 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c4 != 0 {
		goto ad
	}
	goto b
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695367992991547392
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f7
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aV
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f1 != aV {
		goto ai
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jd, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f0
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto u
w:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aT
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695366962199396352
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695367168357826560
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fY
	Fn9072(m, b+5616, b+1488)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto w
al:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fh
	Fn10157(m, b+5616, b+1376, 444352, 5764272)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cK = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cK == 0 {
		goto am
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fj
	Fn10157(m, b+3520, b+1344, 722640, 5764344)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fk&4294967167 != 67 {
		goto an
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fm
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695364694456664064
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695365381651431424
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695364694456664064
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695364969334571008
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ff
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto x
e:
	bJ = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fd
	cH = Fn10003(m, b+1056)
	a = m.M
	if cH != 0 {
		goto q
	}
	goto e
f:
	bM = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	cG = Fn10003(m, b+720)
	a = m.M
	if cG != 0 {
		goto m
	}
	goto f
as:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	Fn10157(m, b+3536, b+400, 473728, 5762904)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cz != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cA = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	bE = base.F64_convert_i32_u(cA)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bE
	bG = bE
au:
	if base.F64_eq(bG, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eC
	L = e + l1
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eD
	i8 = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = i8
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	Fn10157(m, b+3472, b+64, 45304, 5762832)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eK&4294967167 != 67 {
		goto av
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eM
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	r = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695361395921780736
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695361670799687680
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4695361945677594624
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = r
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	Fn9072(m, b+5616, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cq
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	es = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = et
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cs = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cs == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	Fn10157(m, b+5616, b+1824, 747848, 5765064)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ew
	if ar&4294967167 != 67 {
		goto ah
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ey
	goto t
K:
	if f != 195 {
		goto aA
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cl
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	en = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eo
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cn = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cn == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eq
	Fn10157(m, b+5616, b+1760, 212688, 5764920)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = er
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cp = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i7))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cp)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ch
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eh
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cj = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cj == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ej
	Fn10157(m, b+5616, b+1504, 748272, 5764848)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ek
	if al&4294967167 != 67 {
		goto ak
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = em
	goto w
I:
	if f != 195 {
		goto aE
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cb
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d8
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	cd = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cd == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ea
	Fn10157(m, b+5616, b+1440, 444352, 5764128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	cf = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cf == 0 {
		goto al
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ec
	Fn10157(m, b+3520, b+1408, 142880, 5764200)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ed&4294967167 != 67 {
		goto ap
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ef
	goto x
E:
	if f != 195 {
		goto aG
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b7
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d3
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	b9 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b9 == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d5
	Fn10157(m, b+5616, b+1072, 723208, 5763624)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d6
	if 1 < uint64(q+-1) {
		goto aq
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b3
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dZ
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b5 = Fn10130(m, b+768, b+752)
	a = m.M
	if b5 == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d1
	Fn10157(m, b+3536, b+736, 723208, 5763120)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bZ
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b1 = Fn10130(m, b+432, b+416)
	a = m.M
	if b1 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dX
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b2 = Fn10130(m, b+160, b+144)
	a = m.M
	if b2 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695368267869454336
	goto c
G:
	if f != 195 {
		goto aM
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bV
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	bX = Fn10130(m, b+128, b+112)
	a = m.M
	if bX == 0 {
		goto b
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	Fn10157(m, b+3536, b+96, 232304, 5762760)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dR&4294967167 != 67 {
		goto ax
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dT
	goto z
aM:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bW
	goto aN
aK:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b0
	goto aL
aI:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b4
	goto aJ
aG:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b8
	goto aH
aE:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cc
	goto aF
aC:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ci
	goto aD
aA:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cm
	goto aB
ay:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cr
	goto az
av:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eO
	Fn9072(m, b+5616, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	ja = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eX
	Fn10157(m, b+3456, b+272, 473728, 5762976)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e4&4294967167 != 67 {
		goto aO
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e6
aP:
	ax = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4695362151836024832
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e9
	jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695361395921780736
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bF) != 1 {
		goto d
	}
	goto y
at:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eU
	Fn9872(m, b+3520, b+384)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bG = bF
	goto au
aO:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	Fn9072(m, b+5616, b+176)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aP
am:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	Fn10157(m, b+5616, b+1312, 444352, 5764416)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cO = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cO == 0 {
		goto aR
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fs
	Fn10157(m, b+3520, b+1280, 206696, 5764488)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ft&4294967167 != 67 {
		goto aS
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fv
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695364694456664064
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695365793968291840
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fo
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ao
aR:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
	Fn10157(m, b+5616, b+1248, 444352, 5764560)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cS = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cS == 0 {
		goto aU
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fB
	Fn10157(m, b+3520, b+1216, 137896, 5764632)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fC&4294967167 != 67 {
		goto aV
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695366137565675520
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695366481163059200
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fx
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fH
	jc = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jc
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fJ
	Fn10157(m, b+3504, b+1184, 444352, 5764704)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fN
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto A
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bH
aY:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fS&4294967167 != 67 {
		goto aZ
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fU
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695366824760442880
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fG
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aW
A:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fP
	Fn10157(m, b+3472, b+1136, 444352, 5764776)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fR
	goto aY
aZ:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fW
	Fn9072(m, b+5616, b+1120)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto a0
v:
	t = 195
	bI = float64(0)
	goto r
ai:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f5
	c1 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 1 {
		goto s
	}
	goto v
ae:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gg
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto af
ab:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gt
	Fn9072(m, b+2912, b+1616)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ac
Z:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gH
	Fn9072(m, b+5616, b+288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aa
o:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gO
	Fn10157(m, b+5616, b+992, 747848, 5763768)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bk
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gP
	if bk&4294967167 != 67 {
		goto a1
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gR
a2:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gW&4294967167 != 67 {
		goto a3
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gY
a4:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g4
	Fn10157(m, b+3488, b+944, 725136, 5763840)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g6
	Fn9896(m, b+3472, b+928)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g7&4294967167 != 67 {
		goto a5
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g9
a6:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hf
	Fn10157(m, b+3440, b+896, 760424, 5763912)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hg&4294967167 != 67 {
		goto a7
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hi
a8:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bm
	u = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695364419578757120
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695363320067129344
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ho
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695363594945036288
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bj == 0 {
		goto p
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gM
	df = Fn10003(m, b+1008)
	a = m.M
	if df == 0 {
		goto p
	}
	goto o
a1:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gT
	Fn9072(m, b+5616, b+976)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a2
a3:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g0
	Fn9072(m, b+5616, b+960)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a4
a5:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hb
	Fn9072(m, b+5616, b+912)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a6
a7:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hk
	Fn9072(m, b+5616, b+880)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a8
T:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hx
	Fn9072(m, b+5616, b+848)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto U
V:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hE
	Fn9072(m, b+5616, b+832)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto W
X:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hP
	Fn9072(m, b+5616, b+784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto Y
i:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h0
	Fn10157(m, b+5616, b+656, 747848, 5763264)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h1
	if g == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		n = g
		z = y
		goto B
	}
a9:
	n = 67
	z = float64(828408)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h3
bb:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if h8&4294967167 != 67 {
		goto bc
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ia
bd:
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ih
	Fn10157(m, b+3472, b+608, 724936, 5763336)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ij
	Fn9896(m, b+3456, b+592)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ik&4294967167 != 67 {
		goto be
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = im
bf:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = is
	Fn10157(m, b+3424, b+560, 760424, 5763408)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bP) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695363457506082816
bh:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iu
bi:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	w = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695362976469745664
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695363320067129344
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iA
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695363594945036288
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hY
	dw = Fn10003(m, b+672)
	a = m.M
	if dw == 0 {
		goto j
	}
	goto i
ba:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h5
	Fn9072(m, b+5616, b+640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto bb
bc:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ic
	Fn9072(m, b+5616, b+624)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bd
be:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = io
	Fn9072(m, b+5616, b+576)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bf
bj:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iw
	Fn9072(m, b+2912, b+544)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iJ
	Fn9072(m, b+5616, b+512)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto O
P:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iQ
	Fn9072(m, b+5616, b+496)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto Q
R:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i1
	Fn9072(m, b+5616, b+448)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, bV, f, e, d, bW, bX, bY, B, bZ, b0, b1, b2 int32
	var C, b3, b4, b5, b6, D, b7, b8, b9, ca, E, cb, cc, cd, ce, F int32
	var cf, cg, ch, ci, cj, ck, G, H, cl, cm, cn, co, I, cp, cq, cr int32
	var cs, ct, J, cu, cv, cw, K, cx, cy, cz, cA, cB, cC, cD, L, N int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, O, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var P, Q, c9, da, db, R, S, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, T, dP, dQ, U, dR, dS, dT, dU, dV, V, dW, dX, W int64
	var X, dY, dZ, Y, Z, d0, d1, aa, d2, d3, ab, ac, d4, d5, ad, d6 int64
	var d7, q, d8, ae, d9, ea, af, eb, ec, ag, ah, ed, ee, ef, eg, eh int64
	var ai, ei, ej, aj, ek, el, ak, em, en, eo, al, ep, eq, am, er, es int64
	var an, et, ao, eu, ev, ap, ew, ex, aq, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ar, as, r int64
	var eR, eS, eT, eU, eV, eW, at, eX, eY, eZ, au, av, e0, e1, j, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, aw, fb, fc, fd, fe, ff, fg, fh int64
	var ax, ay, az, fi, fj, aA, aB, fk, fl, fm, fn, fo, fp, fq, aC, aD int64
	var aE, fr, fs, aF, aG, ft, fu, fv, fw, fx, fy, fz, aH, aI, aJ, fA int64
	var fB, aK, aL, fC, fD, fE, fF, fG, fH, fI, aM, aN, aO, fJ, fK, fL int64
	var fM, fN, fO, fP, s, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aP, aQ int64
	var fZ, f0, aR, aS, aT, f1, f2, aU, f3, f4, f5, f6, f7, f8, f9, aV int64
	var aW, aX, aY, ga, gb, aZ, gc, gd, a0, ge, gf, gg, gh, gi, a1, a2 int64
	var a3, a4, gj, a5, gk, gl, gm, k, a6, a7, gn, gp, gq, gr, a8, gs int64
	var gt, gu, gv, a9, ba, gw, gx, bb, bc, gy, gz, gA, l, bd, be, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, bf, bg, bh, bi, gK, gL, gM, bj int64
	var bk, bl, gN, gO, gP, gQ, bm, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, bn, bo, t, hn, ho, hp, hq, bp, hr int64
	var hs, ht, hu, bq, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, br, bs, u, hS, hT int64
	var hU, hV, bt, hW, hX, hY, bu, bv, bw, hZ, h0, h1, h2, g, h3, n int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, o, iv, iw, ix, iy, bx int64
	var by, v, iz, iA, iB, iC, bz, iD, iE, iF, iG, h, iH, p, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, bA, bB, w, i4, i5, i6, i7 int64
	var i8, bC, bD, bE, bF, i9, ja, jb, bG, bH, bI, jc, jd, je, bJ, jf float64
	var bK, jg, jh, ji, bL, bM, bN, bO, bP, bQ, x, y, bR, z, A float64
	bS = m.G0
	b = bS - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bT-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	c = 0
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
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn10157(m, b+3552, b+1872, 125304, 5734248)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i8)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bW + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695201898016276480
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bt
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn10157(m, b+5616, b+704, 747848, 5734752)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	Fn3388(m, b+3392, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bw+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iG
	Fn10157(m, b+5616, b+528, 747848, 5735040)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iH
	if h == 0 {
		goto M
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		A = z
		goto k
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		p = h
		A = z
		goto k
	}
M:
	p = 67
	A = float64(809080)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iJ
O:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iO&4294967167 != 67 {
		goto P
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iQ
Q:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn10157(m, b+3472, b+480, 724936, 5735112)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iY
	Fn9896(m, b+3456, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iZ&4294967167 != 67 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i1
l:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bB
	w = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695196950213951488
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4694932448947994624
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695197637408718848
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bO = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bi
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	Fn10157(m, b+5616, b+1040, 747848, 5735256)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	Fn3388(m, b+3344, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bl+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn10157(m, b+5616, b+864, 747848, 5735544)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bq
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hv
	if bq&4294967167 != 67 {
		goto T
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hx
U:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hC&4294967167 != 67 {
		goto V
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hE
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	Fn10157(m, b+3488, b+816, 725136, 5735616)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hM
	Fn9896(m, b+3472, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hN&4294967167 != 67 {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hP
Y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bs
	u = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695197774847672320
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4694932448947994624
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695197637408718848
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bL = float64(127448)
	goto n
d:
	bc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(R)
	S = e + R
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	ji = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gA
	Fn10157(m, b+3488, b+368, 473728, 5734608)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	bd = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gH
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bg
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695196263019184128
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4695196744055521280
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bK
	a4 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a4
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gj
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(P)
	Q = e + P
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	jg = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jg
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn10157(m, b+3424, b+1696, 212688, 5736552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a6 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gr
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jh
	if a8&4294967167 != 67 {
		goto ab
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gt
ac:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695201004663078912
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gx
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bK = float64(809544)
	goto r
ad:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5616, b+1568, 747848, 5736696)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a0
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ge
	if a0&4294967167 != 67 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gg
af:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a2
	a3 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695202172894183424
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695201760577323008
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aY
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aZ = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	c6 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c6 != 0 {
		goto ad
	}
	goto b
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aW
	aX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695201485699416064
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695201760577323008
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aU
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f3 != aU {
		goto ai
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jf, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f2
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aS
	aT = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695200454907265024
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695200798504648704
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto w
al:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5616, b+1376, 444352, 5735832)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	cM = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cM == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3520, b+1344, 722640, 5735904)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fm&4294967167 != 67 {
		goto an
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fo
ao:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aD
	aE = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695198049725579264
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695198668200869888
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ay
	az = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695198049725579264
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695198393322962944
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
e:
	bL = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cJ = Fn10003(m, b+1056)
	a = m.M
	if cJ != 0 {
		goto q
	}
	goto e
f:
	bO = float64(127440)
	goto h
ar:
	if ab == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cI = Fn10003(m, b+720)
	a = m.M
	if cI != 0 {
		goto m
	}
	goto f
as:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	Fn10157(m, b+3536, b+400, 473728, 5734464)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cB != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	bG = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bI = bG
au:
	if base.F64_eq(bI, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eE
	K = e + l1
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eF
	ja = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = ja
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3472, b+64, 45304, 5734392)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eM&4294967167 != 67 {
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eO
aw:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = as
	r = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695195369665986560
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695195713263370240
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4695195919421800448
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = r
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5616, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cs
az:
	if J != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ao
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ao
	cu = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cu == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ex
	Fn10157(m, b+5616, b+1824, 747848, 5736624)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ey
	if aq&4294967167 != 67 {
		goto ah
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eA
	goto t
K:
	if f != 195 {
		goto aA
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cn
aB:
	if I != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = al
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eq
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = al
	cp = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	Fn10157(m, b+5616, b+1760, 212688, 5736480)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = an
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if base.I32_wrap_i64(an) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cr = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cr)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cj
aD:
	H = G & 65535
	if H == 105 {
		goto ag
	}
	if H != 110 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ai
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	cl = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cl == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5616, b+1504, 748272, 5736408)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ak
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = em
	if ak&4294967167 != 67 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eo
	goto w
I:
	if f != 195 {
		goto aE
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cd
aF:
	if F != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ae
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	cf = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cf == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5616, b+1440, 444352, 5735688)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ch = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ch == 0 {
		goto al
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3520, b+1408, 142880, 5735760)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ef&4294967167 != 67 {
		goto ap
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eh
	goto x
E:
	if f != 195 {
		goto aG
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b9
aH:
	if E != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5616, b+1072, 723208, 5735184)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d8
	if 1 < uint64(q+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b5
aJ:
	if D != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Z
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b7 = Fn10130(m, b+768, b+752)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3536, b+736, 723208, 5734680)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ab+-1) {
		goto ar
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b1
aL:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = V
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	b3 = Fn10130(m, b+432, b+416)
	a = m.M
	if b3 != 0 {
		goto as
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = X
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	b4 = Fn10130(m, b+160, b+144)
	a = m.M
	if b4 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695201898016276480
	goto c
G:
	if f != 195 {
		goto aM
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bX
aN:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = T
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bZ = Fn10130(m, b+128, b+112)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3536, b+96, 232304, 5734320)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dT&4294967167 != 67 {
		goto ax
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dV
	goto z
aM:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bY
	goto aN
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b2
	goto aL
aI:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b6
	goto aJ
aG:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ca
	goto aH
aE:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ce
	goto aF
aC:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = ck
	goto aD
aA:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = co
	goto aB
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = ct
	goto az
av:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5616, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(L)
	N = e + L
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))))
	jc = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3456, b+272, 473728, 5734536)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e5
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e6&4294967167 != 67 {
		goto aO
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e8
aP:
	aw = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4695196125580230656
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695195369665986560
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bH) != 1 {
		goto d
	}
	goto y
at:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn9872(m, b+3520, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if at != 1 {
		goto aQ
	}
	bI = bH
	goto au
aO:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+5616, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aP
am:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5616, b+1312, 444352, 5735976)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	cQ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cQ == 0 {
		goto aR
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3520, b+1280, 206696, 5736048)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fv&4294967167 != 67 {
		goto aS
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fx
aT:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aI
	aJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695199080517730304
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695199424115113984
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ao
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5616, b+1248, 444352, 5736120)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	cU = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cU == 0 {
		goto aU
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3520, b+1216, 137896, 5736192)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fE&4294967167 != 67 {
		goto aV
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fG
aW:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aN
	aO = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695199561554067456
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695199905151451136
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	O = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(O)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fJ
	je = *(*float64)(unsafe.Add(a, uint32(O)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = je
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3504, b+1184, 444352, 5736264)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto A
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bJ
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fU&4294967167 != 67 {
		goto aZ
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fW
a0:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4695200248748834816
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aW
A:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3472, b+1136, 444352, 5736336)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fT
	goto aY
aZ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto a0
v:
	bK = float64(809568)
	goto r
ai:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	c3 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 1 {
		goto s
	}
	goto v
ae:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
ab:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	Fn9072(m, b+2912, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9072(m, b+5616, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	Fn10157(m, b+5616, b+992, 747848, 5735328)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bm
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gR
	if bm&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gY&4294967167 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g0
a4:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g6
	Fn10157(m, b+3488, b+944, 725136, 5735400)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g8
	Fn9896(m, b+3472, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g9&4294967167 != 67 {
		goto a5
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hb
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	Fn10157(m, b+3440, b+896, 760424, 5735472)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hk
a8:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bo
	t = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695197774847672320
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4694932448947994624
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hq
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695197499969765376
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bl == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gV
	Fn9072(m, b+5616, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	Fn9072(m, b+5616, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a4
a5:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn9072(m, b+5616, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9072(m, b+5616, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn9072(m, b+5616, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto U
V:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	Fn9072(m, b+5616, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto W
X:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hR
	Fn9072(m, b+5616, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Y
i:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	Fn10157(m, b+5616, b+656, 747848, 5734824)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	if g == 0 {
		goto a9
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		y = x
		goto B
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		n = g
		y = x
		goto B
	}
a9:
	n = 67
	y = float64(809080)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h5
bb:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ia&4294967167 != 67 {
		goto bc
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ic
bd:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ij
	Fn10157(m, b+3472, b+608, 724936, 5734896)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	Fn9896(m, b+3456, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if im&4294967167 != 67 {
		goto be
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = io
bf:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	Fn10157(m, b+3424, b+560, 760424, 5734968)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695197293811335168
bh:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iw
bi:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = by
	v = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695196950213951488
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4694932448947994624
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iC
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695197499969765376
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bw == 0 {
		goto j
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
ba:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h7
	Fn9072(m, b+5616, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	Fn9072(m, b+5616, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bd
be:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	Fn9072(m, b+5616, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn9072(m, b+2912, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iL
	Fn9072(m, b+5616, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
P:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	Fn9072(m, b+5616, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Q
R:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i3
	Fn9072(m, b+5616, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bQ, b, bR, bS, bT, f, e, d, bU, bV, bW, C, bX, bY, bZ, b0 int32
	var D, b1, b2, b3, b4, E, b5, b6, b7, b8, F, b9, ca, cb, cc, G int32
	var cd, ce, cf, cg, ch, ci, H, I, cj, ck, cl, cm, J, cn, co, cp int32
	var cq, cr, K, cs, ct, cu, L, cv, cw, cx, cy, cz, cA, cB, N, O int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, P, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var Q, R, c7, c8, c9, S, T, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var c, dL, dM, U, dN, dO, V, dP, dQ, dR, dS, dT, W, dU, dV, X int64
	var Y, dW, dX, Z, aa, dY, dZ, ab, d0, d1, ac, ad, d2, d3, ae, d4 int64
	var d5, q, d6, af, d7, d8, ag, d9, ea, ah, ai, eb, ec, ed, ee, ef int64
	var aj, eg, eh, ak, ei, ej, al, ek, el, em, am, en, eo, an, ep, eq int64
	var ao, er, ap, es, et, aq, eu, ev, ar, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, i, eG, eH, eI, eJ, eK, eL, eM, eN, eO, as, at, r int64
	var eP, eQ, eR, eS, eT, eU, au, eV, eW, eX, av, aw, eY, eZ, j, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, ax, e9, fa, fb, fc, fd, fe, ff int64
	var ay, az, aA, fg, fh, aB, aC, fi, fj, fk, fl, fm, fn, fo, aD, aE int64
	var aF, fp, fq, aG, aH, fr, fs, ft, fu, fv, fw, fx, aI, aJ, aK, fy int64
	var fz, aL, aM, fA, fB, fC, fD, fE, fF, fG, aN, aO, aP, fH, fI, fJ int64
	var fK, fL, fM, fN, s, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, aR int64
	var fX, fY, aS, aT, aU, fZ, f0, aV, f1, f2, f3, f4, f5, f6, f7, aW int64
	var aX, aY, f8, f9, aZ, ga, gb, a0, gc, gd, ge, gf, gg, a1, a2, t int64
	var gh, a3, gi, gj, gk, k, a4, a5, gl, gm, gn, gp, a6, gq, gr, gs int64
	var gt, a7, a8, a9, gu, gv, ba, gw, gx, gy, l, bb, bc, gz, gA, gB int64
	var gC, gD, gE, gF, gG, gH, bd, be, bf, bg, gI, gJ, gK, bh, bi, bj int64
	var gL, gM, gN, gO, bk, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, bl, bm, u, hl, hm, hn, ho, bn, hp, hq, hr int64
	var hs, bo, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, bp, bq, v, hQ, hR, hS, hT int64
	var br, hU, hV, hW, bs, bt, bu, hX, hY, hZ, h0, g, h1, n, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, o, it, iu, iv, iw, bv, bw, w int64
	var ix, iy, iz, iA, bx, iB, iC, iD, iE, h, iF, p, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, by, bz, x, i2, i3, i4, i5 int64
	var i6, bA, bB, bC, bD, i7, i8, i9, bE, bF, bG, ja, jb, jc, bH, jd float64
	var bI, je, jf, jg, bJ, bK, bL, bM, bN, bO, y, z, bP, A, B float64
	bQ = m.G0
	b = bQ - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bR-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
g:
	c = 0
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
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dM
	Fn10157(m, b+3552, b+1872, 125304, 5680968)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i6)
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bU + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694936915713982464
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bM
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = br
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hW
	Fn10157(m, b+5616, b+704, 747848, 5681472)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn3657(m, b+3392, l1, b+688)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto i
	}
j:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iE
	Fn10157(m, b+5616, b+528, 747848, 5681760)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iF
	if h == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		p = h
		B = A
		goto k
	}
M:
	p = 67
	B = float64(778248)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iH
O:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iM&4294967167 != 67 {
		goto P
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iO
Q:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iU
	Fn10157(m, b+3472, b+480, 724936, 5681832)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iW
	Fn9896(m, b+3456, b+464)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iX&4294967167 != 67 {
		goto R
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iZ
l:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bz
	x = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694932036631134208
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4694932448947994624
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694932586386948096
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bM = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bJ
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gK
	Fn10157(m, b+5616, b+1040, 747848, 5681976)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	Fn3657(m, b+3344, l1, b+1024)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bj+-1) {
		goto S
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto o
	}
p:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hs
	Fn10157(m, b+5616, b+864, 747848, 5682264)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bo
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ht
	if bo&4294967167 != 67 {
		goto T
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hv
U:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hA&4294967167 != 67 {
		goto V
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hC
W:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hI
	Fn10157(m, b+3488, b+816, 725136, 5682336)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hK
	Fn9896(m, b+3472, b+800)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hL&4294967167 != 67 {
		goto X
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hN
Y:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bq
	v = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694932723825901568
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4694932448947994624
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694932586386948096
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bJ = float64(127448)
	goto n
d:
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	jg = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gy
	Fn10157(m, b+3488, b+368, 473728, 5681328)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	bb = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gC
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gD&4294967167 != 67 {
		goto Z
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gF
aa:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = be
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4694931418155843584
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4694931211997413376
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gh
	a3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gi
	je = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = je
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gk
	Fn10157(m, b+3424, b+1696, 212688, 5683272)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a4 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a4
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gp
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jf
	if a6&4294967167 != 67 {
		goto ab
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gr
ac:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a8
	a9 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4694936091080261632
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4694936365958168576
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	t = 67
	bI = float64(778704)
	goto r
ad:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gb
	Fn10157(m, b+5616, b+1568, 747848, 5683416)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a0
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gc
	if a0&4294967167 != 67 {
		goto ae
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ge
af:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4694937190591889408
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aY
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f9
	aZ = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	c4 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c4 != 0 {
		goto ad
	}
	goto b
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4694936572116598784
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f7
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aV
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f1 != aV {
		goto ai
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jd, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f0
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto u
w:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aT
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4694935610043924480
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4694932586386948096
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fY
	Fn9072(m, b+5616, b+1488)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto w
al:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fh
	Fn10157(m, b+5616, b+1376, 444352, 5682552)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cK = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cK == 0 {
		goto am
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fj
	Fn10157(m, b+3520, b+1344, 722640, 5682624)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fk&4294967167 != 67 {
		goto an
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fm
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694932998703808512
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4694933685898575872
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694932998703808512
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4694933479740145664
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ff
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto x
e:
	bJ = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fd
	cH = Fn10003(m, b+1056)
	a = m.M
	if cH != 0 {
		goto q
	}
	goto e
f:
	bM = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	cG = Fn10003(m, b+720)
	a = m.M
	if cG != 0 {
		goto m
	}
	goto f
as:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	Fn10157(m, b+3536, b+400, 473728, 5681184)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cz != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cA = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	bE = base.F64_convert_i32_u(cA)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bE
	bG = bE
au:
	if base.F64_eq(bG, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eC
	L = e + l1
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eD
	i8 = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = i8
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	Fn10157(m, b+3472, b+64, 45304, 5681112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eK&4294967167 != 67 {
		goto av
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eM
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	r = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694930318644215808
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4694930799680552960
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4694931005838983168
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = r
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eA
	Fn9072(m, b+5616, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cq
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	es = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = et
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cs = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cs == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	Fn10157(m, b+5616, b+1824, 747848, 5683344)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ew
	if ar&4294967167 != 67 {
		goto ah
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ey
	goto t
K:
	if f != 195 {
		goto aA
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cl
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	en = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eo
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cn = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cn == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eq
	Fn10157(m, b+5616, b+1760, 212688, 5683200)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = er
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cp = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i7))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cp)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ch
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eh
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cj = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cj == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ej
	Fn10157(m, b+5616, b+1504, 748272, 5683128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ek
	if al&4294967167 != 67 {
		goto ak
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = em
	goto w
I:
	if f != 195 {
		goto aE
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cb
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d8
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	cd = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cd == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ea
	Fn10157(m, b+5616, b+1440, 444352, 5682408)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	cf = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cf == 0 {
		goto al
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ec
	Fn10157(m, b+3520, b+1408, 142880, 5682480)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ed&4294967167 != 67 {
		goto ap
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ef
	goto x
E:
	if f != 195 {
		goto aG
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b7
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d3
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	b9 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b9 == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d5
	Fn10157(m, b+5616, b+1072, 723208, 5681904)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d6
	if 1 < uint64(q+-1) {
		goto aq
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b3
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dZ
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b5 = Fn10130(m, b+768, b+752)
	a = m.M
	if b5 == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d1
	Fn10157(m, b+3536, b+736, 723208, 5681400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bZ
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b1 = Fn10130(m, b+432, b+416)
	a = m.M
	if b1 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dX
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b2 = Fn10130(m, b+160, b+144)
	a = m.M
	if b2 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694936915713982464
	goto c
G:
	if f != 195 {
		goto aM
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bV
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	bX = Fn10130(m, b+128, b+112)
	a = m.M
	if bX == 0 {
		goto b
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	Fn10157(m, b+3536, b+96, 232304, 5681040)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dR&4294967167 != 67 {
		goto ax
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dT
	goto z
aM:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bW
	goto aN
aK:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b0
	goto aL
aI:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b4
	goto aJ
aG:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b8
	goto aH
aE:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cc
	goto aF
aC:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ci
	goto aD
aA:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cm
	goto aB
ay:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cr
	goto az
av:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eO
	Fn9072(m, b+5616, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	ja = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eX
	Fn10157(m, b+3456, b+272, 473728, 5681256)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e4&4294967167 != 67 {
		goto aO
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e6
aP:
	ax = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4694931211997413376
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e9
	jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694930318644215808
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bF) != 1 {
		goto d
	}
	goto y
at:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eU
	Fn9872(m, b+3520, b+384)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bG = bF
	goto au
aO:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	Fn9072(m, b+5616, b+176)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aP
am:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	Fn10157(m, b+5616, b+1312, 444352, 5682696)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cO = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cO == 0 {
		goto aR
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fs
	Fn10157(m, b+3520, b+1280, 206696, 5682768)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ft&4294967167 != 67 {
		goto aS
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fv
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694933892057006080
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694934373093343232
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fo
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ao
aR:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
	Fn10157(m, b+5616, b+1248, 444352, 5682840)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cS = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cS == 0 {
		goto aU
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fB
	Fn10157(m, b+3520, b+1216, 137896, 5682912)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fC&4294967167 != 67 {
		goto aV
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694934510532296704
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4694935060288110592
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fx
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fH
	jc = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jc
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fJ
	Fn10157(m, b+3504, b+1184, 444352, 5682984)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fN
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto A
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bH
aY:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fS&4294967167 != 67 {
		goto aZ
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fU
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4694935403885494272
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fG
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aW
A:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fP
	Fn10157(m, b+3472, b+1136, 444352, 5683056)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fR
	goto aY
aZ:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fW
	Fn9072(m, b+5616, b+1120)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto a0
v:
	t = 195
	bI = float64(0)
	goto r
ai:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f5
	c1 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 1 {
		goto s
	}
	goto v
ae:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gg
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto af
ab:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gt
	Fn9072(m, b+2912, b+1616)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ac
Z:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gH
	Fn9072(m, b+5616, b+288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aa
o:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gO
	Fn10157(m, b+5616, b+992, 747848, 5682048)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bk
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gP
	if bk&4294967167 != 67 {
		goto a1
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gR
a2:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gW&4294967167 != 67 {
		goto a3
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gY
a4:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g4
	Fn10157(m, b+3488, b+944, 725136, 5682120)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g6
	Fn9896(m, b+3472, b+928)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g7&4294967167 != 67 {
		goto a5
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g9
a6:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hf
	Fn10157(m, b+3440, b+896, 760424, 5682192)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hg&4294967167 != 67 {
		goto a7
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hi
a8:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bm
	u = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694932723825901568
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4694932448947994624
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ho
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694932586386948096
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bj == 0 {
		goto p
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gM
	df = Fn10003(m, b+1008)
	a = m.M
	if df == 0 {
		goto p
	}
	goto o
a1:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gT
	Fn9072(m, b+5616, b+976)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a2
a3:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g0
	Fn9072(m, b+5616, b+960)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a4
a5:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hb
	Fn9072(m, b+5616, b+912)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a6
a7:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hk
	Fn9072(m, b+5616, b+880)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a8
T:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hx
	Fn9072(m, b+5616, b+848)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto U
V:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hE
	Fn9072(m, b+5616, b+832)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto W
X:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hP
	Fn9072(m, b+5616, b+784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto Y
i:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h0
	Fn10157(m, b+5616, b+656, 747848, 5681544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h1
	if g == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		n = g
		z = y
		goto B
	}
a9:
	n = 67
	z = float64(778248)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h3
bb:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if h8&4294967167 != 67 {
		goto bc
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ia
bd:
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ih
	Fn10157(m, b+3472, b+608, 724936, 5681616)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ij
	Fn9896(m, b+3456, b+592)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ik&4294967167 != 67 {
		goto be
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = im
bf:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = is
	Fn10157(m, b+3424, b+560, 760424, 5681688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bP) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4694780029148594176
bh:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iu
bi:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	w = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694932036631134208
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4694932448947994624
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iA
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4694932586386948096
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hY
	dw = Fn10003(m, b+672)
	a = m.M
	if dw == 0 {
		goto j
	}
	goto i
ba:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h5
	Fn9072(m, b+5616, b+640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto bb
bc:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ic
	Fn9072(m, b+5616, b+624)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bd
be:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = io
	Fn9072(m, b+5616, b+576)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bf
bj:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iw
	Fn9072(m, b+2912, b+544)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iJ
	Fn9072(m, b+5616, b+512)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto O
P:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iQ
	Fn9072(m, b+5616, b+496)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto Q
R:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i1
	Fn9072(m, b+5616, b+448)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ei, b, ej, ek, s, c, a4, t, u, el, v, av, em, a5, a6, a7 int32
	var en, eo, ep, eq, a8, w, er, x, aw, es, a9, ba, bb, et, eu, ev int32
	var bc, y, ew, z, ax, ex, bd, be, bf, ey, bg, ez, eA, eB, eC, eD int32
	var bh, A, eE, B, ay, eF, bi, bj, bk, eG, eH, eI, eJ, eK, C, D int32
	var bl, eL, eM, eN, eO, bm, E, eP, F, az, eQ, bn, bo, bp, eR, eS int32
	var bq, G, eT, H, aA, eU, br, bs, bt, eV, eW, bu, I, eX, J, aB int32
	var eY, bv, bw, bx, eZ, e0, e1, e2, by, bz, e3, bA, K, e4, L, aC int32
	var e5, bB, bC, bD, e6, e7, bE, N, e8, O, aD, e9, bF, bG, bH, fa int32
	var fb, bI, P, fc, Q, aE, fd, bJ, bK, bL, fe, ff, bM, R, fg, S int32
	var aF, fh, bN, bO, bP, fi, fj, bQ, T, fk, U, aG, fl, bR, bS, bT int32
	var fm, fn, fo, fp, bU, V, fq, W, aH, fr, bV, bW, bX, fs, ft, fu int32
	var fv, fw, fx, bY, X, fy, Y, aI, fz, bZ, b0, b1, fA, fB, fC, b2 int32
	var Z, fD, aa, aJ, fE, b3, b4, b5, fF, fG, b6, ab, fH, ac, aK, fI int32
	var b7, b8, b9, fJ, fK, ca, ad, fL, ae, aL, fM, cb, cc, cd, fN, fO int32
	var fP, fQ, ce, af, fR, ag, aM, fS, cf, cg, ch, fT, fU, fV, fW, fX int32
	var ci, ah, fY, ai, aN, fZ, cj, ck, cl, f0, cm, f1, cn, aj, f2, ak int32
	var aO, f3, co, cp, cq, f4, f5, f6, al, f7, cr, f8, f9, ga, gb, cs int32
	var am, gc, an, aP, gd, ct, cu, cv, ge, gf, gg, gh, gi, cw, ao, gj int32
	var ap, aQ, gk, cx, cy, cz, gl, gm int32
	var d, gn, gp, gq, gr, cA, cB, cC, cD, gs, gt, gu, gv, cE, gw, gx int64
	var gy, gz, gA, gB, gC, gD, cF, cG, cH, cI, gE, gF, cJ, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, cK, cL, cM, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, cN, cO, gX, gY, cP, gZ, g0, g1, g2, g3, g4, cQ, cR, g5, g6 int64
	var g7, g8, cS, cT, g9, ha, hb, hc, hd, he, hf, hg, cU, hh, hi, hj int64
	var hk, hl, cV, cW, hm, hn, cX, ho, hp, hq, hr, hs, ht, cY, cZ, hu int64
	var hv, hw, hx, hy, hz, c0, c1, hA, hB, hC, hD, hE, hF, hG, hH, c2 int64
	var c3, hI, hJ, hK, hL, aq, hM, hN, hO, hP, c4, c5, hQ, hR, hS, hT int64
	var hU, hV, hW, hX, c6, c7, aR, hY, hZ, h0, h1, h2, h3, h4, c8, c9 int64
	var da, db, h5, h6, e, h7, h8, h9, ia, ib, ic, dc, dd, id, ie, ig int64
	var ih, ii, ij, ik, il, de, df, dg, dh, im, in, io, ip, iq, ir, di int64
	var dj, is, it, iu, iv, iw, ix, iy, iz, dk, iA, iB, iC, iD, iE, iF int64
	var iG, iH, dl, dm, iI, iJ, iK, iL, dn, do, iM, iN, dp, iO, iP, aS int64
	var aT, aU, aV, iQ, iR, iS, iT, dq, dr, iU, iV, ds, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, dt, du, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var dv, dw, dx, dy, je, jf, jg, jh, ji, jj, jk, jl, jm, dz, dA, jn int64
	var jo, jp, jq, h, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, dB, dC int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, dD, dE, jL, jM, dF, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, dG, jX, jY, jZ, j0, j1, j2 int64
	var j3, dH, dI, dJ, dK, j4, j5, j6, dL, j7, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, ar, km, kn, ko, kp, kq, kr, dM int64
	var dN, ks, kt, ku, kv, j, k, as, kw, kx, ky, kz, kA, kB, kC, kD int64
	var dO, dP, dQ, dR, kE, aW, dS, dT, dU, kF, aX, dV, dW, dX, kG, aY int64
	var dY, dZ, d0, d1, d2, kH, aZ, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, d3, d4, kQ, kR, d5, d6, kS, kT, kU, d7, d8, kV, kW, d9 float64
	var ea, kX, kY, kZ, k0, k1, k2, k3, k4, k5, l, k6, f, k7, k8, k9 float64
	var la, lb, lc, a0, a1, eb, ld, le, a2, ec, ed, lf, ee, lg, lh, a3 float64
	var ef, li, lj, lk, ll, lm, ln, lo, i, n, lp, lq, eg, eh, lr, ls float64
	var lt, lu, lv, lw, lx, at, ly, lz, o, p, g, au, lA, lB, q, r float64
	ei = m.G0
	b = ei - 4608
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ej-(b+2544)) < 131073 {
		goto n
	}
	Fn8678(m, b+2544)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn10106(m, s, 2)
	a = m.M
	t = c + a4
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(a4)
	kO = *(*float64)(unsafe.Add(a, uint32(l2)))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gn == 7 {
		goto X
	}
	u = s
Y:
	if u == 0 {
		v = s
		goto Z
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = el
Z:
	if v == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[8])))
	if int32(uint32(av)>>16) != v {
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	a5 = c + em
	a6 = av & 65535
	a7 = a6 << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gp
	kP = *(*float64)(unsafe.Add(a, uint32(a5+a7+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kP
aa:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cA
	Fn10157(m, b+2480, b+1928, 262944, 3341616)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cC
	cD = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cD
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gu
	Fn9906(m, b+2288, b+1912, b+1896)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(cE+-1) {
		goto ab
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto p
	}
b:
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cV
	cW = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cW
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cV
	Fn9906(m, b+2176, b+1480, b+1464)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(cX+-1) {
		goto ac
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto q
	}
r:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hD
	bu = 0
	k1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hE == 7 {
		goto ad
	}
	I = bu
ae:
	if I == 0 {
		J = bu
		goto af
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eX
af:
	if J == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[11])))
	if int32(uint32(aB)>>16) != J {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bv = c + eY
	bw = aB & 65535
	bx = bw << 3
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hF
	k2 = *(*float64)(unsafe.Add(a, uint32(bv+bx+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k2
ag:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c2
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hI
	Fn9870(m, b+2384, b+1320, b+1304, b+1288)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e1 == 0 {
		goto ah
	}
	if base.I32_wrap_i64(aq) == 0 {
		goto ai
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hP
	Fn9166(m, b+2496, b+1272, 136208, b+1256, 3342264, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	by = 0
	bz = Fn10106(m, by, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bz))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(bz)
ah:
	if base.I32_wrap_i64(aq) == 0 {
		goto aj
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c4
	c5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c5
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c5
	Fn9166(m, b+4592, b+1240, 139872, b+1224, 3342336, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hT
	bA = 0
	k3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hU == 7 {
		goto ak
	}
	K = bA
al:
	if K == 0 {
		L = bA
		goto am
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = e4
am:
	if L == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[12])))
	if int32(uint32(aC)>>16) != L {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bB = c + e5
	bC = aC & 65535
	bD = bC << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hV
	k4 = *(*float64)(unsafe.Add(a, uint32(bB+bD+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k4
an:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c6
	Fn10157(m, b+4592, b+1192, 262944, 3342480)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aR
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h0
	bE = 0
	k5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h1 == 7 {
		goto ao
	}
	N = bE
ap:
	if N == 0 {
		O = bE
		goto aq
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = e8
aq:
	l = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if O == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[13])))
	if int32(uint32(aD)>>16) != O {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bF = c + e9
	bG = aD & 65535
	bH = bG << 3
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h2
	k6 = *(*float64)(unsafe.Add(a, uint32(bF+bH+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k6
ar:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c9
	da = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = da
	db = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c8
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h5
	Fn9870(m, b+4592, b+1160, b+1144, b+1128)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	f = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h8
	bI = 0
	k7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h9 == 7 {
		goto as
	}
	P = bI
at:
	if P == 0 {
		Q = bI
		goto au
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fc
au:
	if Q == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[14])))
	if int32(uint32(aE)>>16) != Q {
		goto v
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bJ = c + fd
	bK = aE & 65535
	bL = bK << 3
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ia
	k8 = *(*float64)(unsafe.Add(a, uint32(bJ+bL+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k8
av:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dc
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = id
	Fn9870(m, b+4592, b+1096, b+1080, b+1064)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bM = 0
	k9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ii == 7 {
		goto aw
	}
	R = bM
ax:
	if R == 0 {
		S = bM
		goto ay
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fg
ay:
	if S == 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[15])))
	if int32(uint32(aF)>>16) != S {
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bN = c + fh
	bO = aF & 65535
	bP = bO << 3
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ij
	la = *(*float64)(unsafe.Add(a, uint32(bN+bP+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = la
az:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = de
	Fn10157(m, b+4592, b+1032, 263592, 3342768)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dg
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = in
	bQ = 0
	lb = *(*float64)(unsafe.Add(a, uint32(l2)))
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if io == 7 {
		goto aA
	}
	T = bQ
aB:
	if T == 0 {
		U = bQ
		goto aC
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = fk
aC:
	if U == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[16])))
	if int32(uint32(aG)>>16) != U {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bR = c + fl
	bS = aG & 65535
	bT = bS << 3
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ip
	lc = *(*float64)(unsafe.Add(a, uint32(bR+bT+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lc
aD:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dj
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = is
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ix
	Fn9876(m, b+4592, b+1000, b+984, b+968, b+952)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	if 1 < uint64(e+-1) {
		goto aE
	}
	a0 = float64(0)
	if base.F64_gt(f, a0)|base.F64_lt(f, a0) != 1 {
		goto d
	}
	j = e
	o = f
	p = a0
c:
	k = j
	g = o
	as = -2234207627640832
	au = p
e:
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kx
	cw = 0
	lA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ky == 7 {
		goto aF
	}
	ao = cw
aG:
	if ao == 0 {
		ap = cw
		goto aH
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = gj
aH:
	if ap == 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[17])))
	if int32(uint32(aQ)>>16) != ap {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	cx = c + gk
	cy = aQ & 65535
	cz = cy << 3
	kz = int64(*(*uint8)(unsafe.Add(a, uint32(cx+cy+cz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kz
	lB = *(*float64)(unsafe.Add(a, uint32(cx+cz+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lB
aI:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kD
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dO
	q = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	dP = aq + -1
	if 3 < uint64(dP) {
		goto f
	}
	switch base.I32_wrap_i64(dP) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aJ
	}
	dQ = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(dQ) {
		goto aK
	}
	dR = dQ
aL:
	aW = dR
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aW
	dS = aR + -1
	if 3 < uint64(dS) {
		goto g
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aM
	}
	dT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dT) {
		goto aN
	}
	dU = dT
aO:
	aX = dU
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aX
	dV = k + -1
	if 3 < uint64(dV) {
		goto h
	}
	switch base.I32_wrap_i64(dV) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aP
	}
	dW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(dW) {
		goto aQ
	}
	dX = dW
aR:
	aY = dX
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aY
	dY = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(au)) | dY
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d0 = dZ + -1
	if 3 < uint64(d0) {
		goto i
	}
	switch base.I32_wrap_i64(d0) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aS
	}
	d1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(d1) {
		goto aT
	}
	d2 = d1
aU:
	aZ = d2
C:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kK
	Fn9895(m, l0, b+40, b+24, b+8, 7, b+1960)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
aV:
	m.G0 = b + 4608
	return
a:
	return
X:
	u = base.I32_trunc_sat_f64_u(kO)
	goto Y
o:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gr
	Fn9162(m, b+4592, b+1944, 245536, 3341544)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aa
p:
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gz
	a8 = 0
	kQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gA == 7 {
		goto aW
	}
	w = a8
aX:
	if w == 0 {
		x = a8
		goto aY
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = er
aY:
	if x == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[18])))
	if int32(uint32(aw)>>16) != x {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a9 = c + es
	ba = aw & 65535
	bb = ba << 3
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gB
	kR = *(*float64)(unsafe.Add(a, uint32(a9+bb+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kR
aZ:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cH
	cI = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cF
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gE
	Fn9870(m, b+2256, b+1848, b+1832, b+1816)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cJ+-1) {
		goto a0
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) == 1 {
		goto E
	}
j:
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
F:
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cN
	cO = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cO
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cN
	Fn9906(m, b+2224, b+1688, b+1672)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(cP+-1) {
		goto a1
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) != 1 {
		goto b
	}
a2:
	bh = 0
	kV = *(*float64)(unsafe.Add(a, uint32(l2)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g1 == 7 {
		goto a3
	}
	A = bh
a4:
	if A == 0 {
		B = bh
		goto a5
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eE
a5:
	if B == 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3341904+B<<2&28)))
	if int32(uint32(ay)>>16) != B {
		goto G
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bi = c + eF
	bj = ay & 65535
	bk = bj << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g2
	kW = *(*float64)(unsafe.Add(a, uint32(bi+bk+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kW
a6:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cQ
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g6
	Fn9881(m, b+4592, b+1624, b+1608)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g8
	eI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if eI == 0 {
		goto a7
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cS
	Fn10157(m, b+2432, b+1592, 111680, 3341976)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = he
	Fn9870(m, b+2464, b+1576, b+1560, b+1544)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto F
ab:
	if cE == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gx
	eq = Fn10003(m, b+1880)
	a = m.M
	if eq == 0 {
		goto b
	}
	goto p
aW:
	w = base.I32_trunc_sat_f64_u(kQ)
	goto aX
D:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gD
	Fn9162(m, b+4592, b+1864, 245184, 3341688)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aZ
E:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gJ
	bc = 0
	kS = *(*float64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gK == 7 {
		goto a8
	}
	y = bc
a9:
	if y == 0 {
		z = bc
		goto ba
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ew
ba:
	if z == 0 {
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[20])))
	if int32(uint32(ax)>>16) != z {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bd = c + ex
	be = ax & 65535
	bf = be << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gL
	kT = *(*float64)(unsafe.Add(a, uint32(bd+bf+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kT
bb:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cK
	bg = c + l1
	kU = *(*float64)(unsafe.Add(a, uint32(bg)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kU
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cM
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gO
	Fn10157(m, b+2400, b+1768, 238104, 3341832)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gR
	Fn9876(m, b+4592, b+1752, b+1736, b+1720, b+1704)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto j
a0:
	if cJ == 0 {
		goto j
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gH
	ev = Fn10003(m, b+1800)
	a = m.M
	if ev == 0 {
		goto j
	}
	goto E
a8:
	y = base.I32_trunc_sat_f64_u(kS)
	goto a9
H:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gN
	Fn9162(m, b+4592, b+1784, 245448, 3341760)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bb
a1:
	if cP == 0 {
		goto b
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g0
	eD = Fn10003(m, b+1656)
	a = m.M
	if eD == 0 {
		goto b
	}
	goto a2
a3:
	A = base.I32_trunc_sat_f64_u(kV)
	goto a4
G:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g4
	Fn9162(m, b+4592, b+1640, 269808, 3341904)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto a6
a7:
	C = Fn10049(m, eB, 72)
	a = m.M
	D = c + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hg
	Fn10109(m, C, bl, b+1528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(C)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cU
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hj
	Fn9301(m, b+4592, b+1512, b+1496)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hl
	goto F
q:
	eO = *(*int32)(unsafe.Add(a, uint32(t)))
	if eO == 0 {
		goto bc
	}
	bm = 0
	kX = *(*float64)(unsafe.Add(a, uint32(l2)))
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hq == 7 {
		goto bd
	}
	E = bm
be:
	if E == 0 {
		F = bm
		goto bf
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eP
bf:
	if F == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[21])))
	if int32(uint32(az)>>16) != F {
		goto I
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bn = c + eQ
	bo = az & 65535
	bp = bo << 3
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hr
	kY = *(*float64)(unsafe.Add(a, uint32(bn+bp+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kY
bg:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cY
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hv
	Fn9881(m, b+4592, b+1416, b+1400)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
bc:
	bq = 0
	kZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hw == 7 {
		goto bh
	}
	G = bq
bi:
	if G == 0 {
		H = bq
		goto bj
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = eT
bj:
	if H == 0 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[22])))
	if int32(uint32(aA)>>16) != H {
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	br = c + eU
	bs = aA & 65535
	bt = bs << 3
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hx
	k0 = *(*float64)(unsafe.Add(a, uint32(br+bt+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k0
bk:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c0
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hB
	Fn9881(m, l0, b+1368, b+1352)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aV
ac:
	if cX == 0 {
		goto r
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hp
	eN = Fn10003(m, b+1448)
	a = m.M
	if eN == 0 {
		goto r
	}
	goto q
bd:
	E = base.I32_trunc_sat_f64_u(kX)
	goto be
I:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ht
	Fn9162(m, b+4592, b+1432, 227976, 3342048)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bg
bh:
	G = base.I32_trunc_sat_f64_u(kZ)
	goto bi
J:
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hz
	Fn9162(m, b+4592, b+1384, 269552, 3342120)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto bk
ad:
	I = base.I32_trunc_sat_f64_u(k1)
	goto ae
s:
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hH
	Fn9162(m, b+4592, b+1336, 269176, 3342192)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto ag
K:
	j = e
	o = f
	p = float64(0)
	goto c
L:
	Fn10017(m, 42, 96968)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	K = base.I32_trunc_sat_f64_u(k3)
	goto al
t:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hX
	Fn9162(m, b+4592, b+1208, 245536, 3342408)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto an
ao:
	N = base.I32_trunc_sat_f64_u(k5)
	goto ap
u:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h4
	Fn9162(m, b+4592, b+1176, 264544, 3342552)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto ar
as:
	P = base.I32_trunc_sat_f64_u(k7)
	goto at
v:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ic
	Fn9162(m, b+4592, b+1112, 280568, 3342624)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto av
aw:
	R = base.I32_trunc_sat_f64_u(k9)
	goto ax
w:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = il
	Fn9162(m, b+4592, b+1048, 245536, 3342696)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto az
aA:
	T = base.I32_trunc_sat_f64_u(lb)
	goto aB
x:
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ir
	Fn9162(m, b+4592, b+1016, 269936, 3342840)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aD
d:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(dk+-1) {
		goto bl
	}
	a1 = float64(0)
	eb = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(eb, a1)|base.F64_lt(eb, a1) == 1 {
		j = e
		o = f
		p = a1
		goto c
	}
M:
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iD
	bU = 0
	ld = *(*float64)(unsafe.Add(a, uint32(l2)))
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iE == 7 {
		goto bm
	}
	V = bU
bn:
	if V == 0 {
		W = bU
		goto bo
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fq
bo:
	if W == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[23])))
	if int32(uint32(aH)>>16) != W {
		goto N
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bV = c + fr
	bW = aH & 65535
	bX = bW << 3
	iF = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iF
	le = *(*float64)(unsafe.Add(a, uint32(bV+bX+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = le
bp:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dl
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iI
	Fn9870(m, b+2112, b+888, b+872, b+856)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(dn+-1) {
		goto bq
	}
	a2 = float64(0)
	ec = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(ec, a2)|base.F64_lt(ec, a2) != 1 {
		j = e
		o = f
		p = a2
		goto c
	}
br:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if dp == 0 {
		goto L
	}
	if dp != 7 {
		goto bs
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(lf) == 0 {
		goto L
	}
bs:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iP
	Fn10157(m, b+4592, b+824, 130592, 3342984)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	Fn10157(m, b+4592, b+808, 368, 3343056)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	ee = float64(0)
	fx = Fn10129(m, b+792, 135208, 5)
	a = m.M
	if fx == 0 {
		h = e
		i = f
		n = ee
		goto k
	}
	bY = 0
	lg = *(*float64)(unsafe.Add(a, uint32(l2)))
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iQ == 7 {
		goto bt
	}
	X = bY
bu:
	if X == 0 {
		Y = bY
		goto bv
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = fy
bv:
	if Y == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[24])))
	if int32(uint32(aI)>>16) != Y {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	bZ = c + fz
	b0 = aI & 65535
	b1 = b0 << 3
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iR
	lh = *(*float64)(unsafe.Add(a, uint32(bZ+b1+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lh
bw:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dq
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iV
	Fn9881(m, b+2096, b+760, b+744)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(ds+-1) {
		goto bx
	}
	a3 = float64(0)
	ef = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(ef, a3)|base.F64_lt(ef, a3) != 1 {
		goto l
	}
	h = e
	i = f
	n = a3
k:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = js
	fP = Fn10129(m, b+520, 3120, 3)
	a = m.M
	if fP != 0 {
		goto by
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ju
	fQ = Fn10129(m, b+504, 3128, 3)
	a = m.M
	if fQ == 0 {
		j = h
		o = i
		p = n
		goto c
	}
by:
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jw
	ce = 0
	lp = *(*float64)(unsafe.Add(a, uint32(l2)))
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jx == 7 {
		goto bz
	}
	af = ce
bA:
	if af == 0 {
		ag = ce
		goto bB
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+af)+6)))
	ag = fR
bB:
	if ag == 0 {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[25])))
	if int32(uint32(aM)>>16) != ag {
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+af)+12))
	cf = c + fS
	cg = aM & 65535
	ch = cg << 3
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jy
	lq = *(*float64)(unsafe.Add(a, uint32(cf+ch+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lq
bC:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jB
	Fn9870(m, b+4592, b+472, b+456, b+440)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jI
	Fn9166(m, b+4592, b+424, 139696, b+408, 3343488, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jK
	dD = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dD
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dE
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dE
	Fn9906(m, b+2064, b+392, b+376)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(dF+-1) {
		goto bD
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto Q
	}
	ar = h
	at = i
m:
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kn
	cs = 0
	ly = *(*float64)(unsafe.Add(a, uint32(l2)))
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ko == 7 {
		goto bE
	}
	am = cs
bF:
	if am == 0 {
		an = cs
		goto bG
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = gc
bG:
	if an == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[26])))
	if int32(uint32(aP)>>16) != an {
		goto R
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	ct = c + gd
	cu = aP & 65535
	cv = cu << 3
	kp = int64(*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kp
	lz = *(*float64)(unsafe.Add(a, uint32(ct+cv+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lz
bH:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ks
	Fn9870(m, b+4592, b+104, b+88, b+72)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	k = ar
	g = at
	as = -2234207627640831
	au = n
	goto e
aE:
	if e == 0 {
		goto d
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iz
	fo = Fn10003(m, b+936)
	a = m.M
	if fo != 0 {
		goto K
	}
	goto d
bl:
	if dk == 0 {
		goto M
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iB
	fp = Fn10003(m, b+920)
	a = m.M
	if fp != 0 {
		goto K
	}
	goto M
bm:
	V = base.I32_trunc_sat_f64_u(ld)
	goto bn
N:
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iH
	Fn9162(m, b+4592, b+904, 292136, 3342912)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto bp
bq:
	ed = float64(0)
	do = -2234207627640832
	if dn == 0 {
		k = e
		g = f
		as = do
		au = ed
		goto e
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iN
	fu = Fn10003(m, b+840)
	a = m.M
	if fu == 0 {
		k = e
		g = f
		as = do
		au = ed
		goto e
	}
	goto br
bt:
	X = base.I32_trunc_sat_f64_u(lg)
	goto bu
O:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iT
	Fn9162(m, b+4592, b+776, 267976, 3343128)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto bw
l:
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iZ
	b2 = 0
	li = *(*float64)(unsafe.Add(a, uint32(l2)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i0 == 7 {
		goto bI
	}
	Z = b2
bJ:
	if Z == 0 {
		aa = b2
		goto bK
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = fD
bK:
	if aa == 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[27])))
	if int32(uint32(aJ)>>16) != aa {
		goto S
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	b3 = c + fE
	b4 = aJ & 65535
	b5 = b4 << 3
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i1
	lj = *(*float64)(unsafe.Add(a, uint32(b3+b5+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lj
bL:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dt
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i4
	Fn9870(m, b+4592, b+696, b+680, b+664)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i9
	b6 = 0
	lk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ja == 7 {
		goto bM
	}
	ab = b6
bN:
	if ab == 0 {
		ac = b6
		goto bO
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = fH
bO:
	if ac == 0 {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[28])))
	if int32(uint32(aK)>>16) != ac {
		goto T
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	b7 = c + fI
	b8 = aK & 65535
	b9 = b8 << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jb
	ll = *(*float64)(unsafe.Add(a, uint32(b7+b9+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ll
bP:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dw
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dx
	dy = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dv
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = je
	Fn9870(m, b+4592, b+632, b+616, b+600)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	lm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ji
	ca = 0
	ln = *(*float64)(unsafe.Add(a, uint32(l2)))
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jj == 7 {
		goto bQ
	}
	ad = ca
bR:
	if ad == 0 {
		ae = ca
		goto bS
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = fL
bS:
	if ae == 0 {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[29])))
	if int32(uint32(aL)>>16) != ae {
		goto U
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cb = c + fM
	cc = aL & 65535
	cd = cc << 3
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jk
	lo = *(*float64)(unsafe.Add(a, uint32(cb+cd+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lo
bT:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dz
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jn
	Fn9870(m, b+4592, b+568, b+552, b+536)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	h = jg
	i = lm
	n = float64(1)
	goto k
bx:
	if ds == 0 {
		goto l
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iX
	fC = Fn10003(m, b+728)
	a = m.M
	if fC != 0 {
		h = e
		i = f
		n = ee
		goto k
	}
	goto l
bI:
	Z = base.I32_trunc_sat_f64_u(li)
	goto bJ
S:
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i3
	Fn9162(m, b+4592, b+712, 262600, 3343200)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto bL
bM:
	ab = base.I32_trunc_sat_f64_u(lk)
	goto bN
T:
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jd
	Fn9162(m, b+4592, b+648, 264544, 3343272)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto bP
bQ:
	ad = base.I32_trunc_sat_f64_u(ln)
	goto bR
U:
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jm
	Fn9162(m, b+4592, b+584, 269936, 3343344)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto bT
bz:
	af = base.I32_trunc_sat_f64_u(lp)
	goto bA
P:
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jA
	Fn9162(m, b+4592, b+488, 262600, 3343416)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto bC
Q:
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jQ
	ci = 0
	lr = *(*float64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jR == 7 {
		goto bU
	}
	ah = ci
bV:
	if ah == 0 {
		ai = ci
		goto bW
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	ai = fY
bW:
	if ai == 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[30])))
	if int32(uint32(aN)>>16) != ai {
		goto V
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	cj = c + fZ
	ck = aN & 65535
	cl = ck << 3
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jS
	ls = *(*float64)(unsafe.Add(a, uint32(cj+cl+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ls
bX:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jW
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	cm = c + l1
	lt = *(*float64)(unsafe.Add(a, uint32(cm)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = lt
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(cm)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jX
	Fn10157(m, b+4592, b+328, 233864, 3343632)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jZ
	cn = 0
	lu = *(*float64)(unsafe.Add(a, uint32(l2)))
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j0 == 7 {
		goto bY
	}
	aj = cn
bZ:
	if aj == 0 {
		ak = cn
		goto b0
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj)+6)))
	ak = f2
b0:
	if ak == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+ak<<2&28)+uint32(_consts[31])))
	if int32(uint32(aO)>>16) != ak {
		goto W
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c+aj)+12))
	co = c + f3
	cp = aO & 65535
	cq = cp << 3
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j1
	lv = *(*float64)(unsafe.Add(a, uint32(co+cq+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lv
b1:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dH
	Fn10157(m, b+4592, b+296, 263688, 3343776)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j5
	Fn9881(m, b+2320, b+280, b+264)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	lw = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	Fn9120(m, b+2304, 2)
	a = m.M
	lx = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	al = c + base.I32_trunc_sat_f64_u(lx)
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(j6)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = lw
	f7 = 1
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(f7)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if cr != 0 {
		goto b2
	}
	f8 = Fn10115(m, 292168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(f8)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dL
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j9
	Fn9394(m, b+4592, b+248, 2219784, b+232)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
b3:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kc
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kj
	Fn9933(m, b+4592, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kl
	Fn9907(m, b+4592, b+136)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ar = 2
	at = float64(1)
	goto m
bD:
	if dF == 0 {
		ar = h
		at = i
		goto m
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jO
	fX = Fn10003(m, b+360)
	a = m.M
	if fX == 0 {
		ar = h
		at = i
		goto m
	}
	goto Q
bU:
	ah = base.I32_trunc_sat_f64_u(lr)
	goto bV
V:
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jU
	Fn9162(m, b+4592, b+344, 245448, 3343560)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto bX
bY:
	aj = base.I32_trunc_sat_f64_u(lu)
	goto bZ
W:
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j3
	Fn9162(m, b+4592, b+312, 245536, 3343704)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto b1
b2:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(cr)
	goto b3
bE:
	am = base.I32_trunc_sat_f64_u(ly)
	goto bF
R:
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kr
	Fn9162(m, b+4592, b+120, 269936, 3343848)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bH
aF:
	ao = base.I32_trunc_sat_f64_u(lA)
	goto aG
y:
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kB
	Fn9162(m, b+4592, b+56, 269960, 3343920)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto aI
f:
	aW = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto z
aJ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto f
	}
b4:
	kE = Fn9997(m, q)
	a = m.M
	aW = kE
	goto z
aK:
	dR = 9221120237041090560
	goto aL
g:
	aX = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto A
aM:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
b5:
	kF = Fn9997(m, l)
	a = m.M
	aX = kF
	goto A
aN:
	dU = 9221120237041090560
	goto aO
h:
	aY = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto B
aP:
	if base.F64_ge(g, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
b6:
	kG = Fn9997(m, g)
	a = m.M
	aY = kG
	goto B
aQ:
	dX = 9221120237041090560
	goto aR
i:
	aZ = dZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto C
aS:
	if base.F64_ge(r, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
b7:
	kH = Fn9997(m, r)
	a = m.M
	aZ = kH
	goto C
aT:
	d2 = 9221120237041090560
	goto aU
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var cp, a, cq, cr, d, e, cs, ct, cu, t, u, U, cv, cw, cx, cy int32
	var cz, cA, cB, cC, z, cD, V, h, W, A, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, X, Y, B, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, Z, c1, c2, c3, c4, aa, C, c5, c6, c7, c8, c9 int32
	var da, db, dc, ab, ac, D, dd, de, df, dg, dh, di, dj, dk, dl, ad int32
	var dm, dn, ae, af, E, do, dp, dq, dr, ds, dt, du, dv, dw, ag, dx int32
	var ah, F, dy, dz, G, dA, ai, i, aj, H, dB, dC, dD, dE, dF, dG int32
	var dH, dI, v, ak, I, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, al, dS int32
	var am, J, dT, dU, dV, dW, dX, dY, dZ, d0, d1, an, d2, d3, d4, d5 int32
	var d6, d7, K, d8, d9, ea, eb, ec, L, ed, ee, ef, eg, eh, ei, ej int32
	var c, ao, ek, el, em, en, eo, ep, eq, er, es, ap, et, eu, g, aq int64
	var ev, ew, ex, ar, ey, as, at, au, ez, eA, N, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, O, eK, eL, eM, av, eN, aw, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, ax, ay, eX, eY, eZ, e0, az, j, aA, aB, e1, aC int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, aD, aE, aF, aG int64
	var fu, fv, fw, fx, fy, fz, P, fA, fB, fC, aH, fD, fE, fF, fG, fH int64
	var fI, aI, k, aJ, aK, fJ, aL, fK, fL, fM, aM, fN, fO, aN, aO, aP int64
	var fP, fQ, fR, fS, fT, fU, aQ, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int64
	var w, aR, f4, f5, f6, f7, f8, f9, ga, gb, aS, gc, aT, gd, aU, aV int64
	var ge, gf, aW, gg, aX, aY, gh, gi, gj, gk, aZ, gl, gm, gn, gp, a0 int64
	var a1, a2, l, a3, a4, gq, a5, gr, gs, gt, gu, gv, a6, a7, gw, gx int64
	var gy, gz, a8, a9, gA, gB, gC, gD, gE, gF, ba, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, bb, bc, n, bd, be, gQ, bf, gR, gS, gT, bg int64
	var gU, gV, bh, bi, bj, gW, gX, gY, gZ, g0, g1, bk, g2, g3, g4, g5 int64
	var g6, bl, bm, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bn, bo, hh int64
	var hi, hj, hk, bp, o, bq, Q, hl, br, hm, hn, bs, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, R, hC, hD, bt, bu, bv int64
	var p, bw, bx, hE, by, hF, hG, hH, bz, hI, hJ, bA, bB, bC, hK, hL int64
	var hM, hN, hO, hP, bD, hQ, hR, hS, hT, hU, hV, bE, q, bF, bG, hW int64
	var bH, hX, hY, hZ, bI, h0, h1, bJ, bK, bL, h2, h3, h4, h5, h6, h7 int64
	var bM, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, bN, bO, ij, ik, bP int64
	var bQ, il, im, in, bR, io, ip, bS, iq, ir, bT, is, it, bU, bV, bW int64
	var iu, iv, S, iw, ix, iy, iz, iA, iB, iC, iD, iE, bX, iF, bY, bZ int64
	var iG, iH, iI, iJ, iK, iL, b0, b1, iM, iN, iO, iP, b2, b3, iQ, iR int64
	var T, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, x, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var f, jh, ji, b4, b5, b6, b7, jj, jk, b8, jl, r, b9, ca, cb, cc float64
	var jm, jn, jo, jp, jq, jr, y, cd, js, jt, ce, cf, ju, jv, jw, jx float64
	var cg, jy, jz, jA, ch, ci, cj, jB, s, jC, jD, ck, jE, jF, jG, jH float64
	var jI, jJ, jK, jL, jM, jN, jO, cl, cm, jP, jQ, jR, cn, co, jS, jT float64
	cp = m.G0
	a = cp - 5088
	m.G0 = a
	if 33030144 <= uint32(a+3024) {
		goto z
	}
	cq = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(cq-(a+3024)) < 131073 {
		goto z
	}
	Fn8678(m, a+3024)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = f
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + l1
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(e)+64)))
	jh = *(*float64)(unsafe.Add(b, uint32(e)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ao
	ek = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ao
	Fn9164(m, a+5072, a+2096, a+2080)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ji = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if base.F64_eq(ji, float64(0)) != 0 {
		goto U
	}
	ct = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ct == 0 {
		goto V
	}
	en = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eq
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 5088
	return
a:
	return
U:
	ap = int64(*(*uint32)(unsafe.Add(b, uint32(l4)+8)))
	if ap != 1 {
		as = ap
		goto W
	}
	cu = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	t = Fn10049(m, cu, 72)
	b = m.M
	u = d + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	U = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = U
	et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = eu
	Fn10109(m, t, U, a+2064)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(t)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = g
	ev = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	ew = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aq
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ev
	Fn9185(m, a+5072, a+2048, a+2032, a+2016, a+2000)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = ar
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(l4))) = ey
	as = ar
W:
	if as&4294967167 == 67 {
		goto X
	}
	cw = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cw == 0 {
		goto Y
	}
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = at
	ez = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eA
	Fn10004(m, l0, a+1984, a+1968)
	b = m.M
	goto d
V:
	er = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = es
	goto d
X:
	N = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = N
	eB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eB
	if 1 < uint64(N+-1) {
		goto Z
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(l5)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto n
	}
A:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(l5))) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = 0
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eJ
	Fn10157(m, a+5072, a+1936, 469568, 4239744)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = O
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eK
	if 1 < uint64(O+-1) {
		goto aa
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) != 1 {
		goto o
	}
B:
	ax = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ax
	b8 = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = b8
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = base.I64_extend_i32_u(z)
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	jl = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = jl
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ay
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eX
	Fn10157(m, a+5072, a+1904, 467568, 4239888)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = eZ
	if z != 72 {
		goto ab
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if e0 != 1 {
		goto p
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto C
	}
	h = base.I32_trunc_sat_f64_u(r)
ac:
	if 2147483646 < uint32(h) {
		goto D
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto D
	}
	W = base.I32_trunc_sat_f64_u(b8)
	A = d + W
	cE = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(cE) <= uint32(h) {
		goto ad
	}
	cF = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(h) < uint32(cF) {
		goto ae
	}
ad:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = az
f:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aB
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = e1
	if base.I32_wrap_i64(aB) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(W)
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aC
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = e2
	Fn9424(m, a+2864, a+1792, h)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
af:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = e4
q:
	cL = *(*int32)(unsafe.Add(b, uint32(a)+2904))
	if cL != 9 {
		goto ag
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fr
	Fn9603(m, a+5072, a+1712, a+1696)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ft
ah:
	P = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = P
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = fA
	if 1 < uint64(P+-1) {
		goto ai
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto E
	}
e:
	aS = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aS
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = f
	gc = int64(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gc
	js = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = js
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = f
	aT = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	jt = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = jt
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aT
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gd
	Fn10157(m, a+5072, a+624, 467568, 4240392)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = aV
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aU
	Fn9878(m, a+5072, a+608, a+592)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aW
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gg
	if base.I32_wrap_i64(aW) == 0 {
		goto aj
	}
	aX = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aX
	aY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aY
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aY
	Fn9166(m, a+5072, a+576, 304, a+560, 4240464, 1)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gk
ak:
	d5 = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if d5 != 7 {
		goto F
	}
	jM = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	if base.I32_trunc_sat_f64_u(jM) != 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d6 == 0 {
		goto al
	}
	bN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bN
	bO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bN
	ij = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ik
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto d
Y:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
n:
	Fn9120(m, a+2992, 2)
	b = m.M
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eF
	goto A
Z:
	if N == 0 {
		goto n
	}
	eC = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eD
	cx = Fn10003(m, a+1952)
	b = m.M
	if cx != 0 {
		goto A
	}
	goto n
o:
	av = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = av
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = f
	eN = int64(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = eN
	jj = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = jj
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = f
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	jk = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aw
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eO
	Fn10157(m, a+2912, a+544, 467456, 4239816)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eS
	Fn9878(m, a+2896, a+528, a+512)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eW
	Fn9906(m, a+2976, a+496, a+480)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ak
aa:
	if O == 0 {
		goto o
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eM
	cz = Fn10003(m, a+1920)
	b = m.M
	if cz != 0 {
		goto B
	}
	goto o
am:
	Fn10017(m, 42, 96824)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fl
	Fn9878(m, a+5072, a+1856, a+1840)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = fn
	goto q
ab:
	if z&127 != 67 {
		goto p
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if fb != 1 {
		goto p
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ff
	Fn9060(m, a+5072, a+1888, a+1872)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = fh
	goto q
C:
	if base.F64_gt(r, float64(0)) != 0 {
		goto an
	}
	V = 0
ao:
	h = V
	goto ac
an:
	V = -1
	goto ao
D:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = e8
	Fn9878(m, a+5072, a+1824, a+1808)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = fa
	goto q
ae:
	cG = *(*int32)(unsafe.Add(b, uint32(A)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+cG+h<<3)))
	if j == 0 {
		aA = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = aA
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aA
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
ag:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aD
	Fn10157(m, a+2832, a+1776, 45176, 6241344)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aF
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fx
	Fn9870(m, a+5072, a+1760, a+1744, a+1728)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = fz
	goto ah
b:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if 1 < uint64(aZ+-1) {
		goto ap
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto G
	}
c:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hg
g:
	bn = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bn
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = f
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bn
	cj = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = cj
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = base.I64_extend_i32_u(G)
	bo = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	jB = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bo
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hh
	Fn10157(m, a+5072, a+1056, 467568, 4240176)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hj
	if G != 72 {
		goto aq
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if hk != 1 {
		goto r
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto H
	}
	i = base.I32_trunc_sat_f64_u(s)
ar:
	if 2147483646 < uint32(i) {
		goto I
	}
	if base.F64_ne(s, base.F64_convert_i32_u(i)) != 0 {
		goto I
	}
	aj = base.I32_trunc_sat_f64_u(cj)
	H = d + aj
	dB = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(dB) <= uint32(i) {
		goto as
	}
	dC = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(i) < uint32(dC) {
		goto at
	}
as:
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bp
h:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = Q
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hl
	if base.I32_wrap_i64(Q) != 0 {
		bs = Q
		goto au
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(aj)
	br = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = br
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hm
	Fn9424(m, a+2768, a+944, i)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	bs = hn
au:
	jC = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	R = bs
	ck = jC
av:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = R
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = ck
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hD
	Fn10157(m, a+5072, a+928, 45288, 4240248)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bt
	v = *(*int32)(unsafe.Add(b, uint32(a)+2888))
	if v != 72 {
		goto aw
	}
	jE = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	ak = base.I32_trunc_sat_f64_u(jE)
	I = d + ak
	dJ = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(dJ) < 2 {
		goto ax
	}
	dK = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if 1 < uint32(dK) {
		goto ay
	}
ax:
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bv
i:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bx
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hE
	if base.I32_wrap_i64(bx) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(ak)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = by
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hF
	Fn9424(m, a+2704, a+848, 1)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
az:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hH
J:
	dP = *(*int32)(unsafe.Add(b, uint32(a)+2728))
	if dP != 72 {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	jF = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	dQ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jF))))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(dQ)
	al = 1
aB:
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if hR != 1 {
		goto K
	}
	if al == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 1
	jG = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	jH = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_add(jG, jH)
aC:
	if v != 72 {
		goto aD
	}
	jI = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	am = base.I32_trunc_sat_f64_u(jI)
	J = d + am
	dT = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(dT) < 3 {
		goto aE
	}
	dU = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if 2 < uint32(dU) {
		goto aF
	}
aE:
	bE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bE
j:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bG
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hW
	if base.I32_wrap_i64(bG) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(am)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bH
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hX
	Fn9424(m, a+2656, a+720, 2)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
aG:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hZ
L:
	dZ = *(*int32)(unsafe.Add(b, uint32(a)+2680))
	if dZ != 72 {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 1
	jJ = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	d0 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jJ))))
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(d0)
	an = 1
aI:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if h9 != 1 {
		goto M
	}
	if an == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	jK = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	jL = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_add(jK, jL)
aJ:
	if base.I32_wrap_i64(R) == 0 {
		goto am
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ii
	Fn9166(m, a+5072, a+656, 304, a+640, 4240320, 1)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto B
E:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if 1 < uint64(aH+-1) {
		goto aK
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto N
	}
	goto b
ai:
	if P == 0 {
		goto e
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fC
	cP = Fn10003(m, a+1680)
	b = m.M
	if cP == 0 {
		goto e
	}
	goto E
N:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fG
	Fn10157(m, a+2848, a+1648, 45288, 4239960)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fI
	X = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if X != 72 {
		goto aL
	}
	jm = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	Y = base.I32_trunc_sat_f64_u(jm)
	B = d + Y
	cS = *(*int32)(unsafe.Add(b, uint32(B)))
	if cS == 0 {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if cT != 0 {
		goto aN
	}
aM:
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aI
k:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aK
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fJ
	if base.I32_wrap_i64(aK) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(Y)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aL
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fK
	Fn9424(m, a+2800, a+1568, 0)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
aO:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = fM
O:
	cY = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if cY != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	jn = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	cZ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jn))))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(cZ)
	Z = 1
aQ:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if fW != 1 {
		goto P
	}
	if Z == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	jo = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	jp = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_add(jo, jp)
aR:
	c2 = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if c2 != 72 {
		goto aS
	}
	jq = *(*float64)(unsafe.Add(b, uint32(l4)))
	c3 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jq))))
	w = 1
	y = base.F64_convert_i32_u(c3)
aT:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = w
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = y
	cd = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if aR != 1 {
		goto aU
	}
	if w != 1 {
		goto b
	}
	if base.F64_ne(cd, y) != 0 {
		goto b
	}
	goto e
aK:
	if aH == 0 {
		goto b
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fE
	cQ = Fn10003(m, a+1664)
	b = m.M
	if cQ == 0 {
		goto b
	}
	goto N
aL:
	if X&-129 != 67 {
		goto aV
	}
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fO
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aM
	Fn9060(m, a+2816, a+1600, a+1584)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto O
aN:
	cU = *(*int32)(unsafe.Add(b, uint32(B)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+cU)))
	if k == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = aJ
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = aJ
		goto k
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = k
		goto k
	}
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
aV:
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aO
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aP
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	Fn9878(m, a+5072, a+1632, a+1616)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = fS
	goto O
aP:
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fU
	Fn9872(m, a+5072, a+1552)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aQ
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fV
	Z = base.B2i32(aQ == 1)
	goto aQ
P:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = f0
	Fn9558(m, a+2784, a+1536, a+1520)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aR
aS:
	f1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = f2
	Fn9872(m, a+5072, a+1504)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	jr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	w = f3
	y = jr
	goto aT
aU:
	aa = base.I32_wrap_i64(w)
	C = base.I32_wrap_i64(aR)
	if C&-129 != 67 {
		goto aW
	}
	if aa&-129 == 67 {
		goto aX
	}
aW:
	if C != aa {
		goto b
	}
	if C != 4 {
		goto aY
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = f7
	c5 = Fn10146(m, a+1488, a+1472)
	b = m.M
	if c5 != 0 {
		goto b
	}
	goto e
aY:
	if base.I32_trunc_sat_f64_u(cd) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto e
aX:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gb
	c6 = Fn10130(m, a+1456, a+1440)
	b = m.M
	if c6 != 0 {
		goto e
	}
	goto b
aj:
	Fn10017(m, 42, 96824)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gp
	Fn10157(m, a+5072, a+1408, 45288, 4240032)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a0
	ab = *(*int32)(unsafe.Add(b, uint32(a)+2888))
	if ab != 72 {
		goto aZ
	}
	ju = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	ac = base.I32_trunc_sat_f64_u(ju)
	D = d + ac
	dd = *(*int32)(unsafe.Add(b, uint32(D)))
	if dd == 0 {
		goto a0
	}
	de = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if de != 0 {
		goto a1
	}
a0:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = a2
l:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a4
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gq
	if base.I32_wrap_i64(a4) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(ac)
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a5
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gr
	Fn9424(m, a+5072, a+1328, 0)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gt
a2:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = gv
Q:
	dj = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if dj != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	jv = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	dk = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jv))))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(dk)
	ad = 1
a4:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if gH != 1 {
		goto R
	}
	if ad == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	jw = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	jx = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_add(jw, jx)
a5:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gP
	Fn10157(m, a+5072, a+1264, 45288, 4240104)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bb
	cg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = cg
	ae = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if ae != 72 {
		goto a6
	}
	jy = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	af = base.I32_trunc_sat_f64_u(jy)
	E = d + af
	do = *(*int32)(unsafe.Add(b, uint32(E)))
	if do == 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if dp != 0 {
		goto a8
	}
a7:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bc
m:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = be
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gQ
	if base.I32_wrap_i64(be) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(af)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bf
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gR
	Fn9424(m, a+2736, a+1184, 0)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
a9:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gT
S:
	du = *(*int32)(unsafe.Add(b, uint32(a)+2760))
	if du != 72 {
		goto ba
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	jz = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	dv = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jz))))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(dv)
	ag = 1
bb:
	if bb != 1 {
		goto T
	}
	if ag == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	jA = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_add(cg, jA)
bc:
	ch = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	ci = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if bm != 1 {
		goto bd
	}
	if bl != 1 {
		goto c
	}
	if base.F64_ne(ch, ci) != 0 {
		goto c
	}
	goto g
ap:
	if aZ == 0 {
		goto c
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gm
	db = Fn10003(m, a+1424)
	b = m.M
	if db == 0 {
		goto c
	}
	goto G
aZ:
	if ab&-129 != 67 {
		goto be
	}
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = a7
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a7
	Fn9060(m, a+5072, a+1360, a+1344)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = gz
	goto Q
a1:
	df = *(*int32)(unsafe.Add(b, uint32(D)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+df)))
	if l == 0 {
		a3 = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = a3
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = a3
		goto l
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = l
		goto l
	}
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
be:
	a8 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = a9
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a9
	Fn9878(m, a+5072, a+1392, a+1376)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = gD
	goto Q
a3:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gF
	Fn9872(m, a+5072, a+1312)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ba
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gG
	ad = base.B2i32(ba == 1)
	goto a4
R:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gL
	Fn9558(m, a+5072, a+1296, a+1280)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gN
	goto a5
a6:
	if ae&-129 != 67 {
		goto bf
	}
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bg
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gV
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bg
	Fn9060(m, a+2752, a+1216, a+1200)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto S
a8:
	dq = *(*int32)(unsafe.Add(b, uint32(E)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+dq)))
	if n == 0 {
		bd = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bd
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bd
		goto m
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = n
		goto m
	}
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
bf:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bi
	bj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bj
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bj
	Fn9878(m, a+5072, a+1248, a+1232)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gZ
	goto S
ba:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = g1
	Fn9872(m, a+5072, a+1168)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bk
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = g2
	ag = base.B2i32(bk == 1)
	goto bb
T:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = g6
	Fn9558(m, a+2384, a+1152, a+1136)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bc
bd:
	ah = base.I32_wrap_i64(bl)
	F = base.I32_wrap_i64(bm)
	if F&-129 != 67 {
		goto bg
	}
	if ah&-129 == 67 {
		goto bh
	}
bg:
	if F != ah {
		goto c
	}
	if F != 4 {
		goto bi
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ha
	dy = Fn10146(m, a+1120, a+1104)
	b = m.M
	if dy != 0 {
		goto c
	}
	goto g
bh:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = he
	dz = Fn10130(m, a+1088, a+1072)
	b = m.M
	if dz != 0 {
		goto g
	}
	goto c
bi:
	if base.I32_trunc_sat_f64_u(ch) != base.I32_trunc_sat_f64_u(ci) {
		goto c
	}
	goto g
s:
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	jD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	R = hB
	ck = jD
	goto av
r:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hA
	Fn9878(m, a+5072, a+1008, a+992)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto s
aq:
	if G&127 != 67 {
		goto r
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if hs != 1 {
		goto r
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hw
	Fn9060(m, a+5072, a+1040, a+1024)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto s
H:
	if base.F64_gt(s, float64(0)) != 0 {
		goto bj
	}
	ai = 0
bk:
	i = ai
	goto ar
bj:
	ai = -1
	goto bk
I:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hr
	Fn9878(m, a+5072, a+976, a+960)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto s
at:
	dD = *(*int32)(unsafe.Add(b, uint32(H)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dD+i<<3)))
	if o == 0 {
		bq = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bq
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bq
		goto h
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = o
		goto h
	}
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
aw:
	if v&-129 != 67 {
		goto bl
	}
	bz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bz
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hJ
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bz
	Fn9060(m, a+2720, a+880, a+864)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto J
ay:
	dL = *(*int32)(unsafe.Add(b, uint32(I)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dL)+8))
	if p == 0 {
		bw = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bw
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bw
		goto i
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = p
		goto i
	}
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
bl:
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bB
	bC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bC
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bC
	Fn9878(m, a+5072, a+912, a+896)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hN
	goto J
aA:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hP
	Fn9872(m, a+5072, a+832)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bD
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hQ
	al = base.B2i32(bD == 1)
	goto aB
K:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hV
	Fn9558(m, a+2688, a+816, a+800)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aC
aD:
	if v&-129 != 67 {
		goto bm
	}
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bI
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h1
	bJ = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bI
	Fn9060(m, a+2672, a+752, a+736)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto L
aF:
	dV = *(*int32)(unsafe.Add(b, uint32(J)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dV)+16))
	if q == 0 {
		bF = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = bF
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bF
		goto j
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = q
		goto j
	}
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
bm:
	bK = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bK
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bL
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bL
	Fn9878(m, a+5072, a+784, a+768)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = h5
	goto L
aH:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h7
	Fn9872(m, a+5072, a+704)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bM
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = h8
	an = base.B2i32(bM == 1)
	goto aI
M:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = id
	Fn9558(m, a+2640, a+688, a+672)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aJ
F:
	bP = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bQ
	il = int64(*(*uint8)(unsafe.Add(b, uint32(e)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = il
	jN = *(*float64)(unsafe.Add(b, uint32(e)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = jN
	im = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = in
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bQ
	Fn9878(m, a+2960, a+464, a+448)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(a)+2968))
	if K < 6 {
		goto t
	}
	jO = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jO) == 0) != 0 {
		goto t
	}
	if K|128 == 195 {
		goto t
	}
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bR
	io = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ip
	bS = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bR
	Fn9293(m, a+2944, a+432, a+416)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
bn:
	bT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bT
	is = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = it
	bU = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bT
	Fn9233(m, a+2928, a+400, a+384)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bV = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bV
	bW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bW
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = iv
	Fn9878(m, a+5072, a+368, a+352)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = S
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = iw
	if 1 < uint64(S+-1) {
		goto bo
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		goto u
	}
bp:
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if iz != 1 {
		goto v
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if iA != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	jP = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	jQ = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_add(jP, jQ)
w:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iL
bq:
	b0 = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = b1
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b1
	Fn9233(m, a+5072, a+256, a+240)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = iP
	b2 = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b3
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iR
	Fn9878(m, a+5072, a+224, a+208)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = T
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iS
	if 1 < uint64(T+-1) {
		goto br
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto x
	}
bs:
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if iV != 1 {
		goto y
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if iW != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 1
	jS = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	jT = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_add(jS, jT)
bt:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i4
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = x
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	i7 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i8
	Fn9876(m, a+5072, a+144, a+128, a+112, a+96)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ja
	ej = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ej == 0 {
		goto bu
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = je
	Fn10004(m, l0, a+80, a+64)
	b = m.M
	goto d
al:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
t:
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ir
	goto bn
v:
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iE
	Fn9558(m, a+5072, a+320, a+304)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bX
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = iF
	L = base.I32_wrap_i64(bX)
	if L < 6 {
		goto w
	}
	jR = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jR) == 0) != 0 {
		goto w
	}
	if L|128 == 195 {
		goto w
	}
	bY = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bZ
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bZ
	Fn9293(m, a+5072, a+288, a+272)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iJ
	goto bq
u:
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4658850669212467200
	goto v
bo:
	if S == 0 {
		goto u
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = iy
	eb = Fn10003(m, a+336)
	b = m.M
	if eb != 0 {
		goto bp
	}
	goto u
y:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i0
	Fn9558(m, a+5072, a+176, a+160)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = i2
	goto bt
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4658850669212467200
	goto y
br:
	if T == 0 {
		goto x
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = iU
	eg = Fn10003(m, a+192)
	b = m.M
	if eg != 0 {
		goto bs
	}
	goto x
bu:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(l0))) = jg
	goto d
}
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, e, d, f, h, i, j, k, B, l, bo, bp, bq, br, w, bs int64
	var Q, bt, bu, bv, bw, bx, R, by, g, bz, bA, bB, af, ag, bC, bD int64
	var bE, bF, ah, bG, bH, ai, bI, bJ, N, aj, ak, al, am, an, ao, n int64
	var S, ap, aq, ar, as, o, T, at, au, av, aw, p, U, ax, ay, az int64
	var aA, q, V, aB, aC, aD, aE, r, W, aF, aG, aH, aI, u, X, aJ int64
	var aK, aL, aM, v, Y, bK, bL, bM, bN, bO, bP, bQ, bR, Z, bS, bT int64
	var bU, bV, bW, aa, bX, bY, bZ, x, aN, b0, b1, b2, b3, b4, b5, aO int64
	var aP, b6, aQ, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aR int64
	var cj, ck, cl, cm, cn, aS, co, cp, cq, cr, cs, ct, aT, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN int64
	var cO, b, aU, aV, cP, cQ, cR, cS, cT, cU, cV, cW, aW, aX, cX, cY int32
	var aY, ab, ac, C, aZ, cZ, c0, a0, c1, a1, c2, a2, a3, a4, c3, a5 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, s, a6, dh int32
	var di, dj, dk, dl, a7, y, a8, dm, dn, do, a9, z, ba, dp, dq, dr int32
	var O, P, bb, ds, dt, bc, A, bd, du, dv, dw, dx, be, bf, ad, bg int32
	var bh, dy, ae, dz, dA, dB int32
	var D, E, bi, bj, dC, c, dD, F, G, H, I, J, K, bk, bl, bm float64
	var bn, L, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN float64
	_, _, _, _, _, _ = cW, cY, cZ, dd, df, dA
	t = 0
	cO = m.G0
	b = cO - 3280
	m.G0 = b
	aU = -1
	e = t
	d = t
	f = t
	h = t
	i = t
	j = t
	k = t
	B = t
	D = float64(0)
	aV = 0
A:
	if aU == 1 {
		g = B
		c = D
		a4 = aV
		goto o
	}
	if 33030144 <= uint32(b+1152) {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cP-(b+1152)) < 131073 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = D
	Fn8678(m, b+1152)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
p:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = D
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	Fn10157(m, b+1136, b+568, 455032, 5408664)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	Fn10157(m, b+1120, b+552, 594824, 5408736)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = w
	E = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	Fn10157(m, b+992, b+536, 641384, 5408808)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bt
	if 1 < uint64(Q+-1) {
		goto B
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto e
	}
f:
	cW = 0
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
	aX = aW + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aX
	cX = *(*int32)(unsafe.Add(a, _consts[36]))
	if aW < cX {
		a1 = aX
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = E
	cY = 0
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
	if aY <= ab {
		aZ = ab
		goto C
	}
	ac = ab
D:
	if ac != 0 {
		goto E
	}
	C = 8
F:
	if C < aY {
		ac = C
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = C
	aZ = C
C:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[37]))
	a0 = Fn8674(m, c0, aZ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = a0
	if a0 != 0 {
		goto G
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3280
	return
c:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = dB + -1
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	goto H
a:
	dx = int32(m.ExcTag)
	cD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dx == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
o:
	if a4 != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = c3 + l1
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bz
	dD = *(*float64)(unsafe.Add(a, uint32(a5)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dD
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	Fn10157(m, b+1072, b+168, 455032, 5408952)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	Fn10157(m, b+1056, b+152, 592976, 5409024)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	H = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	Fn10157(m, b+960, b+136, 222304, 5409096)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(b)+968))
	I = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	Fn10157(m, b+944, b+120, 125304, 5409168)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	J = *(*float64)(unsafe.Add(a, uint32(b)+944))
	K = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	am = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(am) {
		goto M
	}
	an = am
N:
	n = k
	S = an
r:
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	ap = g + -1
	if 3 < uint64(ap) {
		goto h
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	aq = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aq) {
		goto P
	}
	ar = aq
Q:
	o = j
	T = ar
s:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	at = af + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	au = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(au) {
		goto S
	}
	av = au
T:
	p = i
	U = av
t:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = -536561673647192
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	ax = ag + -1
	if 3 < uint64(ax) {
		goto j
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	ay = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(ay) {
		goto V
	}
	az = ay
W:
	q = h
	V = az
u:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	aB = ah + -1
	if 3 < uint64(aB) {
		goto k
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto X
	}
	aC = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(aC) {
		goto Y
	}
	aD = aC
Z:
	r = f
	W = aD
v:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	aF = ai + -1
	if 3 < uint64(aF) {
		goto l
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aa
	}
	aG = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(aG) {
		goto ab
	}
	aH = aG
ac:
	u = e
	X = aH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	aJ = aj + -1
	if 3 < uint64(aJ) {
		goto m
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ad
	}
	aK = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(aK) {
		goto ae
	}
	aL = aK
af:
	v = d
	Y = aL
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	Fn9895(m, b+1104, b+104, b+88, b+72, 8, b+848)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	Fn10157(m, b+832, b+56, 643712, 5409240)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bS
	if 1 < uint64(Z+-1) {
		goto ag
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		goto n
	}
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = E
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	Fn10157(m, b+976, b+504, 684152, 5408880)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = by
	if R == 0 {
		goto ah
	}
	if R != 7 {
		goto f
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dC) != 0 {
		goto f
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
B:
	if Q == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = E
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	cU = Fn10003(m, b+520)
	a = m.M
	if cU != 0 {
		goto f
	}
	goto e
q:
	c2 = *(*int32)(unsafe.Add(a, _consts[37]))
	a2 = c2 + a1*164 + -164
	a3 = b + 588
	if a3 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	g = w
	c = E
	a4 = 0
	goto o
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[35]))
	a1 = c1
	goto q
E:
	C = ac << 1
	goto F
ai:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = dg + -1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	x = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	L = *(*float64)(unsafe.Add(a, _consts[39]))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = s + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	dE = *(*float64)(unsafe.Add(a, uint32(a6)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn9164(m, b+800, b+488, b+472)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(dF, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	Fn10157(m, b+1088, b+456, 707520, 5409384)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if dj != 72 {
		goto aj
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	dk = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(dG))+12))
	if dk == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	Fn10157(m, b+768, b+344, 111680, 5409456)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	a7 = 2
	Fn9120(m, b+1040, a7)
	a = m.M
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	y = s + base.I32_trunc_sat_f64_u(dI)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = dH
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	if a8 != 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	dm = Fn10115(m, 707536)
	a = m.M
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(dm)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	Fn9394(m, b+736, b+328, 2466960, b+312)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	Fn9870(m, b+720, b+296, b+280, b+264)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto d
g:
	n = k
	S = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto r
L:
	if base.F64_ge(K, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto g
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	ao = Fn9997(m, K)
	a = m.M
	n = ao
	S = ao
	goto r
M:
	an = 9221120237041090560
	goto N
h:
	o = j
	T = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
O:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto h
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	as = Fn9997(m, c)
	a = m.M
	o = as
	T = as
	goto s
P:
	ar = 9221120237041090560
	goto Q
i:
	p = i
	U = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto t
R:
	if base.F64_ge(F, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto i
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	aw = Fn9997(m, F)
	a = m.M
	p = aw
	U = aw
	goto t
S:
	av = 9221120237041090560
	goto T
j:
	q = h
	V = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto u
U:
	if base.F64_ge(G, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto j
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	aA = Fn9997(m, G)
	a = m.M
	q = aA
	V = aA
	goto u
V:
	az = 9221120237041090560
	goto W
k:
	r = f
	W = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto v
X:
	if base.F64_ge(H, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto k
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	aE = Fn9997(m, H)
	a = m.M
	r = aE
	W = aE
	goto v
Y:
	aD = 9221120237041090560
	goto Z
l:
	u = e
	X = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto w
aa:
	if base.F64_ge(I, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto l
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	aI = Fn9997(m, I)
	a = m.M
	u = aI
	X = aI
	goto w
ab:
	aH = 9221120237041090560
	goto ac
m:
	v = d
	Y = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto x
ad:
	if base.F64_ge(J, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto m
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	aM = Fn9997(m, J)
	a = m.M
	v = aM
	Y = aM
	goto x
ae:
	aL = 9221120237041090560
	goto af
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	Fn10157(m, b+816, b+24, 688040, 5409312)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	if 1 < uint64(aa+-1) {
		goto au
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = de + -1
	goto b
ag:
	if Z == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	da = Fn10003(m, b+40)
	a = m.M
	if da != 0 {
		goto c
	}
	goto n
au:
	if aa == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	dc = Fn10003(m, b+8)
	a = m.M
	if dc != 0 {
		goto c
	}
	goto y
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cs
	Fn10157(m, b+1024, b+440, 111680, 6288576)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = 2
	Fn9120(m, b+1008, bc)
	a = m.M
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	A = s + base.I32_trunc_sat_f64_u(dM)
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = dL
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	if bd != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	du = Fn10115(m, 906136)
	a = m.M
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(du)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	Fn9394(m, b+608, b+424, 5409528, b+408)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	Fn9870(m, b+592, b+392, b+376, b+360)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto d
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = 2
	Fn9120(m, b+704, a9)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ci
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	z = s + base.I32_trunc_sat_f64_u(dK)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = dJ
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if ba != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	dp = Fn10115(m, 707568)
	a = m.M
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dp)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	Fn9394(m, b+672, b+248, 2467032, b+232)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	O = Fn10049(m, dr, 72)
	a = m.M
	P = s + O
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn10109(m, O, bb, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(O)
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn9301(m, b+656, b+200, b+184)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto d
al:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(a8)
	goto am
ax:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(ba)
	goto ay
av:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(bd)
	goto aw
I:
	be = int32(cD)
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(be+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = b + 588
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bh == 0 {
		goto z
	}
	if bg == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dy == bg {
		goto az
	}
	ae = 0
aA:
	if ae != 0 {
		dN = *(*float64)(unsafe.Add(a, uint32(b)+3272))
		cE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
		cF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
		cG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
		cH = *(*int64)(unsafe.Add(a, uint32(b)+3240))
		cI = *(*int64)(unsafe.Add(a, uint32(b)+3232))
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
		cK = *(*int64)(unsafe.Add(a, uint32(b)+3216))
		cL = *(*int64)(unsafe.Add(a, uint32(b)+3208))
		aU = ae
		e = cK
		d = cL
		f = cJ
		h = cI
		i = cH
		j = cG
		k = cF
		B = cE
		D = dN
		aV = bf
		goto A
	}
	Fn66(m, ad, bf)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ae = bh
	goto aA
}
