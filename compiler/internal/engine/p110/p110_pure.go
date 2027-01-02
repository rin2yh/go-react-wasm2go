package p110

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p109"
	"unsafe"
)

func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, b, bQ, bR, bS, f, e, d, bT, bU, bV, B, bW, bX, bY, bZ int32
	var C, b0, b1, b2, b3, D, b4, b5, b6, b7, E, b8, b9, ca, cb, F int32
	var cc, cd, ce, cf, cg, ch, G, H, ci, cj, ck, cl, I, cm, cn, co int32
	var cp, cq, J, cr, cs, ct, K, cu, cv, cw, cx, cy, cz, cA, L, N int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, O, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var P, Q, c6, c7, c8, R, S, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var c, dK, dL, T, dM, dN, U, dO, dP, dQ, dR, dS, V, dT, dU, W int64
	var X, dV, dW, Y, Z, dX, dY, aa, dZ, d0, ab, ac, d1, d2, ad, d3 int64
	var d4, s, d5, ae, d6, d7, af, d8, d9, ag, ah, ea, eb, ec, ed, ee int64
	var ai, ef, eg, aj, eh, ei, ak, ej, ek, el, al, em, en, am, eo, ep int64
	var an, eq, ao, er, es, ap, et, eu, aq, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, i, eF, eG, eH, eI, eJ, eK, eL, eM, eN, ar, as, eO int64
	var eP, at, eQ, eR, eS, eT, au, eU, eV, eW, av, aw, eX, eY, j, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ax int64
	var ay, ff, fg, az, aA, fh, fi, fj, fk, fl, fm, fn, aB, aC, fo, fp int64
	var aD, aE, fq, fr, fs, ft, fu, fv, fw, aF, aG, aH, fx, fy, aI, aJ int64
	var fz, fA, fB, fC, fD, fE, fF, aK, aL, aM, fG, fH, fI, fJ, fK, fL int64
	var fM, t, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aN, aO, aP, fW, fX int64
	var aQ, aR, fY, fZ, aS, f0, f1, f2, f3, f4, f5, f6, aT, aU, aV, f7 int64
	var f8, aW, f9, ga, aX, gb, gc, gd, ge, gf, aY, aZ, a0, a1, gg, a2 int64
	var gh, gi, gj, k, a3, a4, gk, gl, gm, gn, a5, gp, gq, gr, gs, a6 int64
	var a7, u, gt, gu, a8, gv, gw, gx, l, a9, ba, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, bb, bc, bd, gH, gI, gJ, be, bf, bg, gK, gL, gM int64
	var gN, bh, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, bi, bj, hk, hl, n, hm, hn, bk, ho, hp, hq, hr, bl, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, bm, bn, hP, hQ, v, hR, hS, bo, bp, hT int64
	var hU, hV, bq, br, bs, hW, hX, hY, hZ, g, h0, o, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, p, is, it, iu, iv, bt, bu, iw, ix, q int64
	var iy, iz, bv, iA, iB, iC, iD, h, iE, r, iF, iG, iH, iI, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var bw, bx, i1, i2, w, i3, i4, by int64
	var i5, bz, bA, bB, bC, i6, i7, i8, bD, bE, bF, i9, ja, jb, bG, jc float64
	var bH, jd, je, jf, bI, bJ, bK, bL, bM, bN, x, y, bO, z, A float64
	bP = m.G0
	b = bP - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bQ-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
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
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dL
	Fn10157(m, b+3552, b+1872, 125304, 5746200)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i5)
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bT + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695267112799698944
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bp
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hV
	Fn10157(m, b+5616, b+704, 747848, 5746704)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	Fn495(m, b+3392, l1, b+688)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bs+-1) {
		goto L
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto i
	}
j:
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iD
	Fn10157(m, b+5616, b+528, 747848, 5746992)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iE
	if h == 0 {
		goto M
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		r = h
		A = z
		goto k
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		r = h
		A = z
		goto k
	}
M:
	r = 195
	A = float64(816680)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = r
	if r&4294967167 != 67 {
		goto N
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iG
O:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iL&4294967167 != 67 {
		goto P
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iN
Q:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iT
	Fn10157(m, b+3472, b+480, 724936, 5747064)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iV
	Fn9896(m, b+3456, b+464)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iW&4294967167 != 67 {
		goto R
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iY
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695261890119467008
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i2
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = w
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = by
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bL = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bI
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bd
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gJ
	Fn10157(m, b+5616, b+1040, 747848, 5747208)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = be
	Fn495(m, b+3344, l1, b+1024)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bg+-1) {
		goto S
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto o
	}
p:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hr
	Fn10157(m, b+5616, b+864, 747848, 5747496)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hs
	if bl&4294967167 != 67 {
		goto T
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hu
U:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hz&4294967167 != 67 {
		goto V
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hB
W:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hH
	Fn10157(m, b+3488, b+816, 725136, 5747568)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hJ
	Fn9896(m, b+3472, b+800)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hK&4294967167 != 67 {
		goto X
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hM
Y:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695262714753187840
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hQ
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = v
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bo
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bI = float64(127448)
	goto n
d:
	a8 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(R)
	S = e + R
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	jf = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gx
	Fn10157(m, b+3488, b+368, 473728, 5746560)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	a9 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gB
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gC&4294967167 != 67 {
		goto Z
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gE
aa:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695261134205222912
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bH
	a1 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a1
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gg
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(P)
	Q = e + P
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gh
	jd = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jd
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gj
	Fn10157(m, b+3424, b+1696, 212688, 5748504)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a3 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gn
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = je
	if a5&4294967167 != 67 {
		goto ab
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gq
ac:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a7
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695266219446501376
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bH = float64(817136)
	goto r
ad:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ga
	Fn10157(m, b+5616, b+1568, 747848, 5748648)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aX
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gb
	if aX&4294967167 != 67 {
		goto ae
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gd
af:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695267318958129152
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aV
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f8
	aW = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aV
	c3 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c3 != 0 {
		goto ad
	}
	goto b
t:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695266700482838528
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f6
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aS
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f0 != aS {
		goto ai
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jc, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fZ
	Fn9872(m, b+3520, b+1744)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695265463532257280
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fX
	Fn9072(m, b+5616, b+1488)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto w
al:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fg
	Fn10157(m, b+5616, b+1376, 444352, 5747784)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cJ = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cJ == 0 {
		goto am
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fi
	Fn10157(m, b+3520, b+1344, 722640, 5747856)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fj&4294967167 != 67 {
		goto an
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fl
ao:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695263882984292352
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695263264509001728
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fe
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto x
e:
	bI = float64(127432)
	goto n
aq:
	if s == 0 {
		goto e
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fc
	cG = Fn10003(m, b+1056)
	a = m.M
	if cG != 0 {
		goto q
	}
	goto e
f:
	bL = float64(127440)
	goto h
ar:
	if ab == 0 {
		goto f
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fa
	cF = Fn10003(m, b+720)
	a = m.M
	if cF != 0 {
		goto m
	}
	goto f
as:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eR
	Fn10157(m, b+3536, b+400, 473728, 5746416)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cy != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cz = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i8))))
	bD = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bD
	bF = bD
au:
	if base.F64_eq(bF, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eB
	K = e + l1
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eC
	i7 = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = i7
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	Fn10157(m, b+3472, b+64, 45304, 5746344)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eJ&4294967167 != 67 {
		goto av
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eL
aw:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695260447010455552
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eP
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695260996766269440
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = at
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	Fn9072(m, b+5616, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cp
az:
	if J != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ao
	er = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = es
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ao
	cr = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cr == 0 {
		goto b
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eu
	Fn10157(m, b+5616, b+1824, 747848, 5748576)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aq
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ev
	if aq&4294967167 != 67 {
		goto ah
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ex
	goto t
K:
	if f != 195 {
		goto aA
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = ck
aB:
	if I != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = al
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = en
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = al
	cm = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cm == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ep
	Fn10157(m, b+5616, b+1760, 212688, 5748432)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = an
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eq
	if base.I32_wrap_i64(an) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	co = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i6))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(co)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cg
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
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eg
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	ci = Fn10130(m, b+1536, b+1520)
	a = m.M
	if ci == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ei
	Fn10157(m, b+5616, b+1504, 748272, 5748360)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ak
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ej
	if ak&4294967167 != 67 {
		goto ak
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = el
	goto w
I:
	if f != 195 {
		goto aE
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ca
aF:
	if F != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ae
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d7
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	cc = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cc == 0 {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d9
	Fn10157(m, b+5616, b+1440, 444352, 5747640)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ce = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ce == 0 {
		goto al
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eb
	Fn10157(m, b+3520, b+1408, 142880, 5747712)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ec&4294967167 != 67 {
		goto ap
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ee
	goto x
E:
	if f != 195 {
		goto aG
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b6
aH:
	if E != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d2
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	b8 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b8 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d4
	Fn10157(m, b+5616, b+1072, 723208, 5747136)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = s
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d5
	if 1 < uint64(s+-1) {
		goto aq
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b2
aJ:
	if D != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Z
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dY
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b4 = Fn10130(m, b+768, b+752)
	a = m.M
	if b4 == 0 {
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d0
	Fn10157(m, b+3536, b+736, 723208, 5746632)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ab+-1) {
		goto ar
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bY
aL:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = V
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	b0 = Fn10130(m, b+432, b+416)
	a = m.M
	if b0 != 0 {
		goto as
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = X
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	b1 = Fn10130(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695267112799698944
	goto c
G:
	if f != 195 {
		goto aM
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bU
aN:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = T
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bW = Fn10130(m, b+128, b+112)
	a = m.M
	if bW == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn10157(m, b+3536, b+96, 232304, 5746272)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dQ&4294967167 != 67 {
		goto ax
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dS
	goto z
aM:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bV
	goto aN
aK:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bZ
	goto aL
aI:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b3
	goto aJ
aG:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b7
	goto aH
aE:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cb
	goto aF
aC:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = ch
	goto aD
aA:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cl
	goto aB
ay:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cq
	goto az
av:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eN
	Fn9072(m, b+5616, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(L)
	N = e + L
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))))
	i9 = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eW
	Fn10157(m, b+3456, b+272, 473728, 5746488)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eY
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e2
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e3&4294967167 != 67 {
		goto aO
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e5
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e8
	ja = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695260447010455552
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bE) != 1 {
		goto d
	}
	goto y
at:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	Fn9872(m, b+3520, b+384)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bF = bE
	goto au
aO:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e7
	Fn9072(m, b+5616, b+176)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aP
am:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fp
	Fn10157(m, b+5616, b+1312, 444352, 5747928)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	cN = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cN == 0 {
		goto aR
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fr
	Fn10157(m, b+3520, b+1280, 206696, 5748000)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fs&4294967167 != 67 {
		goto aS
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fu
aT:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695264570179059712
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fn
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto ao
aR:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fy
	Fn10157(m, b+5616, b+1248, 444352, 5748072)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	cR = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cR == 0 {
		goto aU
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fA
	Fn10157(m, b+3520, b+1216, 137896, 5748144)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fB&4294967167 != 67 {
		goto aV
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fD
aW:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695264913776443392
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fw
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	O = e + l1
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(O)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fG
	jb = *(*float64)(unsafe.Add(a, uint32(O)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jb
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fI
	Fn10157(m, b+3504, b+1184, 444352, 5748216)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fM
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if t == 0 {
		goto A
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if t != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bG
aY:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fR&4294967167 != 67 {
		goto aZ
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fT
a0:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695265326093303808
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fF
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aW
A:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fO
	Fn10157(m, b+3472, b+1136, 444352, 5748288)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fQ
	goto aY
aZ:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fV
	Fn9072(m, b+5616, b+1120)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto a0
v:
	bH = float64(817160)
	goto r
ai:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f4
	c0 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 1 {
		goto s
	}
	goto v
ae:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gf
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto af
ab:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gs
	Fn9072(m, b+2912, b+1616)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ac
Z:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gG
	Fn9072(m, b+5616, b+288)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aa
o:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gN
	Fn10157(m, b+5616, b+992, 747848, 5747280)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gO
	if bh&4294967167 != 67 {
		goto a1
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gQ
a2:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gV&4294967167 != 67 {
		goto a3
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gX
a4:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g3
	Fn10157(m, b+3488, b+944, 725136, 5747352)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g5
	Fn9896(m, b+3472, b+928)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g6&4294967167 != 67 {
		goto a5
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g8
a6:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = he
	Fn10157(m, b+3440, b+896, 760424, 5747424)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hf&4294967167 != 67 {
		goto a7
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hh
a8:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695262714753187840
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hl
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695262577314234368
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bk
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bk
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bg == 0 {
		goto p
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gL
	de = Fn10003(m, b+1008)
	a = m.M
	if de == 0 {
		goto p
	}
	goto o
a1:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gS
	Fn9072(m, b+5616, b+976)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto a2
a3:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gZ
	Fn9072(m, b+5616, b+960)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a4
a5:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ha
	Fn9072(m, b+5616, b+912)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a6
a7:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	Fn9072(m, b+5616, b+880)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a8
T:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hw
	Fn9072(m, b+5616, b+848)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto U
V:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hD
	Fn9072(m, b+5616, b+832)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto W
X:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hO
	Fn9072(m, b+5616, b+784)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto Y
i:
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hZ
	Fn10157(m, b+5616, b+656, 747848, 5746776)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h0
	if g == 0 {
		goto a9
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		o = g
		y = x
		goto B
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		o = g
		y = x
		goto B
	}
a9:
	o = 195
	y = float64(816680)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = o
	if o&4294967167 != 67 {
		goto ba
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h2
bb:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if h7&4294967167 != 67 {
		goto bc
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h9
bd:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ig
	Fn10157(m, b+3472, b+608, 724936, 5746848)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ii
	Fn9896(m, b+3456, b+592)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ij&4294967167 != 67 {
		goto be
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = il
bf:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ir
	Fn10157(m, b+3424, b+560, 760424, 5746920)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if p == 0 {
		goto bg
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if p != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bO) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695254399696502784
bh:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = it
bi:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695261890119467008
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ix
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695262577314234368
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = q
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bv
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bv
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bs == 0 {
		goto j
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hX
	dv = Fn10003(m, b+672)
	a = m.M
	if dv == 0 {
		goto j
	}
	goto i
ba:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h4
	Fn9072(m, b+5616, b+640)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bb
bc:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ib
	Fn9072(m, b+5616, b+624)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto bd
be:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = in
	Fn9072(m, b+5616, b+576)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bf
bj:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iv
	Fn9072(m, b+2912, b+544)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = p
	if p&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iI
	Fn9072(m, b+5616, b+512)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto O
P:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iP
	Fn9072(m, b+5616, b+496)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto Q
R:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i0
	Fn9072(m, b+5616, b+448)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, bX, bY, bZ, f, e, d, b0, b1, b2, C, b3, b4, b5, b6 int32
	var D, b7, b8, b9, ca, E, cb, cc, cd, ce, F, cf, cg, ch, ci, G int32
	var cj, ck, cl, cm, cn, co, H, I, cp, cq, cr, cs, J, ct, cu, cv int32
	var cw, cx, K, cy, cz, cA, L, cB, cC, cD, cE, cF, cG, cH, N, O int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, P, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var Q, R, dd, de, df, S, T, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var c, dR, dS, U, dT, dU, V, dV, dW, dX, dY, dZ, W, d0, d1, X int64
	var Y, d2, d3, Z, aa, d4, d5, ab, d6, d7, ac, ad, d8, d9, ae, ea int64
	var eb, u, ec, af, ed, ee, ag, ef, eg, ah, ai, eh, ei, ej, ek, el int64
	var aj, em, en, ak, eo, ep, al, eq, er, es, am, et, eu, an, ev, ew int64
	var ao, ex, ap, ey, ez, aq, eA, eB, ar, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, k, eM, eN, eO, eP, eQ, eR, eS, eT, eU, as, at, v int64
	var eV, eW, eX, eY, eZ, e0, au, e1, e2, e3, av, aw, e4, e5, l, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ax, ff, fg, fh, fi, fj, fk, fl int64
	var ay, az, aA, fm, fn, aB, aC, fo, fp, fq, fr, fs, ft, fu, aD, aE int64
	var aF, fv, fw, aG, aH, fx, fy, fz, fA, fB, fC, fD, aI, aJ, aK, fE int64
	var fF, aL, aM, fG, fH, fI, fJ, fK, fL, fM, aN, aO, aP, fN, fO, fP int64
	var fQ, fR, fS, fT, w, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aQ, aR int64
	var aS, f3, f4, aT, aU, aV, f5, f6, aW, f7, f8, f9, ga, gb, gc, gd int64
	var aX, aY, aZ, a0, ge, gf, a1, gg, gh, a2, gi, gj, gk, gl, gm, a3 int64
	var a4, a5, a6, gn, a7, gp, gq, gr, n, a8, a9, gs, gt, gu, gv, ba int64
	var gw, gx, gy, gz, bb, bc, x, bd, gA, gB, be, gC, gD, gE, o, bf int64
	var bg, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bh, bi, bj, bk, gO, gP int64
	var gQ, bl, bm, bn, gR, gS, gT, gU, bo, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, bp, bq, g, hr, hs, ht, hu int64
	var br, hv, hw, hx, hy, bs, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bt, bu, p int64
	var hW, hX, hY, hZ, bv, bw, h0, h1, h2, bx, by, bz, h3, h4, h5, h6 int64
	var h, h7, q, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, r, iz, iA int64
	var iB, iC, bA, bB, i, iD, iE, iF, iG, bC, iH, iI, iJ, iK, j, iL int64
	var s, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, bD, bE, t, i8, i9, ja, jb, bF int64
	var jc, bG, bH, bI, bJ, jd, je, jf, bK, bL, bM, jg, jh, ji, bN, jj float64
	var bO, jk, jl, jm, bP, bQ, bR, bS, bT, bU, y, z, bV, A, B float64
	bW = m.G0
	b = bW - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bX-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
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
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dS
	Fn10157(m, b+3552, b+1872, 125304, 5728776)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jc)
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch b0 + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695173860469768192
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bS
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bw
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h2
	Fn10157(m, b+5616, b+704, 747848, 5729280)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	Fn3944(m, b+3392, l1, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bz+-1) {
		goto L
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto i
	}
j:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iK
	Fn10157(m, b+5616, b+528, 747848, 5729568)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iL
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(3152)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iN
O:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iS&4294967167 != 67 {
		goto P
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iU
Q:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i0
	Fn10157(m, b+3472, b+480, 724936, 5729640)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i2
	Fn9896(m, b+3456, b+464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i3&4294967167 != 67 {
		goto R
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i5
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bE
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695170768093315072
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695171042971222016
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bF
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bS = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bk
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gQ
	Fn10157(m, b+5616, b+1040, 747848, 5729784)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	Fn3944(m, b+3344, l1, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bn+-1) {
		goto S
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto o
	}
p:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hy
	Fn10157(m, b+5616, b+864, 747848, 5730072)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hz
	if bs&4294967167 != 67 {
		goto T
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hB
U:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hG&4294967167 != 67 {
		goto V
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hI
W:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hO
	Fn10157(m, b+3488, b+816, 725136, 5730144)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hQ
	Fn9896(m, b+3472, b+800)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hR&4294967167 != 67 {
		goto X
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hT
Y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bu
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695171180410175488
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695171042971222016
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bv
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bP = float64(127448)
	goto n
d:
	be = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	jm = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gE
	Fn10157(m, b+3488, b+368, 473728, 5729136)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bf = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gI
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gJ&4294967167 != 67 {
		goto Z
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gL
aa:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695170424495931392
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bO
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a6
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gn
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gp
	jk = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jk
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gr
	Fn10157(m, b+3424, b+1696, 212688, 5731080)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gv
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jl
	if ba&4294967167 != 67 {
		goto ab
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gx
ac:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bc
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bd
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bd
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bO = float64(806296)
	goto r
ad:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gh
	Fn10157(m, b+5616, b+1568, 747848, 5731224)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gi
	if a2&4294967167 != 67 {
		goto ae
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gk
af:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695174066628198400
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a0
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gf
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	da = Fn10130(m, b+1600, b+1584)
	a = m.M
	if da != 0 {
		goto ad
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695173654311337984
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gd
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f7 != aW {
		goto ai
	}
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jj, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f6
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto u
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695172829677617152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f4
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto w
al:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fn
	Fn10157(m, b+5616, b+1376, 444352, 5730360)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cQ = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cQ == 0 {
		goto am
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fp
	Fn10157(m, b+3520, b+1344, 722640, 5730432)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fq&4294967167 != 67 {
		goto an
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fs
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695171798885466112
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695171455288082432
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fl
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto x
e:
	bP = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fj
	cN = Fn10003(m, b+1056)
	a = m.M
	if cN != 0 {
		goto q
	}
	goto e
f:
	bS = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fh
	cM = Fn10003(m, b+720)
	a = m.M
	if cM != 0 {
		goto m
	}
	goto f
as:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eY
	Fn10157(m, b+3536, b+400, 473728, 5728992)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cF != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cG = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jf))))
	bK = base.F64_convert_i32_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bK
	bM = bK
au:
	if base.F64_eq(bM, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eI
	L = e + l1
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eJ
	je = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = je
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	Fn10157(m, b+3472, b+64, 45304, 5728920)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eQ&4294967167 != 67 {
		goto av
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eS
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695169737301164032
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695170012179070976
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	Fn9072(m, b+5616, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cw
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ez
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cy = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cy == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eB
	Fn10157(m, b+5616, b+1824, 747848, 5731152)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eC
	if ar&4294967167 != 67 {
		goto ah
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eE
	goto t
K:
	if f != 195 {
		goto aA
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cr
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	et = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eu
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	ct = Fn10130(m, b+1792, b+1776)
	a = m.M
	if ct == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ew
	Fn10157(m, b+5616, b+1760, 212688, 5731008)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ex
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cv)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cn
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
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cp = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cp == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ep
	Fn10157(m, b+5616, b+1504, 748272, 5730936)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eq
	if al&4294967167 != 67 {
		goto ak
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = es
	goto w
I:
	if f != 195 {
		goto aE
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ch
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ee
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	cj = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cj == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eg
	Fn10157(m, b+5616, b+1440, 444352, 5730216)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	cl = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cl == 0 {
		goto al
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ei
	Fn10157(m, b+3520, b+1408, 142880, 5730288)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ej&4294967167 != 67 {
		goto ap
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = el
	goto x
E:
	if f != 195 {
		goto aG
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cd
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d9
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	cf = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cf == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eb
	Fn10157(m, b+5616, b+1072, 723208, 5729712)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ec
	if 1 < uint64(u+-1) {
		goto aq
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b9
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	cb = Fn10130(m, b+768, b+752)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	Fn10157(m, b+3536, b+736, 723208, 5729208)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b5
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b7 = Fn10130(m, b+432, b+416)
	a = m.M
	if b7 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b8 = Fn10130(m, b+160, b+144)
	a = m.M
	if b8 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695173860469768192
	goto c
G:
	if f != 195 {
		goto aM
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b1
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	b3 = Fn10130(m, b+128, b+112)
	a = m.M
	if b3 == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	Fn10157(m, b+3536, b+96, 232304, 5728848)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dX&4294967167 != 67 {
		goto ax
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dZ
	goto z
aM:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b2
	goto aN
aK:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b6
	goto aL
aI:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ca
	goto aJ
aG:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ce
	goto aH
aE:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = ci
	goto aF
aC:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = co
	goto aD
aA:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cs
	goto aB
ay:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cx
	goto az
av:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn9072(m, b+5616, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	jg = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	Fn10157(m, b+3456, b+272, 473728, 5729064)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fa&4294967167 != 67 {
		goto aO
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fc
aP:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ff
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695170149618024448
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bL) != 1 {
		goto d
	}
	goto y
at:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	Fn9872(m, b+3520, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bM = bL
	goto au
aO:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn9072(m, b+5616, b+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aP
am:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fw
	Fn10157(m, b+5616, b+1312, 444352, 5730504)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cU = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cU == 0 {
		goto aR
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fy
	Fn10157(m, b+3520, b+1280, 206696, 5730576)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fz&4294967167 != 67 {
		goto aS
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fB
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695172142482849792
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fu
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ao
aR:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fF
	Fn10157(m, b+5616, b+1248, 444352, 5730648)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cY = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cY == 0 {
		goto aU
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fH
	Fn10157(m, b+3520, b+1216, 137896, 5730720)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fI&4294967167 != 67 {
		goto aV
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fK
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695172486080233472
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fD
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fN
	ji = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = ji
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fP
	Fn10157(m, b+3504, b+1184, 444352, 5730792)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fT
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if w == 0 {
		goto A
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bN
aY:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fY&4294967167 != 67 {
		goto aZ
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f0
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694871426052653056
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fM
	Fn9072(m, b+5616, b+1200)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aW
A:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fV
	Fn10157(m, b+3472, b+1136, 444352, 5730864)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fX
	goto aY
aZ:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f2
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto a0
v:
	bO = float64(806320)
	goto r
ai:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gb
	c7 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 1 {
		goto s
	}
	goto v
ae:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gm
	Fn9072(m, b+5616, b+1552)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto af
ab:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gz
	Fn9072(m, b+2912, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ac
Z:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gN
	Fn9072(m, b+5616, b+288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aa
o:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gU
	Fn10157(m, b+5616, b+992, 747848, 5729856)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bo
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gV
	if bo&4294967167 != 67 {
		goto a1
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gX
a2:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g2&4294967167 != 67 {
		goto a3
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g4
a4:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ha
	Fn10157(m, b+3488, b+944, 725136, 5729928)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hc
	Fn9896(m, b+3472, b+928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hd&4294967167 != 67 {
		goto a5
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hf
a6:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hl
	Fn10157(m, b+3440, b+896, 760424, 5730000)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hm&4294967167 != 67 {
		goto a7
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ho
a8:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bq
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695171180410175488
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695171042971222016
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = br
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = br
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bn == 0 {
		goto p
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gS
	dl = Fn10003(m, b+1008)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto o
a1:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	Fn9072(m, b+5616, b+976)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a2
a3:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g6
	Fn9072(m, b+5616, b+960)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a4
a5:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hh
	Fn9072(m, b+5616, b+912)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a6
a7:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hq
	Fn9072(m, b+5616, b+880)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a8
T:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hD
	Fn9072(m, b+5616, b+848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto U
V:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hK
	Fn9072(m, b+5616, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto W
X:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hV
	Fn9072(m, b+5616, b+784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto Y
i:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h6
	Fn10157(m, b+5616, b+656, 747848, 5729352)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h7
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(3152)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h9
bb:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ie&4294967167 != 67 {
		goto bc
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ih
bd:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = in
	Fn10157(m, b+3472, b+608, 724936, 5729424)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ip
	Fn9896(m, b+3456, b+592)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iq&4294967167 != 67 {
		goto be
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = is
bf:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iy
	Fn10157(m, b+3424, b+560, 760424, 5729496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4694861255570096128
bh:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iA
bi:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bB
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695170768093315072
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695171042971222016
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bC
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bC
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bz == 0 {
		goto j
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h4
	dC = Fn10003(m, b+672)
	a = m.M
	if dC == 0 {
		goto j
	}
	goto i
ba:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ib
	Fn9072(m, b+5616, b+640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bb
bc:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ij
	Fn9072(m, b+5616, b+624)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bd
be:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iu
	Fn9072(m, b+5616, b+576)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bf
bj:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iC
	Fn9072(m, b+2912, b+544)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iP
	Fn9072(m, b+5616, b+512)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto O
P:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iW
	Fn9072(m, b+5616, b+496)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto Q
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i7
	Fn9072(m, b+5616, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bV, b, bW, bX, bY, f, e, d, bZ, b0, b1, C, b2, b3, b4, b5 int32
	var D, b6, b7, b8, b9, E, ca, cb, cc, cd, F, ce, cf, cg, ch, G int32
	var ci, cj, ck, cl, cm, cn, H, I, co, cp, cq, cr, J, cs, ct, cu int32
	var cv, cw, K, cx, cy, cz, L, cA, cB, cC, cD, cE, cF, cG, N, O int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, P, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var Q, R, dc, dd, de, S, T, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var c, dQ, dR, U, dS, dT, V, dU, dV, dW, dX, dY, W, dZ, d0, X int64
	var Y, d1, d2, Z, aa, d3, d4, ab, d5, d6, ac, ad, d7, d8, ae, d9 int64
	var ea, u, eb, af, ec, ed, ag, ee, ef, ah, ai, eg, eh, ei, ej, ek int64
	var aj, el, em, ak, en, eo, al, ep, eq, er, am, es, et, an, eu, ev int64
	var ao, ew, ap, ex, ey, aq, ez, eA, ar, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, k, eL, eM, eN, eO, eP, eQ, eR, eS, eT, as, at, v int64
	var eU, eV, eW, eX, eY, eZ, au, e0, e1, e2, av, aw, e3, e4, l, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, ax, fe, ff, fg, fh, fi, fj, fk int64
	var ay, az, aA, fl, fm, aB, aC, fn, fo, fp, fq, fr, fs, ft, aD, aE int64
	var aF, fu, fv, aG, aH, fw, fx, fy, fz, fA, fB, fC, aI, aJ, aK, fD int64
	var fE, aL, aM, fF, fG, fH, fI, fJ, fK, fL, aN, aO, aP, fM, fN, fO int64
	var fP, fQ, fR, fS, w, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aQ, aR int64
	var aS, f2, f3, aT, aU, aV, f4, f5, aW, f6, f7, f8, f9, ga, gb, gc int64
	var aX, aY, aZ, a0, gd, ge, a1, gf, gg, a2, gh, gi, gj, gk, gl, a3 int64
	var a4, a5, a6, gm, a7, gn, gp, gq, n, a8, a9, gr, gs, gt, gu, ba int64
	var gv, gw, gx, gy, bb, bc, x, gz, gA, bd, gB, gC, gD, o, be, bf int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, bg, bh, bi, bj, gN, gO, gP int64
	var bk, bl, bm, gQ, gR, gS, gT, bn, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, bo, bp, g, hq, hr, hs, ht, bq int64
	var hu, hv, hw, hx, br, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, bs, bt, p, hV int64
	var hW, hX, hY, bu, bv, hZ, h0, h1, bw, bx, by, h2, h3, h4, h5, h int64
	var h6, q, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, r, iy, iz, iA int64
	var iB, bz, bA, i, iC, iD, iE, iF, bB, iG, iH, iI, iJ, j, iK, s int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, bC, bD, t, i7, i8, i9, ja, bE int64
	var jb, bF, bG, bH, bI, jc, jd, je, bJ, bK, bL, jf, jg, jh, bM, ji float64
	var bN, jj, jk, jl, bO, bP, bQ, bR, bS, bT, y, z, bU, A, B float64
	bV = m.G0
	b = bV - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bW-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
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
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dR
	Fn10157(m, b+3552, b+1872, 125304, 5697456)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jb)
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bZ + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695010308115136512
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bR
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bv
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h1
	Fn10157(m, b+5616, b+704, 747848, 5697960)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	Fn4105(m, b+3392, l1, b+688)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(by+-1) {
		goto L
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto i
	}
j:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iJ
	Fn10157(m, b+5616, b+528, 747848, 5698248)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iK
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(3152)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iM
O:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iR&4294967167 != 67 {
		goto P
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iT
Q:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iZ
	Fn10157(m, b+3472, b+480, 724936, 5698320)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	Fn9896(m, b+3456, b+464)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i2&4294967167 != 67 {
		goto R
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i4
l:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bD
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695006597263392768
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695007147019206656
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bE
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bR = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bj
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gP
	Fn10157(m, b+5616, b+1040, 747848, 5698464)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bk
	Fn4105(m, b+3344, l1, b+1024)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bm+-1) {
		goto S
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto o
	}
p:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hx
	Fn10157(m, b+5616, b+864, 747848, 5698752)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = br
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hy
	if br&4294967167 != 67 {
		goto T
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hA
U:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hF&4294967167 != 67 {
		goto V
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hH
W:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hN
	Fn10157(m, b+3488, b+816, 725136, 5698824)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hP
	Fn9896(m, b+3472, b+800)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hQ&4294967167 != 67 {
		goto X
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hS
Y:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bt
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695007284458160128
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695007147019206656
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bu
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bO = float64(127448)
	goto n
d:
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	jl = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gD
	Fn10157(m, b+3488, b+368, 473728, 5697816)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	be = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gH
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gI&4294967167 != 67 {
		goto Z
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gK
aa:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695006116227055616
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bN
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a6
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gm
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gn
	jj = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jj
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gq
	Fn10157(m, b+3424, b+1696, 212688, 5699760)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gu
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jk
	if ba&4294967167 != 67 {
		goto ab
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gw
ac:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bc
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695009758359322624
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bN = float64(474904)
	goto r
ad:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gg
	Fn10157(m, b+5616, b+1568, 747848, 5699904)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gh
	if a2&4294967167 != 67 {
		goto ae
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gj
af:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695010514273566720
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a0
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ge
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c9 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c9 != 0 {
		goto ad
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695010033237229568
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gc
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f6 != aW {
		goto ai
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(ji, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto u
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695009346042462208
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto w
al:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fm
	Fn10157(m, b+5616, b+1376, 444352, 5699040)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cP = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cP == 0 {
		goto am
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fo
	Fn10157(m, b+3520, b+1344, 722640, 5699112)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fp&4294967167 != 67 {
		goto an
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fr
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695007971652927488
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695007559336067072
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fk
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto x
e:
	bO = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fi
	cM = Fn10003(m, b+1056)
	a = m.M
	if cM != 0 {
		goto q
	}
	goto e
f:
	bR = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fg
	cL = Fn10003(m, b+720)
	a = m.M
	if cL != 0 {
		goto m
	}
	goto f
as:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eX
	Fn10157(m, b+3536, b+400, 473728, 5697672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cE != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	je = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cF = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(je))))
	bJ = base.F64_convert_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bJ
	bL = bJ
au:
	if base.F64_eq(bL, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eH
	L = e + l1
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eI
	jd = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jd
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eK
	Fn10157(m, b+3472, b+64, 45304, 5697600)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eP&4294967167 != 67 {
		goto av
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eR
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695005635190718464
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695005978788102144
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	Fn9072(m, b+5616, b+80)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cv
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ey
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cx = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cx == 0 {
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eA
	Fn10157(m, b+5616, b+1824, 747848, 5699832)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eB
	if ar&4294967167 != 67 {
		goto ah
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eD
	goto t
K:
	if f != 195 {
		goto aA
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cq
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	es = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = et
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cs = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cs == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ev
	Fn10157(m, b+5616, b+1760, 212688, 5699688)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ew
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cu = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jc))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cu)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cm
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
	el = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = em
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	co = Fn10130(m, b+1536, b+1520)
	a = m.M
	if co == 0 {
		goto b
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eo
	Fn10157(m, b+5616, b+1504, 748272, 5699616)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ep
	if al&4294967167 != 67 {
		goto ak
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = er
	goto w
I:
	if f != 195 {
		goto aE
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cg
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ed
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	ci = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ci == 0 {
		goto b
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ef
	Fn10157(m, b+5616, b+1440, 444352, 5698896)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	ck = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ck == 0 {
		goto al
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eh
	Fn10157(m, b+3520, b+1408, 142880, 5698968)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ei&4294967167 != 67 {
		goto ap
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ek
	goto x
E:
	if f != 195 {
		goto aG
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cc
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d8
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	ce = Fn10130(m, b+1104, b+1088)
	a = m.M
	if ce == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ea
	Fn10157(m, b+5616, b+1072, 723208, 5698392)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eb
	if 1 < uint64(u+-1) {
		goto aq
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b8
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d4
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	ca = Fn10130(m, b+768, b+752)
	a = m.M
	if ca == 0 {
		goto b
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d6
	Fn10157(m, b+3536, b+736, 723208, 5697888)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b4
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d0
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b6 = Fn10130(m, b+432, b+416)
	a = m.M
	if b6 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b7 = Fn10130(m, b+160, b+144)
	a = m.M
	if b7 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695010308115136512
	goto c
G:
	if f != 195 {
		goto aM
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b0
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	b2 = Fn10130(m, b+128, b+112)
	a = m.M
	if b2 == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dV
	Fn10157(m, b+3536, b+96, 232304, 5697528)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dW&4294967167 != 67 {
		goto ax
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dY
	goto z
aM:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b1
	goto aN
aK:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b5
	goto aL
aI:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b9
	goto aJ
aG:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cd
	goto aH
aE:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = ch
	goto aF
aC:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cn
	goto aD
aA:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cr
	goto aB
ay:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cw
	goto az
av:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eT
	Fn9072(m, b+5616, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	jf = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	Fn10157(m, b+3456, b+272, 473728, 5697744)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e4
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e8
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e9&4294967167 != 67 {
		goto aO
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fb
aP:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fe
	jg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695005635190718464
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bK) != 1 {
		goto d
	}
	goto y
at:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eZ
	Fn9872(m, b+3520, b+384)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bL = bK
	goto au
aO:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	Fn9072(m, b+5616, b+176)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aP
am:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fv
	Fn10157(m, b+5616, b+1312, 444352, 5699184)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cT = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cT == 0 {
		goto aR
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	Fn10157(m, b+3520, b+1280, 206696, 5699256)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fy&4294967167 != 67 {
		goto aS
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fA
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695008383969787904
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ft
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ao
aR:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fE
	Fn10157(m, b+5616, b+1248, 444352, 5699328)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cX = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cX == 0 {
		goto aU
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fG
	Fn10157(m, b+3520, b+1216, 137896, 5699400)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fH&4294967167 != 67 {
		goto aV
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fJ
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695008796286648320
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fC
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fM
	jh = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jh
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fO
	Fn10157(m, b+3504, b+1184, 444352, 5699472)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if w == 0 {
		goto A
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bM
aY:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fX&4294967167 != 67 {
		goto aZ
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fZ
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4695009208603508736
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fL
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aW
A:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fU
	Fn10157(m, b+3472, b+1136, 444352, 5699544)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fW
	goto aY
aZ:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f1
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto a0
v:
	bN = float64(0)
	goto r
ai:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ga
	c6 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 1 {
		goto s
	}
	goto v
ae:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gl
	Fn9072(m, b+5616, b+1552)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto af
ab:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gy
	Fn9072(m, b+2912, b+1616)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ac
Z:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gM
	Fn9072(m, b+5616, b+288)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aa
o:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gT
	Fn10157(m, b+5616, b+992, 747848, 5698536)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bn
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gU
	if bn&4294967167 != 67 {
		goto a1
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gW
a2:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g1&4294967167 != 67 {
		goto a3
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g3
a4:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g9
	Fn10157(m, b+3488, b+944, 725136, 5698608)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hb
	Fn9896(m, b+3472, b+928)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hc&4294967167 != 67 {
		goto a5
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = he
a6:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hk
	Fn10157(m, b+3440, b+896, 760424, 5698680)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hl&4294967167 != 67 {
		goto a7
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hn
a8:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bp
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695007284458160128
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695006872141299712
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bq
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bq
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bm == 0 {
		goto p
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gR
	dk = Fn10003(m, b+1008)
	a = m.M
	if dk == 0 {
		goto p
	}
	goto o
a1:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gY
	Fn9072(m, b+5616, b+976)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a2
a3:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g5
	Fn9072(m, b+5616, b+960)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a4
a5:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hg
	Fn9072(m, b+5616, b+912)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a6
a7:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hp
	Fn9072(m, b+5616, b+880)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto a8
T:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hC
	Fn9072(m, b+5616, b+848)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto U
V:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hJ
	Fn9072(m, b+5616, b+832)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto W
X:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hU
	Fn9072(m, b+5616, b+784)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto Y
i:
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h5
	Fn10157(m, b+5616, b+656, 747848, 5698032)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h6
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(3152)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h8
bb:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if id&4294967167 != 67 {
		goto bc
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ig
bd:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = im
	Fn10157(m, b+3472, b+608, 724936, 5698104)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = io
	Fn9896(m, b+3456, b+592)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ip&4294967167 != 67 {
		goto be
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ir
bf:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ix
	Fn10157(m, b+3424, b+560, 760424, 5698176)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bU) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695007009580253184
bh:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iz
bi:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bA
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695006597263392768
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695006872141299712
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bB
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bB
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if by == 0 {
		goto j
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h3
	dB = Fn10003(m, b+672)
	a = m.M
	if dB == 0 {
		goto j
	}
	goto i
ba:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ia
	Fn9072(m, b+5616, b+640)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto bb
bc:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ii
	Fn9072(m, b+5616, b+624)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bd
be:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = it
	Fn9072(m, b+5616, b+576)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bf
bj:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iB
	Fn9072(m, b+2912, b+544)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iO
	Fn9072(m, b+5616, b+512)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto O
P:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iV
	Fn9072(m, b+5616, b+496)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto Q
R:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i6
	Fn9072(m, b+5616, b+448)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aR, b, aS, aT, aU, aV, aW, aX, aY, aZ, a0, h, x, a1, a2, a3 int32
	var a4, a5, l, a6, a7, y, e, a8, a9, z, ba, bb, A, f, bc, bd int32
	var B, be, bf, bg, bh, i, d, bi, bj, bk, bl, C, D, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, n, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, o, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd int32
	var c, ce, cf, cg, ch, E, F, ci, cj, ck, cl, cm, cn, co, cp, G int64
	var cq, cr, cs, ct, cu, cv, cw, cx, H, cy, cz, I, cA, cB, cC, cD int64
	var cE, J, K, cF, cG, cH, cI, cJ, cK, cL, L, N, O, cM, cN, cO int64
	var cP, j, k, cQ, cR, P, cS, cT, cU, cV, cW, cX, Q, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var R, dh, di, dj, S, dk, dl, dm, T, dn, U, V, do, dp, dq, dr int64
	var W, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, X, Y, Z, aa, ab, ac int64
	var dR, dS, ad, ae, af, ag, dT, dU, ah, ai, p, dV, dW, dX, dY, dZ int64
	var d0, d1, aj, d2, ak, d3, d4, d5, d6, d7, al, am, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, an, ao, ap, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, aq, ar, as, at, ev, ew, ex, ey, au, av int64
	var ez, eA, eB, eC, aw, ax, q, eD, eE, eF, eG, eH, ay, az, aA, eI int64
	var eJ, eK, aB, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var r, s, aC, fe, ff, fg, aD, fh, aE, aF, aG, fi, aH, aI, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, aJ, aK, aL, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, t, u, fU, fV, fW, fX, aM int64
	var aN, aO, aP, aQ, fY, v, w, fZ, f0, f1, f2, g, f3, f4, f5, f6 float64
	var f7, f8, f9, ga, gb, gc, gd, ge float64
	aR = m.G0
	b = aR - 4704
	m.G0 = b
	if 33030144 <= uint32(b+2656) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aS-(b+2656)) < 131073 {
		goto f
	}
	Fn8678(m, b+2656)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ch
	Fn10157(m, b+2608, b+1984, 641656, 5419536)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = F
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cl
	Fn9870(m, b+2576, b+1968, b+1952, b+1936)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cn
	Fn10157(m, b+2560, b+1920, 368, 5419608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cp
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(G+-1) {
		goto i
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l6)))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	f3 = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = R
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dh
	Fn10157(m, b+2592, b+1504, 180392, 5424144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = g
	di = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dj
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	f4 = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dk
	Fn10157(m, b+2528, b+1488, 179528, 5424216)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = g
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dm
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	f5 = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = T
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dn
	Fn10157(m, b+2464, b+1472, 183536, 5424288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	do = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dr
	Fn9870(m, b+2432, b+1456, b+1440, b+1424)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	C = 0
	D = Fn10106(m, C, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+D))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(D)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = W
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dy
	Fn9876(m, b+2400, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dA
	Fn5829(m, b+2384, b+1344)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	Fn10157(m, b+2352, b+1328, 214592, 5424936)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dE
	Fn5829(m, b+2336, b+1312)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dO
	Fn9933(m, b+2368, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dQ
	Fn10157(m, b+2144, b+1216, 428544, 5425008)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	Fn10157(m, b+2144, b+1200, 214592, 5425080)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Z
	Fn10157(m, b+2144, b+1184, 97528, 5425152)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	bu = Fn10129(m, b+1168, 99848, 24)
	a = m.M
	if bu != 0 {
		goto c
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dS
	Fn10157(m, b+2144, b+1152, 214592, 5425224)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	Fn10157(m, b+2144, b+1136, 97528, 5425296)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = af
	bx = Fn10129(m, b+1120, 98528, 19)
	a = m.M
	if bx == 0 {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dU
	Fn10157(m, b+2144, b+1104, 214592, 5425368)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	Fn10157(m, b+2144, b+1088, 111736, 5425440)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = p
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dV
	if p == 0 {
		goto c
	}
	if p != 7 {
		goto j
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(f6) == 0 {
		goto c
	}
j:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dZ
	Fn10157(m, b+2144, b+1072, 435256, 5425512)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = g
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	f7 = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aj
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d2
	Fn10157(m, b+2496, b+1056, 195976, 5425584)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	n = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ak
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d3
	Fn10157(m, b+2144, b+1040, 196040, 5425656)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d7
	Fn10157(m, b+2144, b+1024, 214592, 5425728)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = al
	Fn10157(m, b+2384, b+1008, 111736, 5425800)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ef
	Fn9876(m, b+2048, b+992, b+976, b+960, b+944)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eh
	Fn10112(m, n, 0, b+928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+n))) = 1
	an = 4683242784918863872
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(n)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	em = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	Fn9876(m, b+2336, b+912, b+896, b+880, b+864)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ep
	Fn9870(m, b+2144, b+848, b+832, b+816)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	m.G0 = b + 4704
	return
a:
	return
g:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ct
	Fn10157(m, b+2624, b+1888, 103928, 5419680)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cx
	Fn9881(m, b+2160, b+1872, b+1856)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(H+-1) {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	x = h + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1120)))
	fY = *(*float64)(unsafe.Add(a, uint32(x)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cA
	Fn10157(m, b+2592, b+1824, 487464, 5419752)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cE
	Fn10157(m, b+2144, b+1808, 97528, 5419824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = J
	a3 = Fn10129(m, b+1792, 98528, 19)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(a3)
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cG
	Fn10157(m, b+2528, b+1776, 97528, 5419896)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if cH&4294967167 != 67 {
		goto m
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cJ
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4694226631202439168
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4694336857243123712
	Fn10143(m, b+2496, 3, b+2096)
	a = m.M
	l = Fn10106(m, 0, 2)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cN
	Fn10157(m, b+2480, b+1744, 214592, 5419968)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cP
	Fn10157(m, b+2464, b+1728, 128032, 5420040)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if j == 0 {
		goto o
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if j != 7 {
		k = j
		w = v
		goto h
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		k = j
		w = v
		goto h
	}
o:
	k = 7
	w = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cQ
	y = 3
	Fn9120(m, b+2416, y)
	a = m.M
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = h + base.I32_trunc_sat_f64_u(fZ)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = f0
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cR)
	a9 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	if z != 0 {
		goto p
	}
	ba = Fn10115(m, 708968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(ba)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = P
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cU
	Fn9394(m, b+2144, b+1712, 2468328, b+1696)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
q:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cW
	Fn10112(m, l, 0, b+1680)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+l))) = 1
	A = 3
	Fn9120(m, b+2384, A)
	a = m.M
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	f = h + base.I32_trunc_sat_f64_u(f1)
	bc = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694336376206786560
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = f2
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cX)
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if B != 0 {
		goto r
	}
	be = Fn10115(m, 709008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(be)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Q
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c0
	Fn9394(m, b+2144, b+1664, 2468400, b+1648)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
s:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c8
	Fn9876(m, b+2144, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = de
	Fn3645(m, b+2144, l1, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
i:
	if G == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cr
	aX = Fn10003(m, b+1904)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto g
k:
	if H == 0 {
		goto b
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cz
	a0 = Fn10003(m, b+1840)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto l
m:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cL
	Fn9072(m, b+2144, b+1760)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto s
c:
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eu
	Fn10157(m, b+2144, b+800, 428544, 5425872)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	Fn10157(m, b+2144, b+784, 214592, 5425944)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	Fn10157(m, b+2544, b+768, 97528, 5426016)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ew
	bL = Fn10129(m, b+752, 99848, 24)
	a = m.M
	if bL == 0 {
		goto e
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ey
	Fn10157(m, b+2144, b+736, 214592, 5426088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	Fn10157(m, b+2512, b+720, 97528, 5426160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eA
	bO = Fn10129(m, b+704, 97848, 23)
	a = m.M
	if bO != 0 {
		goto e
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eC
	Fn10157(m, b+2144, b+688, 214592, 5426232)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	Fn10157(m, b+2144, b+672, 111736, 5426304)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = q
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eD
	if q == 0 {
		goto e
	}
	if q != 7 {
		goto t
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(f9) == 0 {
		goto e
	}
t:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eH
	Fn10157(m, b+2144, b+656, 455472, 5426376)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ay
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	ga = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aA
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eI
	Fn10157(m, b+2448, b+640, 182456, 5426448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eK
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	gb = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aB
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eL
	Fn10157(m, b+2384, b+624, 183536, 5426520)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eP
	Fn10157(m, b+2336, b+608, 214592, 5426592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR
	Fn10157(m, b+2320, b+592, 111736, 5426664)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	Fn10157(m, b+2304, b+576, 368, 5426736)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eZ
	Fn9870(m, b+2288, b+560, b+544, b+528)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e5
	Fn9870(m, b+2272, b+512, b+496, b+480)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e8
	Fn9870(m, b+2144, b+464, b+448, b+432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fd
	Fn10157(m, b+2144, b+416, 428544, 5426808)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	Fn10157(m, b+2496, b+400, 435256, 5426880)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	gc = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fe
	Fn10157(m, b+2144, b+384, 195976, 5426952)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fg
	o = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = g
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	gd = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fh
	Fn10157(m, b+2144, b+368, 196040, 5427024)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aF
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1680)))
	ge = *(*float64)(unsafe.Add(a, uint32(d)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fi
	Fn10157(m, b+2144, b+352, 183536, 5427096)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aH
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	Fn10157(m, b+2256, b+336, 214592, 5427168)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fm
	Fn10157(m, b+2240, b+320, 111736, 5427240)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fo
	Fn10157(m, b+2224, b+304, 368, 5427312)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fu
	Fn9870(m, b+2208, b+288, b+272, b+256)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fC
	Fn9876(m, b+2016, b+240, b+224, b+208, b+192)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	Fn10112(m, o, 0, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+o))) = 1
	aJ = 4683242784918863872
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(o)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fJ
	Fn9876(m, b+2176, b+160, b+144, b+128, b+112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fP
	Fn9870(m, b+2144, b+96, b+80, b+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
e:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fT
	Fn10157(m, b+2144, b+48, 435256, 5427384)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = fX
	Fn9870(m, b+2144, b+32, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var cZ, a, c0, c1, an, d, A, c2, B, L, c3, ao, ap, aq, c4, ar int32
	var C, c5, D, N, c6, as, at, au, c7, c8, c9, da, av, O, g, aw int32
	var db, dc, ax, dd, P, de, df, dg, ay, dh, di, dj, dk, az, Q, h int32
	var aA, dl, dm, aB, dn, R, do, dp, dq, aC, aD, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, aE, E, dO, F, S, dP, aF, aG, aH, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, aI, T, i, aJ, dY, dZ, aK, d0, U, d1, d2, d3, aL int32
	var aM, d4, d5, d6, v, G, d7, d8, d9, V, ea, eb, ec, ed, ee, w int32
	var H, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, aN, f, er int32
	var es, aO, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, aP, W, aQ, e int32
	var aR, eD, eE, aS, eF, X, eG, eH, eI, aT, aU, eJ, eK, eL, eM, eN int32
	var x, j, eO, eP, eQ, eR, eS, eT, Y, eU, eV, eW, eX, eY, eZ, e0 int32
	var I, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var c, e9, fa, fb, fc, aV, aW, fd, fe, ff, fg, fh, fi, Z, aa, fj int64
	var fk, fl, fm, fn, fo, fp, fq, aX, aY, fr, aZ, fs, ft, fu, fv, k int64
	var fw, fx, fy, fz, l, a0, a1, fA, fB, fC, fD, fE, fF, fG, ab, a2 int64
	var a3, a4, fH, fI, a5, a6, n, fJ, fK, o, a7, a8, fL, fM, fN, fO int64
	var fP, fQ, fR, a9, ba, fS, fT, fU, fV, bb, bc, fW, fX, bd, be, bf int64
	var bg, bh, bi, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bj, bk, f8 int64
	var f9, bl, bm, ga, gb, gc, gd, ge, gf, bn, bo, gg, gh, bp, bq, gi int64
	var gj, br, bs, gk, gl, bt, gm, gn, gp, gq, bu, bv, gr, gs, bw, bx int64
	var by, bz, gt, gu, bA, gv, gw, gx, gy, bB, gz, gA, gB, ac, bC, bD int64
	var bE, gC, gD, bF, bG, p, gE, gF, q, bH, bI, gG, gH, gI, gJ, gK int64
	var bJ, bK, gL, bL, gM, gN, gO, ad, ae, bM, bN, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, bO, bP, bQ, bR, g1, g2, bS, bT, bU int64
	var g3, bV, g4, g5, g6, J, bW, g7, g8, bX, bY, g9, ha, bZ, b0, hb int64
	var hc, hd, he, hf, hg, hh, hi, b1, b2, hj, hk, af, hl, hm, b3, b4 int64
	var hn, ho, hp, hq, hr, hs, b5, b6, ht, hu, b7, hv, b8, b9, t, ca int64
	var hw, hx, cb, cc, u, cd, hy, hz, hA, hB, ce, hC, hD, cf, hE, hF int64
	var hG, hH, hI, hJ, hK, cg, ch, hL, hM, hN, hO, ci, cj, ck, cl, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, ag, cm, cn, co, hZ, h0, cp int64
	var cq, cr, r, h1, h2, s, cs, ct, h3, h4, h5, h6, h7, cu, cv, ah int64
	var ai, h8, h9, ia, ib, ic, id, ie, ig, cw, cx, ih, cy, ii, ij, ik int64
	var cz, cA, il, im, in, io, ip, iq, cB, cC, ir, is, it, iu, K, iv int64
	var iw, ix, iy, iz, y, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, cD int64
	var cE, iK, iL, cF, cG, iM, cH, iN, cI, cJ, iO, iP, iQ, iR, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, aj, i0, i1, i2, i3, i4, i5, cK, cL, ak int64
	var al, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, cM, cN, jk, jl, jm, cO, cP, jn, jo, jp float64
	var jq, jr, cQ, cR, js, jt, ju, cS, cT, jv, jw, cU, jx, jy, jz, jA float64
	var jB, cV, jC, cW, cX, jD, am, jE, z, cY float64
	cZ = m.G0
	a = cZ - 4880
	m.G0 = a
	if 33030144 <= uint32(a+2832) {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(c0-(a+2832)) < 131073 {
		goto D
	}
	Fn8678(m, a+2832)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
D:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	an = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	je = *(*float64)(unsafe.Add(b, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if e9 == 7 {
		goto O
	}
	A = an
P:
	if A == 0 {
		B = an
		goto Q
	}
	c2 = int32(*(*uint16)(unsafe.Add(b, uint32(d+A)+6)))
	B = c2
Q:
	if B == 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(b, uint32(d+B<<2&28)+uint32(_consts[10])))
	if int32(uint32(L)>>16) != B {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(d+A)+12))
	ao = d + c3
	ap = L & 65535
	aq = ap << 3
	fa = int64(*(*uint8)(unsafe.Add(b, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fa
	jf = *(*float64)(unsafe.Add(b, uint32(ao+aq+L&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = jf
R:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aV
	fd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = fe
	ar = 0
	jg = *(*float64)(unsafe.Add(b, uint32(l2)))
	ff = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if ff == 7 {
		goto S
	}
	C = ar
T:
	if C == 0 {
		D = ar
		goto U
	}
	c5 = int32(*(*uint16)(unsafe.Add(b, uint32(d+C)+6)))
	D = c5
U:
	if D == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(b, uint32(d+D<<2&28)+uint32(_consts[11])))
	if int32(uint32(N)>>16) != D {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(d+C)+12))
	as = d + c6
	at = N & 65535
	au = at << 3
	fg = int64(*(*uint8)(unsafe.Add(b, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fg
	jh = *(*float64)(unsafe.Add(b, uint32(as+au+N&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = jh
V:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aa
	fj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fo
	Fn9876(m, a+2784, a+2096, a+2080, a+2064, a+2048)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fq
	Fn10157(m, a+2800, a+2032, 889784, 6077904)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aY
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fr
	aZ = aY & 4294967295
	if aZ == 72 {
		goto W
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ft
	Fn9115(m, a+2752, a+2016)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fv
	Fn10116(m, a+2000)
	b = m.M
W:
	ji = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	av = base.I32_trunc_sat_f64_u(ji)
	O = d + av
	g = 0
X:
	if aZ != 72 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(b, uint32(O)))
	if aw <= g {
		goto f
	}
	if uint32(aw) <= uint32(g) {
		goto g
	}
	db = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(db) <= uint32(g) {
		goto g
	}
	dc = *(*int32)(unsafe.Add(b, uint32(O)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+dc+g<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = k
h:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = cG
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = iM
	if base.I32_wrap_i64(cG) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(av)
	cH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cH
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = iN
	Fn9424(m, a+2704, a+208, g)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
aa:
	I = g + 1
i:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cI
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = iP
	Fn10157(m, a+2400, a+192, 726720, 6077976)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iT
	Fn10157(m, a+2688, a+176, 183536, 6078048)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = iV
	Fn10157(m, a+2672, a+160, 593888, 6078120)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iZ
	Fn9900(m, a+2400, a+144, a+128)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if aj == 0 {
		goto G
	}
	cY = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if aj != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto G
	}
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aj
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = cY
ac:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cK
	Fn10157(m, a+2400, a+80, 683616, 6078336)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ak
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ak
	i8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jd
	Fn9933(m, a+2400, a+64, a+48, a+32, a+16, a)
	b = m.M
	e8 = m.ExcPending
	if e8 == 0 {
		g = I
		goto X
	}
a:
	return
O:
	A = base.I32_trunc_sat_f64_u(je)
	goto P
E:
	fb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fc
	Fn9162(m, a+2400, a+2128, 245536, 6077760)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto R
S:
	C = base.I32_trunc_sat_f64_u(jg)
	goto T
F:
	fh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fi
	Fn9162(m, a+2400, a+2112, 889720, 6077832)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto V
g:
	cF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cF
	goto h
f:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if fC != 0 {
		goto ad
	}
	jk = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.I32_trunc_sat_f64_u(jk) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	b = m.M
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fE
	Fn9116(m, a+2400, a+1952)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
ae:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fG
	Fn10157(m, a+2400, a+1936, 884168, 6078408)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ab
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = a2
	a4 = ab & 4294967295
	if a4 == 72 {
		goto af
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fI
	Fn9115(m, a+2400, a+1920)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a5
	Fn10116(m, a+1904)
	b = m.M
af:
	jl = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	az = base.I32_trunc_sat_f64_u(jl)
	Q = d + az
	h = 0
ag:
	if a4 != 72 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aA <= h {
		goto j
	}
	if uint32(aA) <= uint32(h) {
		goto k
	}
	dl = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(dl) <= uint32(h) {
		goto k
	}
	dm = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+dm+h<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = n
l:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bU
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = g3
	if base.I32_wrap_i64(bU) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(az)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bV
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = g4
	Fn9424(m, a+2400, a+1120, h)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = g6
aj:
	w = a + 2704
	H = h + 1
m:
	J = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = J
	bW = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = J
	if J == 0 {
		goto H
	}
	if J != 7 {
		goto ak
	}
	jw = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		goto H
	}
ak:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = g8
	Fn10157(m, a+2400, a+1104, 594416, 6078480)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bX
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ha
	Fn10157(m, a+2400, a+1088, 692976, 6078552)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bZ
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hc
	Fn10157(m, a+2400, a+1072, 726720, 6078624)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hg
	Fn10157(m, a+2656, a+1056, 183536, 6078696)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hi
	Fn10157(m, a+2400, a+1040, 593888, 6078768)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b2
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b1
	Fn9900(m, a+2400, a+1024, a+1008)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if af == 0 {
		goto I
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if af != 7 {
		goto al
	}
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto I
	}
al:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = af
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = cU
am:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hs
	Fn10157(m, a+2400, a+960, 592120, 6078984)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b5
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hu
	Fn9900(m, a+2528, a+944, a+928)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b7
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hv
	if base.I32_wrap_i64(b7) != 0 {
		goto J
	}
	jx = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	if base.I32_trunc_sat_f64_u(jx) != 0 {
		goto J
	}
	b8 = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = b8
	b9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = b9
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = t
	ca = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = t
	Fn8869(m, a+2400, a+912, a+896, a+880)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hx
	cb = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cb
	cc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cc
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = u
	cd = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = u
	Fn8869(m, a+2400, a+864, a+848, a+832)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hz
	aN = 5
	Fn9120(m, a+2400, aN)
	b = m.M
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hB
	jy = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	f = d + base.I32_trunc_sat_f64_u(jy)
	ce = 0
	*(*int64)(unsafe.Add(b, uint32(f)+32)) = ce
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4695886206565613568
	er = 707
	*(*uint16)(unsafe.Add(b, uint32(f)+16)) = uint16(er)
	jz = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = jz
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(hC)
	jA = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = jA
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(hD)
	es = 2
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(es)
	*(*int64)(unsafe.Add(b, uint32(f)+56)) = ce
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(aN)
	aO = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[12])))
	if aO != 0 {
		goto an
	}
	et = Fn10115(m, 892832)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(et)
	cf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cf
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hG
	Fn9394(m, a+2400, a+816, 2610528, a+800)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
ao:
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hK
	Fn10157(m, a+2400, a+784, 592120, 6079056)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cg
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hO
	Fn9901(m, a+2400, a+768, a+752, a+736)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
J:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ci
	Fn10157(m, a+2400, a+720, 692976, 6079128)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ck
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hQ
	Fn5873(m, a+2640, a+704, a+688)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(b, uint32(a)+2680))
	if ez == 0 {
		goto ap
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hU
	Fn9166(m, a+2400, a+672, 692976, a+656, 6079200, 1)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hY
	Fn10157(m, a+2400, a+640, 889784, 6079272)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ag
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = cm
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = cm
	co = ag & 4294967295
	if co == 72 {
		goto aq
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h0
	Fn9115(m, a+2400, a+624)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cp
	Fn10116(m, a+608)
	b = m.M
aq:
	jB = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	aP = base.I32_trunc_sat_f64_u(jB)
	W = d + aP
	cV = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	aQ = base.I32_wrap_i64(cr)
	e = 0
c:
	if co != 72 {
		goto ar
	}
	aR = *(*int32)(unsafe.Add(b, uint32(W)))
	if aR <= e {
		goto n
	}
	if uint32(aR) <= uint32(e) {
		goto o
	}
	eD = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(eD) <= uint32(e) {
		goto o
	}
	eE = *(*int32)(unsafe.Add(b, uint32(W)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+eE+e<<3)))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = r
p:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cx
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ih
	if base.I32_wrap_i64(cx) != 0 {
		goto at
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(aP)
	cy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cy
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ii
	Fn9424(m, a+2400, a+448, e)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ik
at:
	x = a + 2544
	j = e + 1
q:
	cz = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cz
	il = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = im
	Fn10157(m, a+2400, a+432, 726720, 6079344)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = iq
	Fn10157(m, a+2400, a+416, 183536, 6079416)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cB
	Fn10157(m, a+2480, a+400, 593888, 6079488)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = iu
	Fn9900(m, a+2400, a+384, a+368)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if K == 0 {
		goto au
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if K != 7 {
		y = K
		z = am
		goto K
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		y = K
		z = am
		goto K
	}
au:
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = iw
	Fn10157(m, a+2464, a+352, 183536, 6079560)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = iy
	Fn10157(m, a+2400, a+336, 593888, 6079632)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	jE = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	y = iz
	z = jE
K:
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = y
	if y != 1 {
		goto av
	}
	if cr != 1 {
		goto d
	}
	if base.F64_eq(z, cV) != 0 {
		e = j
		goto c
	}
d:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iJ
	Fn10157(m, a+2400, a+256, 319032, 6079704)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cD
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iL
	Fn9887(m, a+2400, a+240, a+224)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	e = j
	goto c
Y:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fx
	Fn9207(m, a+2400, a+1984)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = fz
	jj = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	P = d + base.I32_trunc_sat_f64_u(jj)
	de = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(de) < 3 {
		goto r
	}
	df = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(df) <= 2 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(b, uint32(P)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dg)+16))
	if l == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(l) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = l
s:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if 1 < uint64(a1+-1) {
		goto ax
	}
	cM = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		I = g
		goto i
	}
	goto f
Z:
	if k&4398046511104 != 0 {
		ax = a + 2400
		*(*int64)(unsafe.Add(b, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
r:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = a0
	goto s
aw:
	if l&4398046511104 != 0 {
		ay = a + 2368
		*(*int64)(unsafe.Add(b, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto s
ax:
	if a1 == 0 {
		I = g
		goto i
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fB
	dh = Fn10003(m, a+1968)
	b = m.M
	if dh == 0 {
		I = g
		goto i
	}
	goto f
H:
	Fn10017(m, 42, 96968)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bT
	goto l
j:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if fN != 0 {
		goto ay
	}
	jn = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.I32_trunc_sat_f64_u(jn) == 0 {
		goto az
	}
ay:
	Fn10117(m)
	b = m.M
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fP
	Fn9116(m, a+2400, a+1856)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
az:
	fQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fR
	Fn10157(m, a+2400, a+1840, 139696, 6079848)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = a9
	du = Fn10129(m, a+1824, 594400, 9)
	b = m.M
	if du == 0 {
		goto L
	}
	dv = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if dv != 7 {
		goto aA
	}
	jo = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(jo) == 0 {
		goto L
	}
aA:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fT
	Fn10157(m, a+2768, a+1808, 726720, 6079920)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fV
	Fn10157(m, a+2400, a+1792, 183536, 6079992)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bb
	Fn10157(m, a+2736, a+1776, 593888, 6080064)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fX
	Fn10157(m, a+2400, a+1760, 594416, 6080136)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bd
	Fn10157(m, a+2400, a+1744, 183536, 6080208)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bf
	Fn10157(m, a+2400, a+1728, 593888, 6080280)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bi
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = f1
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bh
	Fn9901(m, a+2400, a+1712, a+1696, a+1680)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
b:
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(b, uint32(l0))) = bS
	m.G0 = a + 4880
	return
ah:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fK
	Fn9207(m, a+2560, a+1888)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	R = d + base.I32_trunc_sat_f64_u(jm)
	do = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(do) < 3 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(dp) <= 2 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(b, uint32(R)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dq)+16))
	if o == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(o) {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = o
u:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	if 1 < uint64(a8+-1) {
		goto aC
	}
	cO = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		w = a + 2560
		H = h
		goto m
	}
	goto j
ai:
	if n&4398046511104 != 0 {
		aB = a + 2400
		*(*int64)(unsafe.Add(b, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
t:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a7
	goto u
aB:
	if o&4398046511104 != 0 {
		aC = a + 2336
		*(*int64)(unsafe.Add(b, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto u
aC:
	aD = a + 2560
	if a8 == 0 {
		w = aD
		H = h
		goto m
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fM
	dr = Fn10003(m, a+1872)
	b = m.M
	if dr == 0 {
		w = aD
		H = h
		goto m
	}
	goto j
L:
	f2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = f3
	Fn10157(m, a+2768, a+1664, 139696, 6080352)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f5
	dE = Fn10129(m, a+1648, 98904, 14)
	b = m.M
	if dE != 0 {
		goto aD
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f7
	Fn10157(m, a+2400, a+1632, 139696, 6080424)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bj
	dG = Fn10129(m, a+1616, 599464, 10)
	b = m.M
	if dG == 0 {
		goto b
	}
aD:
	f8 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = f9
	Fn10157(m, a+2400, a+1600, 139696, 6080496)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bl
	dI = Fn10129(m, a+1584, 98904, 14)
	b = m.M
	if dI == 0 {
		goto aE
	}
	ga = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gb
	Fn10157(m, a+2720, a+1568, 129200, 6080568)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
aF:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bn
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = gh
	Fn10157(m, a+2400, a+1536, 316048, 6080712)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bp
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gj
	Fn10157(m, a+2400, a+1520, 183536, 6080784)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bs
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = br
	Fn5661(m, a+2176, l1, a+1504, a+1488)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	if bt == 0 {
		goto b
	}
	if bt != 7 {
		goto aG
	}
	jp = *(*float64)(unsafe.Add(b, uint32(a)+2176))
	if base.I32_trunc_sat_f64_u(jp) == 0 {
		goto b
	}
aG:
	aE = 0
	jq = *(*float64)(unsafe.Add(b, uint32(l2)))
	gm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gm == 7 {
		goto aH
	}
	E = aE
aI:
	if E == 0 {
		F = aE
		goto aJ
	}
	dO = int32(*(*uint16)(unsafe.Add(b, uint32(d+E)+6)))
	F = dO
aJ:
	if F == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(b, uint32(d+F<<2&28)+uint32(_consts[13])))
	if int32(uint32(S)>>16) != F {
		goto M
	}
	dP = *(*int32)(unsafe.Add(b, uint32(d+E)+12))
	aF = d + dP
	aG = S & 65535
	aH = aG << 3
	gn = int64(*(*uint8)(unsafe.Add(b, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = gn
	jr = *(*float64)(unsafe.Add(b, uint32(aF+aH+S&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = jr
aK:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bu
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gs
	Fn10157(m, a+2400, a+1456, 183536, 6080928)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bw
	Fn10157(m, a+2400, a+1440, 97528, 6081000)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bz
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = by
	Fn5872(m, a+2432, a+1424, a+1408)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if 1 < uint64(bA+-1) {
		goto aL
	}
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto N
	}
e:
	gA = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gB
	Fn10157(m, a+2400, a+1360, 459608, 6081144)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ac
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bC
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bC
	bE = ac & 4294967295
	if bE == 72 {
		goto aM
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gD
	Fn9115(m, a+2400, a+1344)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bF
	Fn10116(m, a+1328)
	b = m.M
aM:
	jt = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	aI = base.I32_trunc_sat_f64_u(jt)
	T = d + aI
	i = 0
aN:
	if bE != 72 {
		goto aO
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(T)))
	if aJ <= i {
		goto v
	}
	if uint32(aJ) <= uint32(i) {
		goto w
	}
	dY = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(dY) <= uint32(i) {
		goto w
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(T)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dZ+i<<3)))
	if p == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(p) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = p
x:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gL
	if base.I32_wrap_i64(bK) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(aI)
	bL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gM
	Fn9424(m, a+2400, a+1264, i)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gO
aQ:
	v = a + 2624
	G = i + 1
y:
	ad = *(*int64)(unsafe.Add(b, uint32(v)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(v)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ad
	Fn10157(m, a+2400, a+1248, 139696, 6081216)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bM
	d8 = Fn10129(m, a+1232, 596568, 6)
	b = m.M
	if d8 != 0 {
		goto aR
	}
	V = a + 2640
aS:
	gT = *(*int64)(unsafe.Add(b, uint32(V)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(V)))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gW
	Fn10157(m, a+2400, a+1200, 692784, 6081360)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = g0
	Fn10157(m, a+2400, a+1184, 183536, 6081432)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bO
	Fn10157(m, a+2400, a+1168, 593888, 6081504)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bR
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bQ
	Fn9887(m, a+2400, a+1152, a+1136)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i = G
	goto aN
aE:
	gc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gd
	Fn10157(m, a+2400, a+1552, 111688, 6080640)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gf
	goto aF
aH:
	E = base.I32_trunc_sat_f64_u(jq)
	goto aI
M:
	gp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gq
	Fn9162(m, a+2400, a+1472, 316048, 6080856)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aK
N:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gy
	Fn10157(m, a+2400, a+1376, 665928, 6081072)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bB
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gz
	if base.I32_wrap_i64(bB) != 2 {
		goto e
	}
	js = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	if base.I32_trunc_sat_f64_u(js) == 1 {
		goto b
	}
	goto e
aL:
	if bA == 0 {
		goto e
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gw
	dU = Fn10003(m, a+1392)
	b = m.M
	if dU == 0 {
		goto e
	}
	goto N
w:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bJ
	goto x
v:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if gI != 0 {
		goto aT
	}
	jv = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	if base.I32_trunc_sat_f64_u(jv) == 0 {
		goto b
	}
aT:
	Fn10117(m)
	b = m.M
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gK
	Fn9116(m, a+2400, a+1280)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
aO:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gF
	Fn9207(m, a+2416, a+1312)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ju = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	U = d + base.I32_trunc_sat_f64_u(ju)
	d1 = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(d1) < 3 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(d2) <= 2 {
		goto z
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(U)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+d3)+16))
	if q == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(q) {
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = q
A:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	if 1 < uint64(bI+-1) {
		goto aV
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		v = a + 2416
		G = i
		goto y
	}
	goto v
aP:
	if p&4398046511104 != 0 {
		aK = a + 2400
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto x
z:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bH
	goto A
aU:
	if q&4398046511104 != 0 {
		aL = a + 2144
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto A
aV:
	aM = a + 2416
	if bI == 0 {
		v = aM
		G = i
		goto y
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gH
	d4 = Fn10003(m, a+1296)
	b = m.M
	if d4 == 0 {
		v = aM
		G = i
		goto y
	}
	goto v
aR:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gQ
	Fn10157(m, a+2400, a+1216, 594416, 6081288)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gS
	V = a + 2544
	goto aS
I:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hm
	Fn10157(m, a+2400, a+992, 183536, 6078840)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b3
	Fn10157(m, a+2544, a+976, 593888, 6078912)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ho
	goto am
an:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(aO)
	goto ao
o:
	cw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = cw
	goto p
n:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if h5 != 0 {
		goto aW
	}
	jD = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	if base.I32_trunc_sat_f64_u(jD) == 0 {
		goto aX
	}
aW:
	Fn10117(m)
	b = m.M
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h7
	Fn9116(m, a+2400, a+560)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
aX:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cu
	Fn10157(m, a+2400, a+544, 683616, 6079776)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ah
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ah
	ia = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ig
	Fn9933(m, a+2400, a+528, a+512, a+496, a+480, a+464)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h = H
	goto ag
ar:
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h2
	Fn9207(m, a+2496, a+592)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jC = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	X = d + base.I32_trunc_sat_f64_u(jC)
	eG = *(*int32)(unsafe.Add(b, uint32(X)))
	if uint32(eG) < 3 {
		goto B
	}
	eH = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(eH) <= 2 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(b, uint32(X)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+eI)+16))
	if s == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(s) {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = s
C:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if 1 < uint64(ct+-1) {
		goto aZ
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		x = a + 2496
		j = e
		goto q
	}
	goto n
as:
	if r&4398046511104 != 0 {
		aS = a + 2400
		*(*int64)(unsafe.Add(b, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
B:
	cs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cs
	goto C
aY:
	if s&4398046511104 != 0 {
		aT = a + 2192
		*(*int64)(unsafe.Add(b, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto C
aZ:
	aU = a + 2496
	if ct == 0 {
		x = aU
		j = e
		goto q
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h4
	eJ = Fn10003(m, a+576)
	b = m.M
	if eJ == 0 {
		x = aU
		j = e
		goto q
	}
	goto n
av:
	Y = base.I32_wrap_i64(y)
	if Y&-129 != 67 {
		goto a0
	}
	if aQ&-129 == 67 {
		goto a1
	}
a0:
	if Y != aQ {
		goto d
	}
	if Y != 4 {
		goto a2
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iD
	eU = Fn10146(m, a+320, a+304)
	b = m.M
	if eU == 0 {
		e = j
		goto c
	}
	goto d
a1:
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = iH
	eV = Fn10130(m, a+288, a+272)
	b = m.M
	if eV != 0 {
		e = j
		goto c
	}
	goto d
a2:
	if base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(cV) {
		e = j
		goto c
	}
	goto d
G:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i1
	Fn10157(m, a+2640, a+112, 183536, 6078192)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i3
	Fn10157(m, a+2624, a+96, 593888, 6078264)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = i5
	goto ac
}
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ff, k, fg, b5, lL, lM, b6, fh, a2, fi, b7, lN, lO, lP, fj, lQ int64
	var fk, lR, fl, lS, fm, lT, fn, lU, fo, lV, fp, b8, lW, lX, fq, fr int64
	var fs, a3, lY, lZ, dm, l9, ma, ft, b9, a4, dn, fu, fv, fw, o, mb int64
	var fx int64
	var mc, b, do, fy, fz, L, dp, Y, fA, ai, u, v, fB, fC, ca, cb int32
	var n, T, aj, dq, a5, d, c, f, g, e, j, i, t, cc, md, me int32
	var fD, fE, fF, mf, fG, cd, mg, mh, fH, fI, ce, fJ, mi, fK, mj, mk int32
	var a6, a7, Z, fL, fM, ak, ml, fN, fO, cf, dr, mm, fP, fQ, N, ds int32
	var cg, dt, mn, fR, du, dv, mo, fS, ch, fT, mp, fU, ci, mq, fV, x int32
	var fW, dw, aD, mr, ms, fX, fY, cj, mt, dx, fZ, ck, mu, mv, f0, f1 int32
	var dy, mw, mx, f2, aE, my, mz, f3, f4, E, cl, f5, f6, f7, f8, f9 int32
	var F, A, ga, dz, dA, dB, dC, gb, mA, mB, dD, dE, gc, mC, gd, mD int32
	var ge, gf, gg, gh, gi, gj, gk, gl, mE, mF, gm, gn, gp, cm, mG, mH int32
	var mI, gq, mJ, gr, gs, mK, gt, mL, a8, dF, gu, dG, mM, gv, a9, gw int32
	var mN, gx, gy, gz, gA, gB, mO, mP, mQ, mR, mS, gC, dH, mT, gD, mU int32
	var ba, dI, gE, dJ, mV, gF, bb, gG, mW, gH, gI, gJ, gK, gL, mX, gM int32
	var mY, mZ, gN, gO, gP, cn, m0, m1, co, dK, gQ, m2, gR, m3, gS, m4 int32
	var bc, dL, gT, dM, m5, gU, bd, gV, m6, gW, gX, gY, gZ, g0, m7, dN int32
	var m8, m9, g1, na, nb, g2, g3, g4, be, dO, nc, g5, nd, bf, dP, g6 int32
	var dQ, ne, g7, bg, g8, nf, g9, ha, hb, hc, hd, ng, he, nh, ni, hf int32
	var hg, hh, cp, hi, hj, hk, hl, nj, hm, nk, bh, dR, hn, dS, nl, ho int32
	var bi, hp, nm, hq, hr, hs, ht, hu, hv, nn, hw, no, bj, dT, hx, dU int32
	var np, hy, bk, hz, nq, hA, hB, hC, hD, hE, nr, hF, hG, hH, dV, hI int32
	var bl, hJ, hK, hL, dW, ns, hM, nt, hN, nu, bm, dX, hO, dY, nv, hP int32
	var bn, hQ, nw, hR, hS, hT, hU, nx, cq, hV, hW, hX, ny, nz, bo, bp int32
	var aa, hY, hZ, dZ, h0, h1, cr, h2, h3, nA, cs, h4, d0, h5, h6, h7 int32
	var ct, cu, h8, nB, h9, bq, ia, d1, al, br, bs, bt, nC, nD, ib, ic int32
	var G, cv, id, ie, ig, ih, ii, H, ab, d2, d3, d4, ij, nE, nF, d5 int32
	var d6, nG, ik, aF, bu, bv, d7, bw, nH, bx, by, ac, il, cw, d8, im int32
	var in, am, d9, ea, nI, io, aG, ip, nJ, iq, cx, nK, ir, an, is, eb int32
	var aH, bz, bA, ec, nL, nM, it, iu, ad, cy, iv, iw, cz, ix, ed, nN int32
	var iy, iz, bB, aI, iA, bC, cA, ee, iB, iC, iD, nO, nP, iE, iF, ef int32
	var nQ, nR, iG, iH, eg, eh, bD, ei, iI, ej, iJ, iK, nS, nT, iL, nU int32
	var nV, iM, iN, O, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, nW, nX int32
	var iY, iZ, P, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, nY, ja, nZ int32
	var n0, aJ, n1, jb, n2, n3, jc, jd, je, ek, el, aK, jf, jg, n4, em int32
	var n5, cB, cC, jh, ji, jj, jk, en, cD, jl, jm, jn, n6, n7, jo, cE int32
	var jp, jq, jr, eo, js, jt, n8, ju, n9, oa, ob, oc, od, jv, oe, of int32
	var jw, jx, jy, bE, jz, og, cF, ae, jA, bF, cG, aL, jB, jC, aM, aN int32
	var jD, oh, oi, jE, jF, bG, oj, ok, jG, jH, ao, ep, jI, jJ, jK, cH int32
	var eq, jL, jM, aO, bH, ol, er, om, jN, on, jO, jP, jQ, jR, jS, oo int32
	var op, oq, es, or, jT, os, jU, jV, jW, jX, jY, ot, ou, jZ, j0, j1 int32
	var j2, cI, cJ, cK, et, cL, j3, eu, j4, ov, ow, j5, j6, j7, bI, af int32
	var ag, ah, cM, ev, j8, j9, ox, oy, ka, kb, kc, bJ, cN, kd, ke, ew int32
	var ex, cO, kf, cP, bK, aP, ey, oz, oA, kg, kh, bL, oB, oC, bM, bN int32
	var ez, ki, aQ, aR, aS, eA, cQ, kj, kk, oD, oE, kl, km, kn, bO, h int32
	var r, q, s, ap, cR, aq, aT, ko, kp, kq, w, cS, eB, oF, cT, cU int32
	var kr, ks, kt, ku, eC, cV, kv, kw, kx, oG, oH, eD, aU, U, eE, ky int32
	var kz, bP, kA, oI, oJ, aV, cW, eF, eG, oK, eH, aW, oL, kB, bQ, cX int32
	var oM, eI, V, eJ, oN, cY, cZ, kC, kD, kE, kF, eK, c0, kG, kH, kI int32
	var eL, eM, B, eN, oO, kJ, oP, kK, kL, oQ, kM, oR, ar, eO, oS, c1 int32
	var c2, kN, kO, kP, kQ, eP, c3, kR, kS, kT, oT, eQ, aX, oU, oV, oW int32
	var eR, oX, c4, c5, kU, kV, kW, kX, eS, c6, kY, kZ, k0, oY, oZ, eT int32
	var o0, c7, c8, k1, k2, k3, k4, eU, c9, k5, k6, da, k7, k8, k9, o1 int32
	var la, o2, bR, eV, lb, eW, o3, lc, bS, ld, o4, le, lf, lg, lh, li int32
	var o5, o6, eX, eY, lj int32
	var db, o7, l, o8, Q, o9, I, as, dc, aY, pa, pb, pc, y, pd, eZ float64
	var e0, dd, bT, pe, R, pf, J, pg, de, aZ, ph, bU, lk, ll, pi, bV float64
	var lm, ln, pj, pk, bW, lo, lp, pl, pm, bX, lq, lr, pn, po, bY, ls float64
	var lt, pp, bZ, lu, lv, pq, b0, lw, lx, pr, at, df, a0, ly, e1, z float64
	var e2, ps, pt, S, lz, pu, C, pv, D, lA, pw, au, e3, e4, e5, lB float64
	var e6, av, aw, e7, b1, px, ax, e8, e9, fa, lC, fb, ay, az, fc, b2 float64
	var dg, py, dh, pz, pA, lD, W, lE, pB, pC, aA, aB, pD, pE, di, b3 float64
	var fd, pF, lF, dj, X, fe, pG, lG, dk, pH, pI, K, aC, dl, pJ, a1 float64
	var p, lH, pK, pL, pM, pN, lI, pO, pP, pQ, b4, lJ, lK, pR float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mj, ml, mm, mN, mW, m6, nf, nm, nq, nw, ny, nA, nH, nN, n5, om
	_, _, _, _, _, _, _, _, _ = on, or, os, oF, oN, oS, oX, o0, o4
	ff = 0
	mc = m.G0
	b = mc - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	do = l5 & 144
	if do != 0 {
		goto aT
	}
	db = float64(1)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = db
	o7 = *(*float64)(unsafe.Add(a, _consts[14]))
	fy = base.I32_trunc_sat_f64_u(o7)
	fz = 2147483647
	if uint32(fy) < uint32(fz) {
		goto aV
	}
	L = fz
aW:
	dp = l6 << 3
	Y = L + dp
	fA = l7 << 2
	ai = Y + fA
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if l6 < 1 {
		goto B
	}
	if dp == 0 {
		goto B
	}
	base.MemoryFill(m, u+L, int32(255), dp)
B:
	v = base.I32_trunc_sat_f64_s(db)
	fB = u + l0
	fC = 6
	ca = u + Y
	cb = u + L
	n = u + l1
	T = n + 4
	aj = u + ai
	dq = aj + fA
	a5 = 0
	d = a5
	c = l8
	l = db
	k = 1
	f = a5
	g = a5
	e = a5
	j = a5
a:
	i = fB + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 8 < uint32(t) {
		goto aX
	}
	switch t + -1 {
	case 0:
		goto aY
	default:
	case 3:
		goto aZ
	}
	if uint32(t) < 7 {
		goto a0
	}
	mj = base.B2i32(t != 7)
	if t != 7 {
		as = float64(0)
		goto a1
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	as = base.F64_convert_i32_u(mk)
a1:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ak = base.I32_trunc_sat_f64_s(as)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	ml = base.B2i32(t == 7)
	if t == 7 {
		goto a3
	}
	dc = float64(38)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dc
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	lL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = lM
	Fn10147(m, b+208, b+16, b)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(aY, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(aY, float64(2.147483648e+09)) == 0 {
		goto D
	}
	cf = base.I32_trunc_sat_f64_s(aY)
a5:
	dr = l0 + fC + f
	mm = base.B2i32(a6 == 65535)
	if Z != 0 {
		goto E
	}
	if t != 7 {
		goto F
	}
	pa = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(pa, float64(0)) != 0 {
		goto F
	}
	if ak&-1024 == 55296 {
		goto E
	}
F:
	fP = c + a6
	if fP < l2 {
		goto a6
	}
	fQ = l2
a7:
	if a6 == 65535 {
		goto a8
	}
	N = fQ
a9:
	pb = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pb, float64(0)) != 0 {
		goto ba
	}
	if t == 7 {
		goto bb
	}
	if N <= c {
		x = c
		goto c
	}
	ds = T + c<<1
	cg = c
bc:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	if 255 < uint32(dt) {
		x = cg
		goto c
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(u+dr+int32(uint32(dt)>>3)))))
	if int32(uint32(mn)>>(uint(dt&7)%32))&1 == 0 {
		x = cg
		goto c
	}
	fR = cg + 1
	if N != fR {
		ds = ds + 2
		cg = fR
		goto bc
	}
u:
	x = N
c:
	fW = x - c
	if fW < a7 {
		goto bd
	}
	dw = c + a7
be:
	aQ = fW
	aR = x
	aC = base.F64_convert_i32_s(dw)
	aS = dw
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aC
	eA = aQ
	cQ = aR
	dl = aC
	kj = aS
bf:
	if eA < a7 {
		a1 = dl
		goto f
	}
	fw = 1
	if eA <= a7 {
		c = cQ
		l = dl
		k = fw
		f = cf
		goto a
	}
	kk = e + 1
	oD = *(*int32)(unsafe.Add(a, _consts[15]))
	if kk*20 <= oD {
		goto bg
	}
	Fn8831(m, b+208, e)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto d
	}
bg:
	pJ = *(*float64)(unsafe.Add(a, _consts[16]))
	kl = e*20 + base.I32_trunc_sat_f64_u(pJ)
	km = 2147483647
	if uint32(kl) < uint32(km) {
		goto bh
	}
	kn = km
bi:
	bO = u + kn
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bO))) = Z + 1
	c = cQ
	l = dl
	k = fw
	f = cf
	e = kk
	goto a
aT:
	db = float64(0)
	goto aU
aV:
	L = fy
	goto aW
G:
	m.G0 = b + 224
	return lj
bj:
	lj = -1
	goto G
b:
	if q == 0 {
		goto H
	}
	lH = *(*float64)(unsafe.Add(a, uint32(l3)))
	pK = *(*float64)(unsafe.Add(a, uint32(l4)))
	pL = *(*float64)(unsafe.Add(a, _consts[16]))
	ap = r
	cR = q
	aq = s
bk:
	aT = cR + -1
	ko = aT*20 + base.I32_trunc_sat_f64_u(pL)
	kp = 2147483647
	if uint32(ko) < uint32(kp) {
		goto bl
	}
	kq = kp
bm:
	w = u + kq
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if cS != 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= eB {
		kx = h
		goto bo
	}
	oF = 0
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	pM = *(*float64)(unsafe.Add(a, _consts[17]))
	cU = base.I32_trunc_sat_f64_u(pM) + h<<3 + -8
	kr = h
bp:
	ks = 2147483647
	if uint32(cU) < uint32(ks) {
		goto bq
	}
	kt = ks
br:
	ku = cT + kt
	eC = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 65535 < cV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cT+L+cV<<2))) = eC
I:
	kw = kr + -1
	if eB < kw {
		cU = cU + -8
		kr = kw
		goto bp
	}
	kx = eB
bo:
	oG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = kx
	c = oH
	l = p
	k = o
	f = oG
	g = ap
	e = aT
	j = aq
	goto a
f:
	h = d
	p = a1
	o = 1
	r = g
	q = e
	s = j
	goto b
E:
	if a6 == 65535 {
		goto bt
	}
	cN = a6
bu:
	if cN != 0 {
		goto bv
	}
	eA = 0
	cQ = c
	dl = dc
	kj = c
	goto bf
aX:
	if 19 < uint32(t) {
		goto bw
	}
	switch t + -11 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	case 5:
		goto bC
	case 6:
		goto bD
	case 7:
		goto bE
	case 8:
		goto bF
	default:
	}
	if 10 < base.I32_extend8_s(t) {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	ny = base.B2i32(t != 9)
	if t != 9 {
		at = float64(0)
		goto bG
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	at = base.F64_convert_i32_u(nz)
bG:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto J
	}
	dZ = base.I32_trunc_sat_f64_s(at)
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if t == 9 {
		goto bI
	}
	df = float64(6)
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = df
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	lW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lX
	Fn10147(m, b+208, b+80, b+64)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(a0, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(a0, float64(2.147483648e+09)) == 0 {
		goto K
	}
	cr = base.I32_trunc_sat_f64_s(a0)
bK:
	h2 = f + l0
	h3 = h2 + 8
	nA = base.B2i32(bo == 65535)
	ly = *(*float64)(unsafe.Add(a, uint32(l3)))
	e1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if aa != 0 {
		goto L
	}
	if base.F64_ne(e1, float64(0)) != 0 {
		goto L
	}
	if base.F64_eq(ly, float64(0)) != 0 {
		goto bL
	}
L:
	if bo == 65535 {
		goto bM
	}
	cs = bo
bN:
	if cs != 0 {
		goto bO
	}
	cM = c
	fe = df
	ev = 0
	j8 = c
bP:
	if ev < bp {
		a1 = fe
		goto f
	}
	if ev <= bp {
		c = cM
		l = fe
		k = 1
		f = cr
		goto a
	}
	j9 = e + 1
	ox = *(*int32)(unsafe.Add(a, _consts[15]))
	if j9*20 <= ox {
		goto bQ
	}
	Fn8831(m, b+208, e)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto d
	}
bQ:
	pG = *(*float64)(unsafe.Add(a, _consts[16]))
	ka = e*20 + base.I32_trunc_sat_f64_u(pG)
	kb = 2147483647
	if uint32(ka) < uint32(kb) {
		goto bR
	}
	kc = kb
bS:
	bJ = u + kc
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = j8
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cr
	lG = float64(0)
	if base.F64_ne(e1, lG) != 0 {
		goto bT
	}
	dk = lG
bU:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aa + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dk))
	fv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fv
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dk
	c = cM
	l = dk
	k = fv
	f = cr
	e = j9
	goto a
aZ:
	cd = c - g
	if cd < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if l2 <= cd {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	o9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(o9, float64(0)) != 0 {
		goto bV
	}
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(n+cd<<1)+4)))
	I = base.F64_convert_i32_u(mg)
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = I
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ce = base.I32_trunc_sat_f64_s(I)
bX:
	fg = 1
	if 255 < ce {
		h = d
		p = I
		o = fg
		r = g
		q = e
		s = j
		goto b
	}
	fJ = 1
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(i+ce>>3+fJ))))
	if int32(uint32(mi)>>(uint(ce&7)%32))&fJ == 0 {
		h = d
		p = I
		o = fg
		r = g
		q = e
		s = j
		goto b
	}
	if g != 0 {
		goto bY
	}
	fK = 1
bZ:
	c = fK + c
	l = I
	k = 1
	f = f + 33
	goto a
aY:
	cc = c - g
	if cc < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if l2 <= cc {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(o8, float64(0)) != 0 {
		goto b0
	}
	md = int32(*(*uint16)(unsafe.Add(a, uint32(n+cc<<1)+4)))
	Q = base.F64_convert_i32_u(md)
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto N
	}
	fF = base.I32_trunc_sat_f64_s(Q)
b2:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fF != mf {
		a1 = Q
		goto f
	}
	if g != 0 {
		goto b3
	}
	fG = 1
b4:
	c = fG + c
	l = Q
	k = 1
	f = f + 2
	goto a
b0:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(n+cc)+4)))
	Q = base.F64_convert_i32_u(me)
	goto b1
N:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto b5
	}
	fD = 2147483647
b6:
	if base.F64_ne(Q, Q) != 0 {
		goto b7
	}
	fE = fD
b8:
	fF = fE
	goto b2
b5:
	fD = -2147483648
	goto b6
b7:
	fE = 0
	goto b8
b3:
	fG = -1
	goto b4
bV:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(n+cd)+4)))
	I = base.F64_convert_i32_u(mh)
	goto bW
M:
	if base.F64_lt(I, float64(0)) != 0 {
		goto b9
	}
	fH = 2147483647
ca:
	if base.F64_ne(I, I) != 0 {
		goto cb
	}
	fI = fH
cc:
	ce = fI
	goto bX
b9:
	fH = -2147483648
	goto ca
cb:
	fI = 0
	goto cc
bY:
	fK = -1
	goto bZ
a0:
	switch t + -2 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
	if 1 < uint32((t+-5)&255) {
		goto cf
	}
	aE = c - g
	if aE < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if l2 <= aE {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	pf = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pf, float64(0)) != 0 {
		goto cg
	}
	my = int32(*(*uint16)(unsafe.Add(a, uint32(n+aE<<1)+4)))
	J = base.F64_convert_i32_u(my)
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto O
	}
	E = base.I32_trunc_sat_f64_s(J)
ci:
	cl = 1
	pg = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(pg, float64(0)) != 0 {
		F = E
		A = cl
		goto g
	}
	if g != 0 {
		goto v
	}
	if uint32(E+-56320) < 4294966272 {
		goto v
	}
	if l2 <= aE+1 {
		goto v
	}
	f5 = 1
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<(uint(f5)%32)+6))))
	if f6&64512 != 56320 {
		F = E
		A = f5
		goto g
	}
	f9 = E<<10 + f6 + -56613888
cj:
	F = f9
	A = 2
g:
	if t == 5 {
		goto ck
	}
	if g != 0 {
		goto cl
	}
	ga = A
cm:
	gh = ga
	de = float64(1)
cn:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = de
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	lN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lO
	gi = gh + c
	Fn10147(m, b+208, b+48, b+32)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(aZ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aZ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	c = gi
	l = de
	k = 1
	f = base.I32_trunc_sat_f64_s(aZ)
	goto a
C:
	if base.F64_lt(as, float64(0)) != 0 {
		goto co
	}
	fL = 2147483647
cp:
	if base.F64_ne(as, as) != 0 {
		goto cq
	}
	fM = fL
cr:
	ak = fM
	goto a2
co:
	fL = -2147483648
	goto cp
cq:
	fM = 0
	goto cr
a3:
	dc = float64(8)
	goto a4
D:
	if base.F64_lt(aY, float64(0)) != 0 {
		goto cs
	}
	fN = 2147483647
ct:
	if base.F64_ne(aY, aY) != 0 {
		goto cu
	}
	fO = fN
cv:
	cf = fO
	goto a5
cs:
	fN = -2147483648
	goto ct
cu:
	fO = 0
	goto cv
a6:
	fQ = fP
	goto a7
a8:
	N = l2
	goto a9
ba:
	if t == 7 {
		goto cw
	}
	if N <= c {
		x = c
		goto c
	}
	ch = c
cx:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(T+ch))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(u+dr+int32(uint32(fT)>>3)))))
	if int32(uint32(mp)>>(uint(fT&7)%32))&1 == 0 {
		x = ch
		goto c
	}
	fU = ch + 1
	if N != fU {
		ch = fU
		goto cx
	}
	goto u
bb:
	if N <= c {
		x = c
		goto c
	}
	du = T + c<<1
	dv = c
cy:
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if ak != mo {
		x = dv
		goto c
	}
	fS = dv + 1
	if N != fS {
		du = du + 2
		dv = fS
		goto cy
	}
	goto u
cw:
	if 255 < ak {
		x = c
		goto c
	}
	if N <= c {
		x = c
		goto c
	}
	ci = c
cz:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(T+ci))))
	if ak != mq {
		x = ci
		goto c
	}
	fV = ci + 1
	if N != fV {
		ci = fV
		goto cz
	}
	goto u
bd:
	dw = x
	goto be
ce:
	ck = c - g
	if ck < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if l2 <= ck {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	pe = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pe, float64(0)) != 0 {
		goto cA
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(n+ck<<1)+4)))
	R = base.F64_convert_i32_u(mu)
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	dy = base.I32_trunc_sat_f64_s(R)
cC:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	if dy == mw {
		goto cD
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+3)))
	if dy != mx {
		a1 = R
		goto f
	}
cD:
	if g != 0 {
		goto cE
	}
	f2 = 1
cF:
	c = f2 + c
	l = R
	k = 1
	f = f + 5
	goto a
cd:
	aD = c - g
	if aD < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if l2 <= aD {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	pc = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pc, float64(0)) != 0 {
		goto cG
	}
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(n+aD<<1)+4)))
	y = base.F64_convert_i32_u(mr)
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = y
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto R
	}
	cj = base.I32_trunc_sat_f64_s(y)
cI:
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	if cj != mt {
		a1 = y
		goto f
	}
	b6 = 1
	if uint32(cj) < 55296 {
		bT = y
		a2 = b6
		goto l
	}
	pd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(pd, float64(0)) != 0 {
		bT = y
		a2 = b6
		goto l
	}
	if 56319 < uint32(cj) {
		bT = y
		a2 = b6
		goto l
	}
	if l2 <= aD+1 {
		bT = y
		a2 = b6
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(n+aD<<1+6))))
	if 56319 < uint32(dx) {
		goto cJ
	}
	eZ = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = eZ
	if uint32(dx) < 56320 {
		dd = eZ
		goto cL
	}
	if uint32(dx) < 57344 {
		goto cM
	}
	e0 = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e0
	dd = e0
cL:
	fh = 2
	if base.F64_ne(dd, float64(0)) != 0 {
		h = d
		p = dd
		o = fh
		r = g
		q = e
		s = j
		goto b
	}
	bT = dd
	a2 = fh
l:
	if g != 0 {
		goto cO
	}
	fZ = 1
cP:
	c = fZ + c
	l = bT
	k = a2
	f = f + 3
	goto a
cG:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(n+aD)+4)))
	y = base.F64_convert_i32_u(ms)
	goto cH
R:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cQ
	}
	fX = 2147483647
cR:
	if base.F64_ne(y, y) != 0 {
		goto cS
	}
	fY = fX
cT:
	cj = fY
	goto cI
cQ:
	fX = -2147483648
	goto cR
cS:
	fY = 0
	goto cT
cJ:
	eZ = float64(1)
	goto cK
cM:
	e0 = float64(1)
	goto cN
cO:
	fZ = -1
	goto cP
cA:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(n+ck)+4)))
	R = base.F64_convert_i32_u(mv)
	goto cB
Q:
	if base.F64_lt(R, float64(0)) != 0 {
		goto cU
	}
	f0 = 2147483647
cV:
	if base.F64_ne(R, R) != 0 {
		goto cW
	}
	f1 = f0
cX:
	dy = f1
	goto cC
cU:
	f0 = -2147483648
	goto cV
cW:
	f1 = 0
	goto cX
cE:
	f2 = -1
	goto cF
cf:
	if t != 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	lj = c
	goto G
cg:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(n+aE)+4)))
	J = base.F64_convert_i32_u(mz)
	goto ch
O:
	if base.F64_lt(J, float64(0)) != 0 {
		goto cY
	}
	f3 = 2147483647
cZ:
	if base.F64_ne(J, J) != 0 {
		goto c0
	}
	f4 = f3
c1:
	E = f4
	goto ci
cY:
	f3 = -2147483648
	goto cZ
c0:
	f4 = 0
	goto c1
v:
	if c == g {
		F = E
		A = cl
		goto g
	}
	if g == 0 {
		F = E
		A = cl
		goto g
	}
	if uint32(E+-57344) < 4294966272 {
		F = E
		A = cl
		goto g
	}
	f7 = 1
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(n+aE<<(uint(f7)%32)+2))))
	if f8&64512 != 55296 {
		F = E
		A = f7
		goto g
	}
	f9 = E + f8<<10 + -56613888
	goto cj
ck:
	if F < 256 {
		goto c2
	}
	fi = 1
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	if dz == 0 {
		h = d
		p = J
		o = fi
		r = g
		q = e
		s = j
		goto b
	}
	dA = dz + -1
	dB = 0
c3:
	dC = (dA + dB) >> 1
	gb = i + 35 + dC<<3
	mA = *(*int32)(unsafe.Add(a, uint32(gb)))
	if mA <= F {
		goto c4
	}
	dD = dC + -1
	dE = dB
c5:
	if dE <= dD {
		dA = dD
		dB = dE
		goto c3
	}
	h = d
	p = J
	o = fi
	r = g
	q = e
	s = j
	goto b
cl:
	ga = 0 - A
	goto cm
S:
	gh = gf
	de = base.F64_convert_i32_u(gg<<3 + 35)
	goto cn
c6:
	if g != 0 {
		goto c7
	}
	ge = A
c8:
	gf = ge
	gg = dz
	goto S
c2:
	gc = 3
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(i+F>>(uint(gc)%32)+gc))))
	if int32(uint32(mC)>>(uint(F&7)%32))&1 == 0 {
		a1 = J
		goto f
	}
	if g != 0 {
		goto c9
	}
	gd = A
da:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	gf = gd
	gg = mD
	goto S
c4:
	mB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if F <= mB {
		goto c6
	}
	dD = dA
	dE = dC + 1
	goto c5
c9:
	gd = 0 - A
	goto da
c7:
	ge = 0 - A
	goto c8
P:
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto db
	}
	gj = 2147483647
dc:
	if base.F64_ne(aZ, aZ) != 0 {
		goto dd
	}
	gk = gj
de:
	c = gi
	l = de
	k = 1
	f = gk
	goto a
db:
	gj = -2147483648
	goto dc
dd:
	gk = 0
	goto de
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = X
	cM = af
	fe = X
	ev = ag
	j8 = ah
	goto bP
T:
	af = c
	X = df
	ag = h4
	ah = c
	goto e
bw:
	if t != 32 {
		goto df
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	nH = base.B2i32(bw == 65535)
	e2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ac != 0 {
		goto dg
	}
	if base.F64_eq(e2, float64(0)) != 0 {
		goto dh
	}
dg:
	il = 0
	if bw == 65535 {
		goto di
	}
	cw = bw
dj:
	if cw != 0 {
		goto dk
	}
	et = il
	cL = c
	fd = l
	dn = k
	j3 = c
dl:
	if et < by {
		h = d
		p = fd
		o = dn
		r = g
		q = e
		s = j
		goto b
	}
	eu = f + 8
	if et <= by {
		c = cL
		l = fd
		k = dn
		f = eu
		goto a
	}
	j4 = e + 1
	ov = *(*int32)(unsafe.Add(a, _consts[15]))
	if j4*20 <= ov {
		goto dm
	}
	Fn8831(m, b+208, e)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto d
	}
dm:
	pF = *(*float64)(unsafe.Add(a, _consts[16]))
	j5 = e*20 + base.I32_trunc_sat_f64_u(pF)
	j6 = 2147483647
	if uint32(j5) < uint32(j6) {
		goto dn
	}
	j7 = j6
do:
	bI = u + j7
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = j3
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = eu
	lF = float64(0)
	if base.F64_ne(e2, lF) != 0 {
		goto dp
	}
	dj = lF
dq:
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
	fu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fu
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dj
	c = cL
	l = dj
	k = fu
	f = eu
	e = j4
	goto a
bF:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+3)))
	if uint32(hG) <= uint32(hF) {
		hX = d
		goto dr
	}
	hH = d
	dV = hF
ds:
	hI = 1
	bl = hH
	hJ = 0
	hK = hI
dt:
	hL = hJ | dV<<(uint(hI)%32)
	dW = cb + hL<<2
	ns = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ns == -1 {
		cq = bl
		goto du
	}
	hM = bl + 1
	nt = *(*int32)(unsafe.Add(a, _consts[19]))
	if hM<<3 <= nt {
		goto dv
	}
	hN = b + 208
	nu = m.G0
	bm = nu - 16
	m.G0 = bm
	dX = bl << 3
	hO = dX + 8
	dY = *(*int32)(unsafe.Add(a, _consts[19]))
	if hO <= dY {
		goto dw
	}
	if dY != 0 {
		goto dx
	}
	b0 = float64(4096)
dy:
	if base.F64_gt(b0, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(b0, float64(2.147483648e+09)) == 0 {
		goto U
	}
	hP = base.I32_trunc_sat_f64_s(b0)
dz:
	bn = hP
dA:
	if bn < hO {
		bn = bn << 1
		goto dA
	}
	Fn8829(m, bm, bn)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	lw = *(*float64)(unsafe.Add(a, uint32(bm)))
	lx = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lx, float64(0)) != 0 {
		goto V
	}
	if dX == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hQ+base.I32_trunc_sat_f64_u(lw), hQ+base.I32_trunc_sat_f64_u(lx), dX)
V:
	*(*int64)(unsafe.Add(a, _consts[20])) = lV
	nw = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lw
	*(*int32)(unsafe.Add(a, _consts[19])) = bn
dw:
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = fp
	*(*int64)(unsafe.Add(a, uint32(hN))) = fp
	m.G0 = bm + 16
dv:
	pr = *(*float64)(unsafe.Add(a, _consts[17]))
	hR = bl<<3 + base.I32_trunc_sat_f64_u(pr)
	hS = 2147483647
	if uint32(hR) < uint32(hS) {
		goto dB
	}
	hT = hS
dC:
	hU = u + hT
	*(*int32)(unsafe.Add(a, uint32(hU))) = hL
	nx = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = nx
	*(*int32)(unsafe.Add(a, uint32(dW))) = -1
	cq = hM
du:
	hV = 1
	if hK&hV != 0 {
		bl = cq
		hJ = hV
		hK = 0
		goto dt
	}
	hW = dV + 1
	if hW != hG {
		hH = cq
		dV = hW
		goto ds
	}
	hX = cq
dr:
	d = hX
	f = f + 5
	goto a
bB:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	hv = d + 1
	nn = *(*int32)(unsafe.Add(a, _consts[19]))
	if hv<<3 <= nn {
		goto dD
	}
	hw = b + 208
	no = m.G0
	bj = no - 16
	m.G0 = bj
	dT = d << 3
	hx = dT + 8
	dU = *(*int32)(unsafe.Add(a, _consts[19]))
	if hx <= dU {
		goto dE
	}
	if dU != 0 {
		goto dF
	}
	bZ = float64(4096)
dG:
	if base.F64_gt(bZ, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(bZ, float64(2.147483648e+09)) == 0 {
		goto W
	}
	hy = base.I32_trunc_sat_f64_s(bZ)
dH:
	bk = hy
dI:
	if bk < hx {
		bk = bk << 1
		goto dI
	}
	Fn8829(m, bj, bk)
	a = m.M
	lU = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	lu = *(*float64)(unsafe.Add(a, uint32(bj)))
	lv = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lv, float64(0)) != 0 {
		goto X
	}
	if dT == 0 {
		goto X
	}
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hz+base.I32_trunc_sat_f64_u(lu), hz+base.I32_trunc_sat_f64_u(lv), dT)
X:
	*(*int64)(unsafe.Add(a, _consts[20])) = lU
	nq = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lu
	*(*int32)(unsafe.Add(a, _consts[19])) = bk
dE:
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(hw)+8)) = fo
	*(*int64)(unsafe.Add(a, uint32(hw))) = fo
	m.G0 = bj + 16
dD:
	pq = *(*float64)(unsafe.Add(a, _consts[17]))
	hA = d<<3 + base.I32_trunc_sat_f64_u(pq)
	hB = 2147483647
	if uint32(hA) < uint32(hB) {
		goto dJ
	}
	hC = hB
dK:
	hD = u + hC
	*(*int32)(unsafe.Add(a, uint32(hD))) = hu | 65536
	hE = ca + hu<<2
	nr = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	d = hv
	f = f + 3
	goto a
bD:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	hj = ca + hi<<2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = d + 1
	nj = *(*int32)(unsafe.Add(a, _consts[19]))
	if hl<<3 <= nj {
		goto dL
	}
	hm = b + 208
	nk = m.G0
	bh = nk - 16
	m.G0 = bh
	dR = d << 3
	hn = dR + 8
	dS = *(*int32)(unsafe.Add(a, _consts[19]))
	if hn <= dS {
		goto dM
	}
	if dS != 0 {
		goto dN
	}
	bY = float64(4096)
dO:
	if base.F64_gt(bY, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(bY, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	ho = base.I32_trunc_sat_f64_s(bY)
dP:
	bi = ho
dQ:
	if bi < hn {
		bi = bi << 1
		goto dQ
	}
	Fn8829(m, bh, bi)
	a = m.M
	lT = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	ls = *(*float64)(unsafe.Add(a, uint32(bh)))
	lt = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lt, float64(0)) != 0 {
		goto Z
	}
	if dR == 0 {
		goto Z
	}
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hp+base.I32_trunc_sat_f64_u(ls), hp+base.I32_trunc_sat_f64_u(lt), dR)
Z:
	*(*int64)(unsafe.Add(a, _consts[20])) = lT
	nm = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = ls
	*(*int32)(unsafe.Add(a, _consts[19])) = bi
dM:
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(hm)+8)) = fn
	*(*int64)(unsafe.Add(a, uint32(hm))) = fn
	m.G0 = bh + 16
dL:
	pp = *(*float64)(unsafe.Add(a, _consts[17]))
	hq = d<<3 + base.I32_trunc_sat_f64_u(pp)
	hr = 2147483647
	if uint32(hq) < uint32(hr) {
		goto dR
	}
	hs = hr
dS:
	ht = u + hs
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(ht))) = hi | 65536
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk + 1
	d = hl
	f = f + 3
	goto a
bC:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	dK = co << 2
	gQ = *(*int32)(unsafe.Add(a, uint32(ca+dK)))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if m2 <= gQ {
		goto dT
	}
	gR = d + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if gR<<3 <= m3 {
		goto dU
	}
	gS = b + 208
	m4 = m.G0
	bc = m4 - 16
	m.G0 = bc
	dL = d << 3
	gT = dL + 8
	dM = *(*int32)(unsafe.Add(a, _consts[19]))
	if gT <= dM {
		goto dV
	}
	if dM != 0 {
		goto dW
	}
	bW = float64(4096)
dX:
	if base.F64_gt(bW, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(bW, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	gU = base.I32_trunc_sat_f64_s(bW)
dY:
	bd = gU
dZ:
	if bd < gT {
		bd = bd << 1
		goto dZ
	}
	Fn8829(m, bc, bd)
	a = m.M
	lR = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	lo = *(*float64)(unsafe.Add(a, uint32(bc)))
	lp = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lp, float64(0)) != 0 {
		goto ab
	}
	if dL == 0 {
		goto ab
	}
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gV+base.I32_trunc_sat_f64_u(lo), gV+base.I32_trunc_sat_f64_u(lp), dL)
ab:
	*(*int64)(unsafe.Add(a, _consts[20])) = lR
	m6 = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lo
	*(*int32)(unsafe.Add(a, _consts[19])) = bd
dV:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(gS)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(gS))) = fl
	m.G0 = bc + 16
dU:
	pl = *(*float64)(unsafe.Add(a, _consts[17]))
	gW = d<<3 + base.I32_trunc_sat_f64_u(pl)
	gX = 2147483647
	if uint32(gW) < uint32(gX) {
		goto d0
	}
	gY = gX
d1:
	gZ = u + gY
	*(*int32)(unsafe.Add(a, uint32(gZ))) = co | 131072
	g0 = aj + dK
	m7 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = m7
	*(*int32)(unsafe.Add(a, uint32(g0))) = c
	d = gR
	f = f + 12
	goto a
bz:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	dH = d + 1
	mT = *(*int32)(unsafe.Add(a, _consts[19]))
	if dH<<3 <= mT {
		goto d2
	}
	gD = b + 208
	mU = m.G0
	ba = mU - 16
	m.G0 = ba
	dI = d << 3
	gE = dI + 8
	dJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if gE <= dJ {
		goto d3
	}
	if dJ != 0 {
		goto d4
	}
	bV = float64(4096)
d5:
	if base.F64_gt(bV, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(bV, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	gF = base.I32_trunc_sat_f64_s(bV)
d6:
	bb = gF
d7:
	if bb < gE {
		bb = bb << 1
		goto d7
	}
	Fn8829(m, ba, bb)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	lm = *(*float64)(unsafe.Add(a, uint32(ba)))
	ln = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(ln, float64(0)) != 0 {
		goto ad
	}
	if dI == 0 {
		goto ad
	}
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gG+base.I32_trunc_sat_f64_u(lm), gG+base.I32_trunc_sat_f64_u(ln), dI)
ad:
	*(*int64)(unsafe.Add(a, _consts[20])) = lQ
	mW = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lm
	*(*int32)(unsafe.Add(a, _consts[19])) = bb
d3:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(gD)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(gD))) = fk
	m.G0 = ba + 16
d2:
	pj = *(*float64)(unsafe.Add(a, _consts[17]))
	gH = d<<3 + base.I32_trunc_sat_f64_u(pj)
	gI = 2147483647
	if uint32(gH) < uint32(gI) {
		goto d8
	}
	gJ = gI
d9:
	gK = u + gJ
	*(*int32)(unsafe.Add(a, uint32(gK))) = gC | 131072
	gL = aj + gC<<2
	mX = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = mX
	*(*int32)(unsafe.Add(a, uint32(gL))) = c
	gM = e + 1
	mY = *(*int32)(unsafe.Add(a, _consts[15]))
	if gM*20 <= mY {
		goto ea
	}
	Fn8831(m, b+208, e)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto d
	}
ea:
	pk = *(*float64)(unsafe.Add(a, _consts[16]))
	gN = e*20 + base.I32_trunc_sat_f64_u(pk)
	gO = 2147483647
	if uint32(gN) < uint32(gO) {
		goto eb
	}
	gP = gO
ec:
	cn = u + gP
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(i)+7))
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = m0
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = dH
	m1 = *(*int32)(unsafe.Add(a, uint32(i)+3))
	d = dH
	f = m1
	e = gM
	goto a
bA:
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	mR = *(*int32)(unsafe.Add(a, uint32(aj+mQ<<2)))
	if c == mR {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, uint32(i)+3))
	f = mS
	goto a
by:
	mP = *(*int32)(unsafe.Add(a, uint32(i)+1))
	f = mP
	goto a
bE:
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	gq = 1
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	gr = mI<<(uint(gq)%32) + mJ
	gs = d + gq
	mK = *(*int32)(unsafe.Add(a, _consts[19]))
	if gs<<3 <= mK {
		goto ed
	}
	gt = b + 208
	mL = m.G0
	a8 = mL - 16
	m.G0 = a8
	dF = d << 3
	gu = dF + 8
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
	if gu <= dG {
		goto ee
	}
	if dG != 0 {
		goto ef
	}
	bU = float64(4096)
eg:
	if base.F64_gt(bU, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(bU, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	gv = base.I32_trunc_sat_f64_s(bU)
eh:
	a9 = gv
ei:
	if a9 < gu {
		a9 = a9 << 1
		goto ei
	}
	Fn8829(m, a8, a9)
	a = m.M
	lP = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(a8)))
	ll = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(ll, float64(0)) != 0 {
		goto af
	}
	if dF == 0 {
		goto af
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gw+base.I32_trunc_sat_f64_u(lk), gw+base.I32_trunc_sat_f64_u(ll), dF)
af:
	*(*int64)(unsafe.Add(a, _consts[20])) = lP
	mN = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lk
	*(*int32)(unsafe.Add(a, _consts[19])) = a9
ee:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(gt)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(gt))) = fj
	m.G0 = a8 + 16
ed:
	pi = *(*float64)(unsafe.Add(a, _consts[17]))
	gx = d<<3 + base.I32_trunc_sat_f64_u(pi)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto ej
	}
	gz = gy
ek:
	gA = u + gz
	*(*int32)(unsafe.Add(a, uint32(gA))) = gr
	gB = cb + gr<<2
	mO = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = mO
	*(*int32)(unsafe.Add(a, uint32(gB))) = c
	d = gs
	f = f + 4
	goto a
bx:
	gl = e + 1
	mE = *(*int32)(unsafe.Add(a, _consts[15]))
	if gl*20 <= mE {
		goto el
	}
	Fn8831(m, b+208, e)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto d
	}
el:
	ph = *(*float64)(unsafe.Add(a, _consts[16]))
	gm = e*20 + base.I32_trunc_sat_f64_u(ph)
	gn = 2147483647
	if uint32(gm) < uint32(gn) {
		goto em
	}
	gp = gn
en:
	cm = u + gp
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	mG = *(*int32)(unsafe.Add(a, uint32(i)+5))
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = mG
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = d
	mH = *(*int32)(unsafe.Add(a, uint32(i)+1))
	f = mH
	e = gl
	goto a
d:
	return 0
em:
	gp = gm
	goto en
ae:
	mM = Fn10005(m, bU)
	a = m.M
	gv = mM
	goto eh
ef:
	bU = base.F64_convert_i32_s(dG)
	goto eg
ej:
	gz = gx
	goto ek
ac:
	mV = Fn10005(m, bV)
	a = m.M
	gF = mV
	goto d6
d4:
	bV = base.F64_convert_i32_s(dJ)
	goto d5
d8:
	gJ = gH
	goto d9
eb:
	gP = gN
	goto ec
dT:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if uint32(m8) <= uint32(gQ) {
		f = dN
		goto a
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if m9&255 == 0 {
		goto eo
	}
	g1 = e + 1
	na = *(*int32)(unsafe.Add(a, _consts[15]))
	if g1*20 <= na {
		goto ep
	}
	Fn8831(m, b+208, e)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto d
	}
ep:
	pm = *(*float64)(unsafe.Add(a, _consts[16]))
	g2 = e*20 + base.I32_trunc_sat_f64_u(pm)
	g3 = 2147483647
	if uint32(g2) < uint32(g3) {
		goto eq
	}
	g4 = g3
er:
	be = u + g4
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(be))) = 7
	f = dN
	e = g1
	goto a
aa:
	m5 = Fn10005(m, bW)
	a = m.M
	gU = m5
	goto dY
dW:
	bW = base.F64_convert_i32_s(dM)
	goto dX
d0:
	gY = gW
	goto d1
eo:
	dO = d + 1
	nc = *(*int32)(unsafe.Add(a, _consts[19]))
	if dO<<3 <= nc {
		goto es
	}
	g5 = b + 208
	nd = m.G0
	bf = nd - 16
	m.G0 = bf
	dP = d << 3
	g6 = dP + 8
	dQ = *(*int32)(unsafe.Add(a, _consts[19]))
	if g6 <= dQ {
		goto et
	}
	if dQ != 0 {
		goto eu
	}
	bX = float64(4096)
ev:
	if base.F64_gt(bX, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(bX, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	g7 = base.I32_trunc_sat_f64_s(bX)
ew:
	bg = g7
ex:
	if bg < g6 {
		bg = bg << 1
		goto ex
	}
	Fn8829(m, bf, bg)
	a = m.M
	lS = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	lq = *(*float64)(unsafe.Add(a, uint32(bf)))
	lr = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lr, float64(0)) != 0 {
		goto ah
	}
	if dP == 0 {
		goto ah
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g8+base.I32_trunc_sat_f64_u(lq), g8+base.I32_trunc_sat_f64_u(lr), dP)
ah:
	*(*int64)(unsafe.Add(a, _consts[20])) = lS
	nf = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lq
	*(*int32)(unsafe.Add(a, _consts[19])) = bg
et:
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(g5)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(g5))) = fm
	m.G0 = bf + 16
es:
	pn = *(*float64)(unsafe.Add(a, _consts[17]))
	g9 = d<<3 + base.I32_trunc_sat_f64_u(pn)
	ha = 2147483647
	if uint32(g9) < uint32(ha) {
		goto ey
	}
	hb = ha
ez:
	hc = u + hb
	*(*int32)(unsafe.Add(a, uint32(hc))) = co | 131072
	hd = aj + dK
	ng = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = ng
	*(*int32)(unsafe.Add(a, uint32(hd))) = c
	he = e + 1
	nh = *(*int32)(unsafe.Add(a, _consts[15]))
	if he*20 <= nh {
		goto eA
	}
	Fn8831(m, b+208, e)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto d
	}
eA:
	po = *(*float64)(unsafe.Add(a, _consts[16]))
	hf = e*20 + base.I32_trunc_sat_f64_u(po)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto eB
	}
	hh = hg
eC:
	cp = u + hh
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	d = dO
	f = f + 12
	e = he
	goto a
eq:
	g4 = g2
	goto er
ag:
	ne = Fn10005(m, bX)
	a = m.M
	g7 = ne
	goto ew
eu:
	bX = base.F64_convert_i32_s(dQ)
	goto ev
ey:
	hb = g9
	goto ez
eB:
	hh = hf
	goto eC
Y:
	nl = Fn10005(m, bY)
	a = m.M
	ho = nl
	goto dP
dN:
	bY = base.F64_convert_i32_s(dS)
	goto dO
dR:
	hs = hq
	goto dS
W:
	np = Fn10005(m, bZ)
	a = m.M
	hy = np
	goto dH
dF:
	bZ = base.F64_convert_i32_s(dU)
	goto dG
dJ:
	hC = hA
	goto dK
U:
	nv = Fn10005(m, b0)
	a = m.M
	hP = nv
	goto dz
dx:
	b0 = base.F64_convert_i32_s(dY)
	goto dy
dB:
	hT = hR
	goto dC
J:
	if base.F64_lt(at, float64(0)) != 0 {
		goto eD
	}
	hY = 2147483647
eE:
	if base.F64_ne(at, at) != 0 {
		goto eF
	}
	hZ = hY
eG:
	dZ = hZ
	goto bH
eD:
	hY = -2147483648
	goto eE
eF:
	hZ = 0
	goto eG
bI:
	df = base.F64_convert_i32_s(dZ<<3 + 40)
	goto bJ
K:
	if base.F64_lt(a0, float64(0)) != 0 {
		goto eH
	}
	h0 = 2147483647
eI:
	if base.F64_ne(a0, a0) != 0 {
		goto eJ
	}
	h1 = h0
eK:
	cr = h1
	goto bK
eH:
	h0 = -2147483648
	goto eI
eJ:
	h1 = 0
	goto eK
eL:
	al = c
	br = d0
	bs = 0
	bt = c
eM:
	if base.F64_eq(ly, float64(0)) != 0 {
		goto eN
	}
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(n+br<<1)+4)))
	z = base.F64_convert_i32_u(nC)
eO:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	G = base.I32_trunc_sat_f64_s(z)
eP:
	cv = 1
	if base.F64_eq(e1, float64(0)) != 0 {
		H = G
		ab = cv
		goto h
	}
	if aa != 0 {
		goto w
	}
	if uint32(G+-56320) < 4294966272 {
		goto w
	}
	if l2 <= br+1 {
		goto w
	}
	id = 1
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(n+al<<(uint(id)%32)+6))))
	if ie&64512 != 56320 {
		H = G
		ab = id
		goto h
	}
	ii = G<<10 + ie + -56613888
eQ:
	H = ii
	ab = 2
h:
	if t != 9 {
		goto x
	}
	if H < 256 {
		goto eR
	}
	if h5 < 0 {
		af = al
		X = z
		ag = bs
		ah = bt
		goto e
	}
	d2 = 0
	d3 = h5
eS:
	d4 = int32(uint32(d3+d2) >> 1)
	ij = u + h2 + 40 + d4<<3
	nE = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nE <= H {
		goto eT
	}
	d5 = d2
	d6 = d4 + -1
eU:
	if d5 <= d6 {
		d2 = d5
		d3 = d6
		goto eS
	}
	af = al
	X = z
	ag = bs
	ah = bt
	goto e
bL:
	h6 = c + bo
	if h6 < l2 {
		goto eV
	}
	h7 = l2
eW:
	if bo == 65535 {
		goto eX
	}
	ct = h7
eY:
	if t != 9 {
		goto eZ
	}
	if ct <= c {
		bq = c
		goto aj
	}
	cu = c
e0:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cu))))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(u+h3+int32(uint32(h8)>>3)))))
	if int32(uint32(nB)>>(uint(h8&7)%32))&1 == 0 {
		bq = cu
		goto aj
	}
	h9 = cu + 1
	if ct != h9 {
		cu = h9
		goto e0
	}
eZ:
	bq = ct
aj:
	ia = bq - c
	if ia < bp {
		goto e1
	}
	d1 = c + bp
e2:
	af = bq
	X = base.F64_convert_i32_s(d1)
	ag = ia
	ah = d1
	goto e
bO:
	h4 = 0
	d0 = c - aa
	if d0 < h4 {
		goto T
	}
	if l2 <= d0 {
		goto T
	}
	h5 = dZ + -1
	goto eL
bM:
	cs = 2147483647
	goto bN
eV:
	h7 = h6
	goto eW
eX:
	ct = l2
	goto eY
e1:
	d1 = bq
	goto e2
e3:
	af = aF
	X = z
	ag = cs
	ah = bv
	goto e
eN:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(n+br)+4)))
	z = base.F64_convert_i32_u(nD)
	goto eO
ai:
	if base.F64_lt(z, float64(0)) != 0 {
		goto e4
	}
	ib = 2147483647
e5:
	if base.F64_ne(z, z) != 0 {
		goto e6
	}
	ic = ib
e7:
	G = ic
	goto eP
e4:
	ib = -2147483648
	goto e5
e6:
	ic = 0
	goto e7
w:
	if al == aa {
		H = G
		ab = cv
		goto h
	}
	if aa == 0 {
		H = G
		ab = cv
		goto h
	}
	if uint32(G+-57344) < 4294966272 {
		H = G
		ab = cv
		goto h
	}
	ig = 1
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(n+br<<(uint(ig)%32)+2))))
	if ih&64512 != 55296 {
		H = G
		ab = ig
		goto h
	}
	ii = G + ih<<10 + -56613888
	goto eQ
x:
	if aa != 0 {
		goto e8
	}
	ik = ab
e9:
	aF = ik + al
	bu = bs + 1
	if bu == bp {
		goto fa
	}
	bv = bt
fb:
	if bu == cs {
		goto e3
	}
	d7 = aF - aa
	if d7 < 0 {
		af = aF
		X = z
		ag = bu
		ah = bv
		goto e
	}
	if l2 <= d7 {
		af = aF
		X = z
		ag = bu
		ah = bv
		goto e
	}
	al = aF
	br = d7
	bs = bu
	bt = bv
	goto eM
eR:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(u+h3+H>>3))))
	if int32(uint32(nG)>>(uint(H&7)%32))&1 == 0 {
		af = al
		X = z
		ag = bs
		ah = bt
		goto e
	}
	goto x
eT:
	nF = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	if H <= nF {
		goto x
	}
	d5 = d4 + 1
	d6 = d3
	goto eU
e8:
	ik = 0 - ab
	goto e9
fa:
	bv = aF
	goto fb
m:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = b3
	et = cI
	cL = cJ
	fd = b3
	dn = a4
	j3 = cK
	goto dl
ak:
	cI = il
	cJ = c
	b3 = l
	a4 = k
	cK = c
	goto m
df:
	if t == 34 {
		goto fc
	}
	if t != 22 {
		goto fd
	}
fc:
	if c != 0 {
		goto fe
	}
	c = 0
	f = f + 1
	goto a
al:
	cI = iB
	cJ = iC
	b3 = lz
	a4 = 1
	cK = iD
	goto m
ff:
	aH = 1
	bz = c
	bA = d8
	ec = c
fg:
	if base.F64_eq(ps, float64(0)) != 0 {
		goto fh
	}
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(n+bA<<1)+4)))
	S = base.F64_convert_i32_u(nL)
fi:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto am
	}
	ad = base.I32_trunc_sat_f64_s(S)
fj:
	cy = 1
	if base.F64_eq(e2, float64(0)) != 0 {
		bB = ad
		aI = cy
		goto n
	}
	if base.B2i32(ac != 0)|base.B2i32(uint32(ad+-56320) < 4294966272) != 0 {
		goto an
	}
	if l2 <= bA+1 {
		goto an
	}
	iv = bz
	iw = 6
	cz = 56320
fk:
	ix = 1
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(n+iv<<(uint(ix)%32)+iw))))
	nN = base.B2i32(ed&64512 == cz)
	if ed&64512 == cz {
		goto fl
	}
	iy = ix
fm:
	if ed&64512 == cz {
		goto fn
	}
	iz = ad
fo:
	bB = iz
	aI = iy
n:
	if bB == bx {
		goto fp
	}
	if ac != 0 {
		goto fq
	}
	iA = aI
fr:
	bC = iA + bz
	if by == aH {
		goto fs
	}
	cA = ec
ft:
	fq = 1
	if cw == aH {
		goto fu
	}
	ee = bC - ac
	if ee < 0 {
		goto ao
	}
	if l2 <= ee {
		goto ao
	}
	aH = aH + 1
	bz = bC
	bA = ee
	ec = cA
	goto fg
dh:
	im = c + bw
	if im < l2 {
		goto fv
	}
	in = l2
fw:
	if bw == 65535 {
		goto fx
	}
	am = in
fy:
	pt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pt, float64(0)) != 0 {
		goto fz
	}
	if am <= c {
		an = c
		goto o
	}
	d9 = c
	ea = T + c<<1
fA:
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if nI == bx {
		an = d9
		goto o
	}
	io = d9 + 1
	if am != io {
		d9 = io
		ea = ea + 2
		goto fA
	}
ap:
	an = am
o:
	is = an - c
	if is < by {
		goto fB
	}
	eb = c + by
fC:
	iB = is
	iC = an
	lz = base.F64_convert_i32_s(eb)
	iD = eb
	goto al
dk:
	d8 = c - ac
	if d8 < 0 {
		goto ak
	}
	if l2 <= d8 {
		goto ak
	}
	ps = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto ff
di:
	cw = 2147483647
	goto dj
fv:
	in = im
	goto fw
fx:
	am = l2
	goto fy
fz:
	if 255 < uint32(bx) {
		goto ap
	}
	aG = c
fD:
	ip = aG + 4
	if am < ip {
		goto fE
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(T+aG)))
	iq = nJ ^ bx*16843009
	if (iq^-1)&(iq+-16843009)&-2139062144 == 0 {
		aG = ip
		goto fD
	}
fE:
	if am <= aG {
		an = aG
		goto o
	}
	cx = aG
fF:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(T+cx))))
	if bx == nK {
		an = cx
		goto o
	}
	ir = cx + 1
	if ir < am {
		cx = ir
		goto fF
	}
	goto ap
fB:
	eb = an
	goto fC
fp:
	iB = aH + -1
	iC = bz
	lz = S
	iD = ec
	goto al
ao:
	cI = aH + 0
	cJ = bC
	b3 = S
	a4 = fq
	cK = cA
	goto m
fu:
	cI = cw
	cJ = bC
	b3 = S
	a4 = fq
	cK = cA
	goto m
fh:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(n+bA)+4)))
	S = base.F64_convert_i32_u(nM)
	goto fi
am:
	if base.F64_lt(S, float64(0)) != 0 {
		goto fG
	}
	it = 2147483647
fH:
	if base.F64_ne(S, S) != 0 {
		goto fI
	}
	iu = it
fJ:
	ad = iu
	goto fj
fG:
	it = -2147483648
	goto fH
fI:
	iu = 0
	goto fJ
an:
	if bz == ac {
		bB = ad
		aI = cy
		goto n
	}
	if ac == 0 {
		bB = ad
		aI = cy
		goto n
	}
	if uint32(ad+-57344) < 4294966272 {
		bB = ad
		aI = cy
		goto n
	}
	iv = bA
	iw = 2
	cz = 55296
	goto fk
fl:
	iy = 2
	goto fm
fn:
	iz = 65536
	goto fo
fq:
	iA = 0 - aI
	goto fr
fs:
	cA = bC
	goto ft
p:
	l = di
	k = 1
	f = f + 1
	goto a
fd:
	switch t + -20 {
	case 0, 1:
		goto aq
	case 2:
		goto fK
	case 3:
		goto ar
	default:
	}
	switch t + -35 {
	case 0:
		goto ar
	default:
	case 3, 4:
		goto aq
	}
fK:
	switch t + -24 {
	case 0, 1, 12, 13:
		goto fL
	case 2:
		goto fM
	case 3:
		goto fN
	default:
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	case 5:
		goto fO
	case 6:
		goto fP
	case 7:
		goto fQ
	}
fe:
	if t != 34 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	pu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pu, float64(0)) != 0 {
		goto fR
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1+2))))
	C = base.F64_convert_i32_u(nO)
fS:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = C
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto as
	}
	ef = base.I32_trunc_sat_f64_s(C)
fT:
	fr = 1
	switch ef + -10 {
	case 0, 3:
		di = C
		goto p
	case 1, 2:
		h = d
		p = C
		o = fr
		r = g
		q = e
		s = j
		goto b
	default:
	}
	if 2 <= uint32(ef+-8232) {
		h = d
		p = C
		o = fr
		r = g
		q = e
		s = j
		goto b
	}
	di = C
	goto p
fR:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+3))))
	C = base.F64_convert_i32_u(nP)
	goto fS
as:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fU
	}
	iE = 2147483647
fV:
	if base.F64_ne(C, C) != 0 {
		goto fW
	}
	iF = iE
fX:
	ef = iF
	goto fT
fU:
	iE = -2147483648
	goto fV
fW:
	iF = 0
	goto fX
y:
	if cF == 0 {
		f = ae
		goto a
	}
	jA = cb + cF<<3
	bF = *(*int32)(unsafe.Add(a, uint32(jA+-4)))
	cG = *(*int32)(unsafe.Add(a, uint32(jA+-8)))
	if cG == -1 {
		f = ae
		goto a
	}
	if bF == -1 {
		f = ae
		goto a
	}
	if bF <= cG {
		f = ae
		goto a
	}
	aL = bF - cG
	if g != 0 {
		goto fY
	}
	if l2 < aL+c {
		goto fZ
	}
	lD = float64(0)
f0:
	W = lD
f1:
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	lE = float64(0)
	if base.F64_gt(W, lE)|base.F64_lt(W, lE) != 0 {
		h = d
		p = W
		o = b9
		r = g
		q = e
		s = j
		goto b
	}
	pB = *(*float64)(unsafe.Add(a, uint32(l4)))
	pC = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto f2
	}
	jB = 0
f3:
	jC = c - jB
	aM = cG
	aN = jC
f4:
	jD = base.F64_eq(pC, float64(0))
	if jD != 0 {
		goto f5
	}
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(n+aM<<1)+4)))
	aA = base.F64_convert_i32_u(oh)
f6:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto at
	}
	bG = base.I32_trunc_sat_f64_s(aA)
f7:
	if jD != 0 {
		goto f8
	}
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(n+aN<<1)+4)))
	aB = base.F64_convert_i32_u(oj)
f9:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto au
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto au
	}
	ao = base.I32_trunc_sat_f64_s(aB)
ga:
	ep = 1
	jI = base.F64_eq(pB, float64(0))
	if jI != 0 {
		goto z
	}
	if uint32(bG+-56320) < 4294966272 {
		goto z
	}
	if bF <= aM+1 {
		goto z
	}
	jJ = 1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(n+aM<<(uint(jJ)%32)+6))))
	if jK&64512 != 56320 {
		cH = bG
		eq = jJ
		goto av
	}
	cH = bG<<10 + jK + -56613888
	eq = 2
av:
	if jI != 0 {
		aO = ao
		bH = ep
		goto q
	}
	if uint32(ao+-56320) < 4294966272 {
		aO = ao
		bH = ep
		goto q
	}
	if l2 <= aN+1 {
		aO = ao
		bH = ep
		goto q
	}
	jL = 1
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(n+aN<<(uint(jL)%32)+6))))
	if jM&64512 != 56320 {
		aO = ao
		bH = jL
		goto q
	}
	aO = ao<<10 + jM + -56613888
	bH = 2
q:
	if uint32(t) < 38 {
		jZ = aO
		j0 = cH
		goto gb
	}
	ol = m.G0
	er = ol - 16
	m.G0 = er
	Fn8850(m, er, v)
	a = m.M
	om = base.B2i32(v == 2)
	if v == 2 {
		goto gc
	}
	jN = 35130032
gd:
	on = base.B2i32(v == 1)
	if v == 1 {
		goto ge
	}
	jO = jN
gf:
	if v != 0 {
		goto gg
	}
	jP = 35129984
gh:
	pD = *(*float64)(unsafe.Add(a, uint32(jP)))
	if v == 2 {
		goto gi
	}
	jQ = 35132244
gj:
	if v == 1 {
		goto gk
	}
	jR = jQ
gl:
	if v != 0 {
		goto gm
	}
	jS = 35132232
gn:
	oo = *(*int32)(unsafe.Add(a, uint32(jS)))
	op = Fn9483(m, base.I32_trunc_sat_f64_u(pD), oo, cH)
	a = m.M
	m.G0 = er + 16
	oq = m.G0
	es = oq - 16
	m.G0 = es
	Fn8850(m, es, v)
	a = m.M
	or = base.B2i32(v == 2)
	if v == 2 {
		goto gp
	}
	jT = 35130032
gq:
	os = base.B2i32(v == 1)
	if v == 1 {
		goto gr
	}
	jU = jT
gs:
	if v != 0 {
		goto gt
	}
	jV = 35129984
gu:
	pE = *(*float64)(unsafe.Add(a, uint32(jV)))
	if v == 2 {
		goto gv
	}
	jW = 35132244
gw:
	if v == 1 {
		goto gx
	}
	jX = jW
gy:
	if v != 0 {
		goto gz
	}
	jY = 35132232
gA:
	ot = *(*int32)(unsafe.Add(a, uint32(jY)))
	ou = Fn9483(m, base.I32_trunc_sat_f64_u(pE), ot, aO)
	a = m.M
	m.G0 = es + 16
	jZ = ou
	j0 = op
gb:
	if j0 != jZ {
		h = d
		p = W
		o = b9
		r = g
		q = e
		s = j
		goto b
	}
	j1 = bH + aN
	j2 = eq + aM
	if j2 < bF {
		aM = j2
		aN = j1
		goto f4
	}
	if j1 != jC+aL {
		h = d
		p = W
		o = b9
		r = g
		q = e
		s = j
		goto b
	}
	if g != 0 {
		goto gB
	}
	c = aL + c
	l = W
	k = 2
	f = ae
	g = 0
	goto a
aq:
	eh = f + 3
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	if t == 20 {
		cF = bD
		ae = eh
		goto y
	}
	if t == 38 {
		cF = bD
		ae = eh
		goto y
	}
	ei = eh + bD<<1
	if bD == 0 {
		f = ei
		goto a
	}
	iI = bD
	ej = i + 3
gC:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	iK = cb + iJ<<3
	nS = *(*int32)(unsafe.Add(a, uint32(iK+-8)))
	if nS == -1 {
		goto aw
	}
	nT = *(*int32)(unsafe.Add(a, uint32(iK+-4)))
	if nT == -1 {
		goto aw
	}
	cF = iJ
	ae = ei
	goto y
ar:
	if c == l2 {
		c = l2
		f = f + 1
		goto a
	}
	if t != 35 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	pv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pv, float64(0)) != 0 {
		goto gD
	}
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1)+4)))
	D = base.F64_convert_i32_u(nQ)
gE:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = D
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	eg = base.I32_trunc_sat_f64_s(D)
gF:
	fs = 1
	switch eg + -10 {
	case 0, 3:
		di = D
		goto p
	case 1, 2:
		h = d
		p = D
		o = fs
		r = g
		q = e
		s = j
		goto b
	default:
	}
	if uint32(eg+-8232) < 2 {
		di = D
		goto p
	}
	h = d
	p = D
	o = fs
	r = g
	q = e
	s = j
	goto b
gD:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(n+c)+4)))
	D = base.F64_convert_i32_u(nR)
	goto gE
ax:
	if base.F64_lt(D, float64(0)) != 0 {
		goto gG
	}
	iG = 2147483647
gH:
	if base.F64_ne(D, D) != 0 {
		goto gI
	}
	iH = iG
gJ:
	eg = iH
	goto gF
gG:
	iG = -2147483648
	goto gH
gI:
	iH = 0
	goto gJ
aw:
	iL = iI + -1
	if iL == 0 {
		f = ei
		goto a
	}
	iI = iL
	ej = ej + 2
	goto gC
ay:
	h = d
	p = dg
	o = 2
	r = g
	q = e
	s = j
	goto b
fQ:
	od = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	jv = e + 1
	oe = *(*int32)(unsafe.Add(a, _consts[15]))
	if jv*20 <= oe {
		goto gK
	}
	Fn8831(m, b+208, e)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto d
	}
gK:
	pA = *(*float64)(unsafe.Add(a, _consts[16]))
	jw = e*20 + base.I32_trunc_sat_f64_u(pA)
	jx = 2147483647
	if uint32(jw) < uint32(jx) {
		goto gL
	}
	jy = jx
gM:
	bE = u + jy
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = od
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = c
	jz = 7
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = f + jz
	*(*int32)(unsafe.Add(a, uint32(bE))) = jz
	og = *(*int32)(unsafe.Add(a, uint32(i)+3))
	f = og
	e = jv
	goto a
fP:
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	ju = n8 << 2
	n9 = *(*int32)(unsafe.Add(a, uint32(aj+ju)))
	if c != n9 {
		goto gN
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ca+ju)))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(i)+3)))
	if ob < oa {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
gN:
	oc = *(*int32)(unsafe.Add(a, uint32(i)+5))
	f = oc
	goto a
fO:
	jo = *(*int32)(unsafe.Add(a, uint32(i)+1))
	if g != 0 {
		goto gO
	}
	cE = 0
	jp = c + 1
	if l2 <= jp {
		h = d
		p = l
		o = k
		r = cE
		q = e
		s = j
		goto b
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1)+4)))
	if jq&64512 != 55296 {
		h = d
		p = l
		o = k
		r = cE
		q = e
		s = j
		goto b
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(n+jp<<1)+4)))
	if uint32((jr+8192)&65535) < 64512 {
		h = d
		p = l
		o = k
		r = cE
		q = e
		s = j
		goto b
	}
	if jr+jq<<10+-56613888 != jo {
		h = d
		p = l
		o = k
		r = cE
		q = e
		s = j
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
fN:
	el = j + -1
	aK = dq + el*24
	jf = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if n4 == 0 {
		goto gP
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if d <= em {
		jn = d
		goto gQ
	}
	n5 = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	pz = *(*float64)(unsafe.Add(a, _consts[17]))
	cC = base.I32_trunc_sat_f64_u(pz) + d<<3 + -8
	jh = d
gR:
	ji = 2147483647
	if uint32(cC) < uint32(ji) {
		goto gS
	}
	jj = ji
gT:
	jk = cB + jj
	en = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 65535 < cD {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cB+L+cD<<2))) = en
az:
	jm = jh + -1
	if em < jm {
		cC = cC + -8
		jh = jm
		goto gR
	}
	jn = em
gQ:
	h = jn
	p = l
	o = k
	r = jg
	q = jf
	s = el
	goto b
fM:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+3))
	aJ = dq + j*24
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = n1
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = n0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c
	jb = e + 1
	n2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if jb*20 <= n2 {
		goto gV
	}
	Fn8831(m, b+208, e)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto d
	}
gV:
	py = *(*float64)(unsafe.Add(a, _consts[16]))
	jc = e*20 + base.I32_trunc_sat_f64_u(py)
	jd = 2147483647
	if uint32(jc) < uint32(jd) {
		goto gW
	}
	je = jd
gX:
	ek = u + je
	*(*int32)(unsafe.Add(a, uint32(ek)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ek))) = 3
	ft = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ft
	if nZ&255 != 0 {
		goto gY
	}
	dh = float64(0)
gZ:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dh
	l = dh
	k = ft
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dh)
	e = jb
	j = j + 1
	goto a
fL:
	lA = float64(0)
	if c < 1 {
		b1 = lA
		goto r
	}
	pw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(pw, float64(0)) != 0 {
		goto g0
	}
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1+2))))
	au = base.F64_convert_i32_u(nU)
g1:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	O = base.I32_trunc_sat_f64_s(au)
g2:
	if O < 97 {
		goto g3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(O) < 123 {
		goto g4
	}
	e3 = float64(0)
g5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e3
	iP = 0
	lB = e3
g6:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(O) < 58 {
		goto g7
	}
	e6 = float64(0)
g8:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e6
	iQ = iP
	av = e6
	aw = lB
g9:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	iT = base.I32_trunc_sat_f64_s(aw)
ha:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	iW = base.I32_trunc_sat_f64_s(av)
hb:
	iX = iT | (iQ | base.B2i32(O == 95)) | iW
	e7 = base.F64_convert_i32_s(iX)
	if do == 0 {
		b1 = e7
		goto r
	}
	if iX != 0 {
		b1 = e7
		goto r
	}
	if uint32(t) < 36 {
		b1 = e7
		goto r
	}
	b1 = base.F64_convert_i32_u(base.B2i32(O == 383) | base.B2i32(O == 8490))
r:
	if l2 <= c {
		b2 = lA
		goto s
	}
	px = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(px, float64(0)) != 0 {
		goto hc
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1)+4)))
	ax = base.F64_convert_i32_u(nW)
hd:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	P = base.I32_trunc_sat_f64_s(ax)
he:
	if P < 97 {
		goto hf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(P) < 123 {
		goto hg
	}
	e8 = float64(0)
hh:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e8
	i1 = 0
	lC = e8
hi:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(P) < 58 {
		goto hj
	}
	fb = float64(0)
hk:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = fb
	i2 = i1
	ay = fb
	az = lC
hl:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto aE
	}
	i5 = base.I32_trunc_sat_f64_s(az)
hm:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	i8 = base.I32_trunc_sat_f64_s(ay)
hn:
	i9 = i5 | (i2 | base.B2i32(P == 95)) | i8
	fc = base.F64_convert_i32_s(i9)
	if do == 0 {
		b2 = fc
		goto s
	}
	if i9 != 0 {
		b2 = fc
		goto s
	}
	if uint32(t) < 36 {
		b2 = fc
		goto s
	}
	b2 = base.F64_convert_i32_u(base.B2i32(P == 383) | base.B2i32(P == 8490))
s:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = b2
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	lY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lZ
	nY = Fn10151(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	if nY&-3 != 0 {
		goto ho
	}
	dg = float64(1)
hp:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(t == 24) | base.B2i32(t == 36))
	dm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ma
	ja = Fn10151(m, b+112, b+96)
	a = m.M
	if ja == 2 {
		goto ay
	}
	if ja == 0 {
		goto ay
	}
	l = dg
	k = 2
	f = f + 1
	goto a
g0:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+3))))
	au = base.F64_convert_i32_u(nV)
	goto g1
aA:
	if base.F64_lt(au, float64(0)) != 0 {
		goto hq
	}
	iM = 2147483647
hr:
	if base.F64_ne(au, au) != 0 {
		goto hs
	}
	iN = iM
ht:
	O = iN
	goto g2
hq:
	iM = -2147483648
	goto hr
hs:
	iN = 0
	goto ht
g3:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	e4 = float64(0)
	if 47 < O {
		goto hu
	}
	e5 = e4
hv:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e5
	iO = base.B2i32(uint32(O+-65) < 26)
	if O < 48 {
		iQ = iO
		av = e5
		aw = e4
		goto g9
	}
	iP = iO
	lB = e4
	goto g6
g4:
	e3 = float64(1)
	goto g5
hu:
	e5 = float64(1)
	goto hv
g7:
	e6 = float64(1)
	goto g8
aB:
	if base.F64_lt(aw, float64(0)) != 0 {
		goto hw
	}
	iR = 2147483647
hx:
	if base.F64_ne(aw, aw) != 0 {
		goto hy
	}
	iS = iR
hz:
	iT = iS
	goto ha
hw:
	iR = -2147483648
	goto hx
hy:
	iS = 0
	goto hz
aC:
	if base.F64_lt(av, float64(0)) != 0 {
		goto hA
	}
	iU = 2147483647
hB:
	if base.F64_ne(av, av) != 0 {
		goto hC
	}
	iV = iU
hD:
	iW = iV
	goto hb
hA:
	iU = -2147483648
	goto hB
hC:
	iV = 0
	goto hD
hc:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(n+c)+4)))
	ax = base.F64_convert_i32_u(nX)
	goto hd
aD:
	if base.F64_lt(ax, float64(0)) != 0 {
		goto hE
	}
	iY = 2147483647
hF:
	if base.F64_ne(ax, ax) != 0 {
		goto hG
	}
	iZ = iY
hH:
	P = iZ
	goto he
hE:
	iY = -2147483648
	goto hF
hG:
	iZ = 0
	goto hH
hf:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	e9 = float64(0)
	if 47 < P {
		goto hI
	}
	fa = e9
hJ:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = fa
	i0 = base.B2i32(uint32(P+-65) < 26)
	if P < 48 {
		i2 = i0
		ay = fa
		az = e9
		goto hl
	}
	i1 = i0
	lC = e9
	goto hi
hg:
	e8 = float64(1)
	goto hh
hI:
	fa = float64(1)
	goto hJ
hj:
	fb = float64(1)
	goto hk
aE:
	if base.F64_lt(az, float64(0)) != 0 {
		goto hK
	}
	i3 = 2147483647
hL:
	if base.F64_ne(az, az) != 0 {
		goto hM
	}
	i4 = i3
hN:
	i5 = i4
	goto hm
hK:
	i3 = -2147483648
	goto hL
hM:
	i4 = 0
	goto hN
aF:
	if base.F64_lt(ay, float64(0)) != 0 {
		goto hO
	}
	i6 = 2147483647
hP:
	if base.F64_ne(ay, ay) != 0 {
		goto hQ
	}
	i7 = i6
hR:
	i8 = i7
	goto hn
hO:
	i6 = -2147483648
	goto hP
hQ:
	i7 = 0
	goto hR
ho:
	dg = float64(0)
	goto hp
gW:
	je = jc
	goto gX
gY:
	dh = float64(1)
	goto gZ
gP:
	n6 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	n7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	c = n7
	f = n6
	g = jg
	e = jf
	j = el
	goto a
gS:
	jj = cC
	goto gT
gU:
	jl = cD << 2
	if !(131071 < uint32(cD)) {
		*(*int32)(unsafe.Add(a, uint32(cB+Y+jl)+uint32(_consts[21]))) = en
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cB+ai+jl)+uint32(_consts[22]))) = en
	goto az
gO:
	eo = c + -2
	if eo < 0 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(n+eo<<1)+4)))
	if js&64512 != 55296 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1+2))))
	if uint32((jt+8192)&65535) < 64512 {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	if jt+js<<10+-56613888 != jo {
		h = d
		p = l
		o = k
		r = g
		q = e
		s = j
		goto b
	}
	c = eo
	f = f + 5
	goto a
gL:
	jy = jw
	goto gM
fY:
	W = base.F64_convert_i32_u(int32(uint32(c-aL) >> 31))
	goto f1
fZ:
	lD = float64(1)
	goto f0
f2:
	jB = aL
	goto f3
f5:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM)+4)))
	aA = base.F64_convert_i32_u(oi)
	goto f6
at:
	if base.F64_lt(aA, float64(0)) != 0 {
		goto hS
	}
	jE = 2147483647
hT:
	if base.F64_ne(aA, aA) != 0 {
		goto hU
	}
	jF = jE
hV:
	bG = jF
	goto f7
hS:
	jE = -2147483648
	goto hT
hU:
	jF = 0
	goto hV
f8:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN)+4)))
	aB = base.F64_convert_i32_u(ok)
	goto f9
au:
	if base.F64_lt(aB, float64(0)) != 0 {
		goto hW
	}
	jG = 2147483647
hX:
	if base.F64_ne(aB, aB) != 0 {
		goto hY
	}
	jH = jG
hZ:
	ao = jH
	goto ga
hW:
	jG = -2147483648
	goto hX
hY:
	jH = 0
	goto hZ
z:
	cH = bG
	eq = 1
	goto av
gc:
	jN = 35130016
	goto gd
ge:
	jO = 35130000
	goto gf
gg:
	jP = jO
	goto gh
gi:
	jQ = 35132240
	goto gj
gk:
	jR = 35132236
	goto gl
gm:
	jS = jR
	goto gn
gp:
	jT = 35130016
	goto gq
gr:
	jU = 35130000
	goto gs
gt:
	jV = jU
	goto gu
gv:
	jW = 35132240
	goto gw
gx:
	jX = 35132236
	goto gy
gz:
	jY = jX
	goto gA
gB:
	c = c - aL
	l = W
	k = 2
	f = ae
	goto a
dn:
	j7 = j5
	goto do
dp:
	dj = float64(4)
	goto dq
bR:
	kc = ka
	goto bS
bT:
	dk = float64(4)
	goto bU
bv:
	kd = 0
	ke = c - Z
	if ke < kd {
		goto aG
	}
	if l2 <= ke {
		goto aG
	}
	pH = *(*float64)(unsafe.Add(a, uint32(l4)))
	pI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ew = 1
	ex = -1
	if Z != 0 {
		goto h0
	}
	cO = ew
h1:
	kf = 0
	cP = n + fC + (c<<(uint(ew)%32) - Z<<(uint(ew)%32))
	bK = kf
	aP = c
	ey = c
h2:
	if base.F64_eq(pI, float64(0)) != 0 {
		goto h3
	}
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(cP+-2))))
	K = base.F64_convert_i32_u(oz)
h4:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	bL = base.I32_trunc_sat_f64_s(K)
h5:
	if t != 7 {
		goto h6
	}
	if bL != ak {
		goto t
	}
	if base.F64_eq(pH, float64(0))|base.B2i32(uint32(ak+-56320) < 4294966272)|base.B2i32(l2 <= kf-Z+aP+1) != 0 {
		goto aI
	}
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	if oB&64512 == 56320 {
		goto t
	}
aI:
	bM = aP + cO
	if a7+ex == bK {
		goto h7
	}
	bN = ey
h8:
	if cN+ex == bK {
		goto h9
	}
	ez = bK + 1
	ki = cO - Z + aP
	if ki < 0 {
		aQ = ez
		aR = bM
		aC = K
		aS = bN
		goto j
	}
	if l2 <= ki {
		aQ = ez
		aR = bM
		aC = K
		aS = bN
		goto j
	}
	cP = cP + cO<<1
	bK = ez
	aP = bM
	ey = bN
	goto h2
bt:
	cN = 2147483647
	goto bu
aG:
	aQ = kd
	aR = c
	aC = dc
	aS = c
	goto j
h0:
	cO = ex
	goto h1
t:
	aQ = bK
	aR = aP
	aC = K
	aS = ey
	goto j
h9:
	aQ = cN
	aR = bM
	aC = K
	aS = bN
	goto j
h3:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(n-Z+aP+4))))
	K = base.F64_convert_i32_u(oA)
	goto h4
aH:
	if base.F64_lt(K, float64(0)) != 0 {
		goto ia
	}
	kg = 2147483647
ib:
	if base.F64_ne(K, K) != 0 {
		goto ic
	}
	kh = kg
id:
	bL = kh
	goto h5
ia:
	kg = -2147483648
	goto ib
ic:
	kh = 0
	goto id
h6:
	if 255 < bL {
		goto t
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(u+dr+bL>>3))))
	if int32(uint32(oC)>>(uint(bL&7)%32))&1 == 0 {
		goto t
	}
	goto aI
h7:
	bN = bM
	goto h8
bh:
	kn = kl
	goto bi
H:
	goto bj
bn:
	eD = cS & 3
	if 1 < uint32(eD+-1) {
		goto ie
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aU == U {
		eX = ap
		eY = aq
		goto A
	}
	eE = 1
	ky = base.B2i32(eD == eE)
	if eD != eE {
		eL = eE
		eM = ky
		goto aJ
	}
	kz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bP = fB + kz
ig:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if kA == 18 {
		goto ih
	}
	switch kA + -1 {
	case 0:
		goto ii
	case 1:
		goto ij
	default:
	}
	eL = -1
	eM = 1
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	B = aU + eL
	lI = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = lI
	if cS&4 == 0 {
		ar = B
		goto k
	}
	if base.F64_eq(lH, float64(0)) != 0 {
		ar = B
		goto k
	}
	if eM == 0 {
		goto ik
	}
	eN = B + -1
	if eN < 0 {
		ar = B
		goto k
	}
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(n+B<<1)+4)))
	if uint32((oO+8192)&65535) < 64512 {
		goto il
	}
	kJ = eN
im:
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(n+eN<<1)+4)))
	if oP&64512 != 55296 {
		goto in
	}
	kK = kJ
io:
	ar = kK
k:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	eO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= eO {
		kT = h
		goto ip
	}
	oS = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	pO = *(*float64)(unsafe.Add(a, _consts[17]))
	c2 = base.I32_trunc_sat_f64_u(pO) + h<<3 + -8
	kN = h
iq:
	kO = 2147483647
	if uint32(c2) < uint32(kO) {
		goto ir
	}
	kP = kO
is:
	kQ = c1 + kP
	eP = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 65535 < c3 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(c1+L+c3<<2))) = eP
aK:
	kS = kN + -1
	if eO < kS {
		c2 = c2 + -8
		kN = kS
		goto iq
	}
	kT = eO
ip:
	oT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = kT
	c = ar
	l = lI
	k = 1
	f = oT
	g = ap
	e = cR
	j = aq
	goto a
bl:
	kq = ko
	goto bm
bq:
	kt = cU
	goto br
bs:
	kv = cV << 2
	if !(131071 < uint32(cV)) {
		*(*int32)(unsafe.Add(a, uint32(cT+Y+kv)+uint32(_consts[21]))) = eC
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cT+ai+kv)+uint32(_consts[22]))) = eC
	goto I
A:
	if aT != 0 {
		ap = eX
		cR = aT
		aq = eY
		goto bk
	}
	goto H
ie:
	if cS != 3 {
		goto iu
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = dq + eQ*24
	oU = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if oU == 0 {
		goto iv
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(aX)))
	eR = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if h <= eR {
		k0 = h
		goto iw
	}
	oX = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	pP = *(*float64)(unsafe.Add(a, _consts[17]))
	c5 = base.I32_trunc_sat_f64_u(pP) + h<<3 + -8
	kU = h
ix:
	kV = 2147483647
	if uint32(c5) < uint32(kV) {
		goto iy
	}
	kW = kV
iz:
	kX = c4 + kW
	eS = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 65535 < c6 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(c4+L+c6<<2))) = eS
aL:
	kZ = kU + -1
	if eR < kZ {
		c5 = c5 + -8
		kU = kZ
		goto ix
	}
	k0 = eR
iw:
	oY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	d = k0
	c = oW
	l = p
	k = o
	f = oY
	g = oV
	e = aT
	j = eQ
	goto a
aM:
	if base.F64_eq(pK, float64(0)) != 0 {
		goto aN
	}
	if aV&64512 != 56320 {
		goto aN
	}
	eL = -1
	eM = ky
	goto aJ
ij:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(bP+1))))
	aV = oJ
	goto aM
ii:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(bP+1))))
	aV = oI
	goto aM
ih:
	bP = bP + 4
	goto ig
aN:
	cW = aU + -1
	if base.F64_eq(lH, float64(0)) != 0 {
		goto iB
	}
	if cW < U {
		V = cW
		goto i
	}
	eF = n + 2 + aU<<1
	eG = cW
iC:
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	if aV == oK {
		V = eG
		goto i
	}
	eH = eG + -1
	if U <= eH {
		eF = eF + -2
		eG = eH
		goto iC
	}
	V = eH
i:
	if V < U {
		eX = ap
		eY = aq
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= eJ {
		kI = h
		goto iD
	}
	oN = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	pN = *(*float64)(unsafe.Add(a, _consts[17]))
	cZ = base.I32_trunc_sat_f64_u(pN) + h<<3 + -8
	kC = h
iE:
	kD = 2147483647
	if uint32(cZ) < uint32(kD) {
		goto iF
	}
	kE = kD
iG:
	kF = cY + kE
	eK = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 65535 < c0 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(cY+L+c0<<2))) = eK
aO:
	kH = kC + -1
	if eJ < kH {
		cZ = cZ + -8
		kC = kH
		goto iE
	}
	kI = eJ
iD:
	d = kI
	c = V
	l = p
	k = o
	f = kz
	g = ap
	e = cR
	j = aq
	goto a
iB:
	if !(uint32(aV) < 256) {
		V = U + -1
		goto i
	}
	if aU+-4 < U {
		bQ = cW
		goto aP
	}
	aW = aU
iI:
	oL = *(*int32)(unsafe.Add(a, uint32(n+aW)))
	kB = oL ^ aV*16843009
	if (kB^-1)&(kB+-16843009)&-2139062144 != 0 {
		goto iJ
	}
	if U <= aW+-8 {
		aW = aW + -4
		goto iI
	}
	bQ = aW + -5
aP:
	if bQ < U {
		V = bQ
		goto i
	}
	cX = bQ
iK:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(T+cX))))
	if aV == oM {
		V = cX
		goto i
	}
	eI = cX + -1
	if U <= eI {
		cX = eI
		goto iK
	}
	V = eI
	goto i
iJ:
	bQ = aW + -1
	goto aP
iF:
	kE = cZ
	goto iG
iH:
	kG = c0 << 2
	if !(131071 < uint32(c0)) {
		*(*int32)(unsafe.Add(a, uint32(cY+Y+kG)+uint32(_consts[21]))) = eK
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cY+ai+kG)+uint32(_consts[22]))) = eK
	goto aO
ik:
	if l2 <= B {
		ar = B
		goto k
	}
	kL = n + B<<1
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(kL+2))))
	kM = 64512
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(kL)+4)))
	ar = B + base.B2i32(oQ&kM == 55296)&base.B2i32(oR&kM == 56320)
	goto k
il:
	kJ = B
	goto im
in:
	kK = B
	goto io
ir:
	kP = c2
	goto is
it:
	kR = c3 << 2
	if !(131071 < uint32(c3)) {
		*(*int32)(unsafe.Add(a, uint32(c1+Y+kR)+uint32(_consts[21]))) = eP
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c1+ai+kR)+uint32(_consts[22]))) = eP
	goto aK
iu:
	eT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= eT {
		da = h
		goto iL
	}
	o0 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	pQ = *(*float64)(unsafe.Add(a, _consts[17]))
	c8 = base.I32_trunc_sat_f64_u(pQ) + h<<3 + -8
	k1 = h
iM:
	k2 = 2147483647
	if uint32(c8) < uint32(k2) {
		goto iN
	}
	k3 = k2
iO:
	k4 = c7 + k3
	eU = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 65535 < c9 {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(c7+L+c9<<2))) = eU
aQ:
	k6 = k1 + -1
	if eT < k6 {
		c8 = c8 + -8
		k1 = k6
		goto iM
	}
	da = eT
iL:
	k7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k9 = da + 1
	o1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if k9<<3 <= o1 {
		goto iQ
	}
	la = b + 208
	o2 = m.G0
	bR = o2 - 16
	m.G0 = bR
	eV = da << 3
	lb = eV + 8
	eW = *(*int32)(unsafe.Add(a, _consts[19]))
	if lb <= eW {
		goto iR
	}
	if eW != 0 {
		goto iS
	}
	b4 = float64(4096)
iT:
	if base.F64_gt(b4, float64(-2.147483649e+09)) == 0 {
		goto aR
	}
	if base.F64_lt(b4, float64(2.147483648e+09)) == 0 {
		goto aR
	}
	lc = base.I32_trunc_sat_f64_s(b4)
iU:
	bS = lc
iV:
	if bS < lb {
		bS = bS << 1
		goto iV
	}
	Fn8829(m, bR, bS)
	a = m.M
	mb = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	lJ = *(*float64)(unsafe.Add(a, uint32(bR)))
	lK = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.F64_eq(lK, float64(0)) != 0 {
		goto aS
	}
	if eV == 0 {
		goto aS
	}
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ld+base.I32_trunc_sat_f64_u(lJ), ld+base.I32_trunc_sat_f64_u(lK), eV)
aS:
	*(*int64)(unsafe.Add(a, _consts[20])) = mb
	o4 = 0
	*(*float64)(unsafe.Add(a, _consts[17])) = lJ
	*(*int32)(unsafe.Add(a, _consts[19])) = bS
iR:
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(la)+8)) = fx
	*(*int64)(unsafe.Add(a, uint32(la))) = fx
	m.G0 = bR + 16
iQ:
	pR = *(*float64)(unsafe.Add(a, _consts[17]))
	le = da<<3 + base.I32_trunc_sat_f64_u(pR)
	lf = 2147483647
	if uint32(le) < uint32(lf) {
		goto iW
	}
	lg = lf
iX:
	lh = u + lg
	*(*int32)(unsafe.Add(a, uint32(lh))) = k7 + 131072
	li = aj + k7<<2
	o5 = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(li))) = k8
	o6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = k9
	c = k8
	l = p
	k = o
	f = o6
	g = ap
	e = aT
	j = aq
	goto a
iv:
	oZ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eX = oZ
	eY = eQ
	goto A
iy:
	kW = c5
	goto iz
iA:
	kY = c6 << 2
	if !(131071 < uint32(c6)) {
		*(*int32)(unsafe.Add(a, uint32(c4+Y+kY)+uint32(_consts[21]))) = eS
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c4+ai+kY)+uint32(_consts[22]))) = eS
	goto aL
iN:
	k3 = c8
	goto iO
iP:
	k5 = c9 << 2
	if !(131071 < uint32(c9)) {
		*(*int32)(unsafe.Add(a, uint32(c7+Y+k5)+uint32(_consts[21]))) = eU
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c7+ai+k5)+uint32(_consts[22]))) = eU
	goto aQ
aR:
	o3 = Fn10005(m, b4)
	a = m.M
	lc = o3
	goto iU
iS:
	b4 = base.F64_convert_i32_s(eW)
	goto iT
iW:
	lg = le
	goto iX
}
