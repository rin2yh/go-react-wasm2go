package p107

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p106"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bT, a, bU, bV, bW, f, e, d, bX, bY, bZ, D, b0, b1, b2, b3 int32
	var E, b4, b5, b6, b7, F, b8, b9, ca, cb, G, cc, cd, ce, cf, H int32
	var cg, ch, ci, cj, ck, cl, I, J, cm, cn, co, cp, K, cq, L, N int32
	var cr, cs, ct, cu, O, cv, cw, cx, P, cy, cz, cA, cB, cC, cD, cE int32
	var Q, R, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, S, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var T, U, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, V, dP, dQ, W, dR, dS, dT, dU, dV, X, dW, dX, Y int64
	var Z, dY, dZ, aa, ab, d0, d1, ac, d2, d3, ad, ae, d4, d5, af, d6 int64
	var d7, u, d8, ag, d9, ea, ah, eb, ec, ai, aj, ed, ee, ef, eg, eh int64
	var ak, ei, ej, al, ek, el, am, em, en, eo, an, ep, eq, ao, ap, er int64
	var es, et, k, aq, ar, eu, ev, ew, ex, ey, ez, eA, as, eB, eC, at int64
	var eD, eE, au, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, l, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, av, aw, v, eY, eZ, e0, e1, e2, e3 int64
	var ax, ay, e4, e5, e6, az, aA, e7, e8, n, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, aB, aC, aD, fi, fj, fk, fl, fm, fn, aE, aF, aG, fo int64
	var fp, aH, aI, fq, fr, fs, ft, fu, fv, fw, aJ, aK, aL, fx, fy, aM int64
	var aN, fz, fA, fB, fC, fD, fE, fF, aO, aP, aQ, fG, fH, aR, aS, fI int64
	var fJ, fK, fL, fM, fN, fO, aT, aU, aV, fP, fQ, fR, fS, fT, fU, fV int64
	var w, fW, fX, fY, fZ, f0, f1, f2, f3, f4, aW, aX, aY, f5, f6, aZ int64
	var a0, a1, f7, f8, a2, a3, a4, f9, ga, a5, a6, a7, a8, gb, gc, a9 int64
	var gd, ge, ba, gf, gg, gh, gi, gj, bb, bc, bd, be, gk, gl, gm, o int64
	var bf, bg, gn, gp, gq, gr, gs, gt, gu, gv, gw, bh, bi, bj, bk, gx int64
	var gy, gz, bl, bm, bn, gA, gB, gC, gD, bo, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, g, hj, hk, x, hl, hm, hn, ho, hp, bp, hq, hr, hs int64
	var ht, bq, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, br, bs, p, hR, hS, hT, hU int64
	var bt, bu, hV, hW, hX, bv, bw, bx, hY, hZ, h0, h1, i, h2, q, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, r, iD, iE, iF, iG, by, bz, h, iH, iI, y, iJ, iK, iL int64
	var iM, bA, iN, iO, iP, iQ, j, iR, s, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, bB int64
	var bC, t, je, jf, jg, jh, bD int64
	var ji, bE, bF, bG, bH, jj, jk, jl, bI, bJ, bK, jm, jn, bL, jo, bM float64
	var bN, bO, jp, bP, bQ, bR, z, A, bS, B, C float64
	bT = m.G0
	a = bT - 5664
	m.G0 = a
	if 33030144 <= uint32(a+3600) {
		goto g
	}
	bU = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bU-(a+3600)) < 131073 {
		goto g
	}
	Fn8678(m, a+3600)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	dN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dO
	Fn10157(m, a+3584, a+1872, 125304, 5723232)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3592))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	ji = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	d = e + base.I32_trunc_sat_f64_u(ji)
	bX = *(*int32)(unsafe.Add(b, uint32(d)))
	switch bX + -7 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 10:
		goto H
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695153313346224128
c:
	m.G0 = a + 5664
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bP
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bu
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hX
	Fn10157(m, a+5648, a+736, 747848, 5723736)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bv
	Fn341(m, a+3408, l1, a+720)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if 1 < uint64(bx+-1) {
		goto I
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto i
	}
j:
	iP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iQ
	Fn10157(m, a+5648, a+528, 747848, 5724096)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = j
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iR
	if j == 0 {
		goto J
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if j != 7 {
		s = j
		C = B
		goto k
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		s = j
		C = B
		goto k
	}
J:
	s = 195
	C = float64(803592)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = s
	if s&4294967167 != 67 {
		goto K
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iT
L:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if iY&4294967167 != 67 {
		goto M
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = i0
N:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i6
	Fn10157(m, a+3504, a+480, 724936, 5724168)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i8
	Fn9896(m, a+3488, a+464)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if i9&4294967167 != 67 {
		goto O
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jb
l:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bC
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4695149739933433856
	je = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4695150152250294272
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = t
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bD
	Fn10143(m, l0, 7, a+2640)
	b = m.M
	goto c
m:
	bP = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bM
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bk
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gz
	Fn10157(m, a+5648, a+1104, 747848, 5724312)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bl
	Fn341(m, a+3360, l1, a+1088)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	if 1 < uint64(bn+-1) {
		goto P
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto o
	}
p:
	hs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ht
	Fn10157(m, a+5648, a+896, 747848, 5724672)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bq
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = hu
	if bq&4294967167 != 67 {
		goto Q
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hw
R:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if hB&4294967167 != 67 {
		goto S
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hD
T:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hJ
	Fn10157(m, a+3520, a+848, 725136, 5724744)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hL
	Fn9896(m, a+3504, a+832)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if hM&4294967167 != 67 {
		goto U
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hO
V:
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = bs
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4695150289689247744
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4695150152250294272
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = p
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bt
	Fn10143(m, l0, 7, a+2352)
	b = m.M
	goto c
q:
	bM = float64(127448)
	goto n
d:
	be = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = be
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(T)
	U = e + T
	gk = int64(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[4]))))
	jo = *(*float64)(unsafe.Add(b, uint32(U)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gm
	Fn10157(m, a+3520, a+368, 473728, 5723592)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = o
	bf = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bf
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gr
	Fn9876(m, a+3504, a+352, a+336, a+320, a+304)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if gs&4294967167 != 67 {
		goto W
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gu
X:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = 4695149258897096704
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = 0
	Fn10143(m, l0, 3, a+2944)
	b = m.M
	goto c
Y:
	gd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ge
	Fn10157(m, a+5648, a+1632, 747848, 5725752)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ba
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = gf
	if ba&4294967167 != 67 {
		goto Z
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gh
aa:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = 4695153519504654336
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 0
	Fn10143(m, l0, 3, a+1888)
	b = m.M
	goto c
ab:
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a8
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gc
	a9 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a8
	c5 = Fn10130(m, a+1664, a+1648)
	b = m.M
	if c5 != 0 {
		goto Y
	}
	goto b
r:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = 4695153038468317184
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	Fn10143(m, l0, 3, a+1936)
	b = m.M
	goto c
ac:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ga
	Fn9072(m, a+5648, a+1808)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto r
s:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4695152763590410240
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 0
	Fn10143(m, l0, 3, a+1984)
	b = m.M
	goto c
ad:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f8
	Fn9072(m, a+5648, a+1680)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto s
t:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4695152419993026560
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	Fn10143(m, l0, 3, a+2064)
	b = m.M
	goto c
ae:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = f6
	Fn9072(m, a+5648, a+1552)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto t
af:
	fo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fp
	Fn10157(m, a+5648, a+1440, 444352, 5724960)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aH
	cN = Fn10129(m, a+1424, 722592, 9)
	b = m.M
	if cN == 0 {
		goto ag
	}
	fq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fr
	Fn10157(m, a+3552, a+1408, 722640, 5725032)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fs&4294967167 != 67 {
		goto ah
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fu
ai:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4695150976884015104
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2256)
	b = m.M
	goto c
u:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4695150564567154688
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2304)
	b = m.M
	goto c
aj:
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fn
	Fn9072(m, a+5648, a+1456)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto u
e:
	bM = float64(127432)
	goto n
ak:
	if u == 0 {
		goto e
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fl
	cK = Fn10003(m, a+1120)
	b = m.M
	if cK != 0 {
		goto q
	}
	goto e
f:
	bP = float64(127440)
	goto h
al:
	if ad == 0 {
		goto f
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fj
	cJ = Fn10003(m, a+752)
	b = m.M
	if cJ != 0 {
		goto m
	}
	goto f
am:
	e0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e1
	Fn10157(m, a+3568, a+400, 473728, 5723448)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(b, uint32(a)+3576))
	if cC != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	jl = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	cD = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jl))))
	bI = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bI
	bK = bI
ao:
	if base.F64_eq(bK, float64(1)) != 0 {
		goto v
	}
	goto d
w:
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	eM = int64(*(*uint8)(unsafe.Add(b, uint32(P)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = eM
	jk = *(*float64)(unsafe.Add(b, uint32(P)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = jk
	eN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eO
	Fn10157(m, a+3504, a+64, 45304, 5723376)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn9870(m, a+3488, a+48, a+32, a+16)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if eT&4294967167 != 67 {
		goto ap
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eV
aq:
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = aw
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = 4695148984019189760
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4695005978788102144
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = v
	Fn10143(m, l0, 5, a+3104)
	b = m.M
	goto c
ar:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eJ
	Fn9072(m, a+5648, a+80)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto w
C:
	if f != 195 {
		goto as
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	O = ct
at:
	if O != 105 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = as
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eC
	at = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = as
	cv = Fn10130(m, a+1856, a+1840)
	b = m.M
	if cv == 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eE
	Fn10157(m, a+5648, a+1824, 747848, 5725680)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = au
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = eF
	if au&4294967167 != 67 {
		goto ac
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eH
	goto r
H:
	if f != 195 {
		goto au
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	K = co
av:
	if K != 117 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = an
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = eq
	ao = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = an
	cq = Fn10130(m, a+1792, a+1776)
	b = m.M
	if cq == 0 {
		goto b
	}
	ap = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(L)
	N = e + L
	er = int64(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[4]))))
	jj = *(*float64)(unsafe.Add(b, uint32(N)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = et
	Fn10157(m, a+3520, a+1760, 212688, 5725608)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = k
	aq = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aq
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ex
	Fn9876(m, a+3504, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if ey&4294967167 != 67 {
		goto ad
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eA
	goto s
G:
	if f != 195 {
		goto aw
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = ck
ax:
	J = I & 65535
	if J == 105 {
		goto ab
	}
	if J != 110 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ak
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ej
	al = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ak
	cm = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cm == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = el
	Fn10157(m, a+5648, a+1568, 748272, 5725536)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = am
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = em
	if am&4294967167 != 67 {
		goto ae
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eo
	goto t
F:
	if f != 195 {
		goto ay
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = ce
az:
	if H != 105 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ag
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ea
	ah = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ag
	cg = Fn10130(m, a+1536, a+1520)
	b = m.M
	if cg == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ec
	Fn10157(m, a+5648, a+1504, 444352, 5724816)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ai
	ci = Fn10129(m, a+1488, 726216, 11)
	b = m.M
	if ci == 0 {
		goto af
	}
	ed = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ee
	Fn10157(m, a+3552, a+1472, 142880, 5724888)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if ef&4294967167 != 67 {
		goto aj
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eh
	goto u
B:
	if f != 195 {
		goto aA
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = ca
aB:
	if G != 116 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ae
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d5
	af = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ae
	cc = Fn10130(m, a+1168, a+1152)
	b = m.M
	if cc == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d7
	Fn10157(m, a+5648, a+1136, 723208, 5724240)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = u
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = d8
	if 1 < uint64(u+-1) {
		goto ak
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto e
	}
	goto q
A:
	if f != 195 {
		goto aC
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = b6
aD:
	if F != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ab
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d1
	ac = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ab
	b8 = Fn10130(m, a+800, a+784)
	b = m.M
	if b8 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d3
	Fn10157(m, a+3568, a+768, 723208, 5723664)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if 1 < uint64(ad+-1) {
		goto al
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto f
	}
	goto m
E:
	if f != 195 {
		goto aE
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = b2
aF:
	if E != 105 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = X
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dX
	Y = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = X
	b4 = Fn10130(m, a+432, a+416)
	b = m.M
	if b4 != 0 {
		goto am
	}
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = Z
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dZ
	aa = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Z
	b5 = Fn10130(m, a+160, a+144)
	b = m.M
	if b5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695153313346224128
	goto c
D:
	if f != 195 {
		goto aG
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = bY
aH:
	if D != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = V
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dQ
	W = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	b0 = Fn10130(m, a+128, a+112)
	b = m.M
	if b0 == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dS
	Fn10157(m, a+3568, a+96, 232304, 5723304)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if dT&4294967167 != 67 {
		goto ar
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dV
	goto w
aG:
	bZ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = bZ
	goto aH
aE:
	b3 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = b3
	goto aF
aC:
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = b7
	goto aD
aA:
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = cb
	goto aB
ay:
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cf
	goto az
aw:
	cl = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cl
	goto ax
au:
	cp = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	K = cp
	goto av
as:
	cu = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	O = cu
	goto at
ap:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a))) = eX
	Fn9072(m, a+5648, a)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aq
v:
	ay = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = base.F64_convert_i32_u(Q)
	R = e + Q
	e4 = int64(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[6]))))
	jm = *(*float64)(unsafe.Add(b, uint32(R)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e6
	Fn10157(m, a+3488, a+272, 473728, 5723520)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = az
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = az
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e8
	Fn9878(m, a+3472, a+256, a+240)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fc
	Fn9870(m, a+3456, a+224, a+208, a+192)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if fd&4294967167 != 67 {
		goto aI
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ff
aJ:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = 4695148984019189760
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 0
	Fn10143(m, l0, 3, a+3024)
	b = m.M
	goto c
aK:
	if base.I32_wrap_i64(ax) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bJ) != 1 {
		goto d
	}
	goto v
an:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e3
	Fn9872(m, a+3552, a+384)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if ax != 1 {
		goto aK
	}
	bK = bJ
	goto ao
aI:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fh
	Fn9072(m, a+5648, a+176)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aJ
ag:
	fx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fy
	Fn10157(m, a+5648, a+1376, 444352, 5725104)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aM
	cR = Fn10129(m, a+1360, 206696, 8)
	b = m.M
	if cR == 0 {
		goto aL
	}
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fA
	Fn10157(m, a+3552, a+1344, 206696, 5725176)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fB&4294967167 != 67 {
		goto aM
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fD
aN:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4695151389200875520
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2208)
	b = m.M
	goto c
ah:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fw
	Fn9072(m, a+5648, a+1392)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ai
aL:
	fG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fH
	Fn10157(m, a+5648, a+1312, 444352, 5725248)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aR
	cV = Fn10129(m, a+1296, 244120, 5)
	b = m.M
	if cV == 0 {
		goto aO
	}
	fI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fJ
	Fn10157(m, a+3552, a+1280, 137896, 5725320)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fK&4294967167 != 67 {
		goto aP
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fM
aQ:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4695151801517735936
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 0
	Fn10143(m, l0, 3, a+2160)
	b = m.M
	goto c
aM:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fF
	Fn9072(m, a+5648, a+1328)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	S = e + l1
	fP = int64(*(*uint8)(unsafe.Add(b, uint32(S)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = fP
	jn = *(*float64)(unsafe.Add(b, uint32(S)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = jn
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fR
	Fn10157(m, a+3536, a+1248, 444352, 5725392)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fV
	Fn9878(m, a+5648, a+1232, a+1216)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if w == 0 {
		goto x
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if w != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto x
	}
aR:
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = bL
aS:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if f0&4294967167 != 67 {
		goto aT
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f2
aU:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4695152282554073088
	Fn10143(m, l0, 3, a+2112)
	b = m.M
	goto c
aP:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fO
	Fn9072(m, a+5648, a+1264)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aQ
x:
	fW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fX
	Fn10157(m, a+3504, a+1200, 444352, 5725464)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = fZ
	goto aS
aT:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f4
	Fn9072(m, a+5648, a+1184)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aU
Z:
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gj
	Fn9072(m, a+5648, a+1616)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aa
W:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gw
	Fn9072(m, a+5648, a+288)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto X
o:
	gC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gD
	Fn10157(m, a+5648, a+1056, 747848, 5724384)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bo
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = gE
	if bo&4294967167 != 67 {
		goto aV
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gG
aW:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gM
	Fn10157(m, a+3536, a+1024, 760432, 5724456)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if gN&4294967167 != 67 {
		goto aX
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gP
aY:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if gU&4294967167 != 67 {
		goto aZ
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gW
a0:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g2
	Fn10157(m, a+3488, a+976, 725136, 5724528)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g4
	Fn9896(m, a+3472, a+960)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if g5&4294967167 != 67 {
		goto a1
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = g7
a2:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hd
	Fn10157(m, a+3440, a+928, 760424, 5724600)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	if he&4294967167 != 67 {
		goto a3
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hg
a4:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4695150289689247744
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = g
	x = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = x
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = x
	jp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = g
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hr
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hn
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = x
	Fn10143(m, l0, 11, a+2464)
	b = m.M
	goto c
P:
	if bn == 0 {
		goto p
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gB
	dd = Fn10003(m, a+1072)
	b = m.M
	if dd == 0 {
		goto p
	}
	goto o
aV:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gI
	Fn9072(m, a+5648, a+1040)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aW
aX:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gR
	Fn9072(m, a+5648, a+1008)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aY
aZ:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gY
	Fn9072(m, a+5648, a+992)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a0
a1:
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g9
	Fn9072(m, a+5648, a+944)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a2
a3:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hi
	Fn9072(m, a+5648, a+912)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a4
Q:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hy
	Fn9072(m, a+5648, a+880)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto R
S:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hF
	Fn9072(m, a+5648, a+864)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto T
U:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hQ
	Fn9072(m, a+5648, a+816)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto V
i:
	h0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = h1
	Fn10157(m, a+5648, a+688, 747848, 5723808)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = i
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = h2
	if i == 0 {
		goto a5
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if i != 7 {
		q = i
		A = z
		goto y
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		q = i
		A = z
		goto y
	}
a5:
	q = 195
	A = float64(803592)
y:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = q
	if q&4294967167 != 67 {
		goto a6
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = h4
a7:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ia
	Fn10157(m, a+3520, a+656, 760432, 5723880)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if ib&4294967167 != 67 {
		goto a8
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = id
a9:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if ij&4294967167 != 67 {
		goto ba
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = il
bb:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ir
	Fn10157(m, a+3472, a+608, 724936, 5723952)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = it
	Fn9896(m, a+3456, a+592)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if iu&4294967167 != 67 {
		goto bc
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iw
bd:
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iC
	Fn10157(m, a+5648, a+560, 760424, 5724024)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if r == 0 {
		goto be
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if r != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto z
	}
be:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4695007009580253184
bf:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = iE
bg:
	by = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bz
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4695149739933433856
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = h
	y = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = y
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = y
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = h
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bA
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iO
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bA
	Fn10143(m, l0, 11, a+2752)
	b = m.M
	goto c
I:
	if bx == 0 {
		goto j
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hZ
	dw = Fn10003(m, a+704)
	b = m.M
	if dw == 0 {
		goto j
	}
	goto i
a6:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h6
	Fn9072(m, a+5648, a+672)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto a7
a8:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ig
	Fn9072(m, a+5648, a+640)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto a9
ba:
	im = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = in
	Fn9072(m, a+5648, a+624)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bb
bc:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iy
	Fn9072(m, a+5648, a+576)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bd
bh:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iG
	Fn9072(m, a+2928, a+544)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bg
z:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = r
	if r&4294967167 != 67 {
		goto bh
	}
	goto bf
K:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = iV
	Fn9072(m, a+5648, a+512)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto L
M:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i2
	Fn9072(m, a+5648, a+496)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto N
O:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jd
	Fn9072(m, a+5648, a+448)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bI, a, bJ, bK, bL, f, e, d, bM, bN, bO, C, bP, bQ, bR, bS int32
	var D, bT, bU, bV, bW, E, bX, bY, bZ, b0, F, b1, b2, b3, b4, G int32
	var b5, b6, b7, b8, b9, ca, H, I, cb, cc, cd, ce, J, cf, K, L int32
	var cg, ch, ci, cj, N, ck, cl, cm, O, cn, co, cp, cq, cr, cs, ct int32
	var P, Q, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, R, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var S, T, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var c, dC, dD, U, dE, dF, V, dG, dH, dI, dJ, dK, W, dL, dM, X int64
	var Y, dN, dO, Z, aa, dP, dQ, ab, dR, dS, ac, ad, dT, dU, ae, dV int64
	var dW, s, dX, af, dY, dZ, ag, d0, d1, ah, ai, d2, d3, d4, d5, d6 int64
	var aj, d7, d8, ak, d9, ea, al, eb, ec, ed, am, ee, ef, an, ao, eg int64
	var eh, ei, k, ap, aq, ej, ek, el, em, en, eo, ep, ar, eq, er, as int64
	var es, et, at, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, l, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, au, av, aw, eN, eO, eP, eQ, eR, eS int64
	var ax, ay, eT, eU, eV, az, aA, eW, eX, n, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, aB, aC, e7, e8, e9, fa, fb, fc, aD, aE, fd, fe, aF int64
	var aG, ff, fg, fh, fi, fj, fk, fl, aH, aI, fm, fn, aJ, aK, fo, fp int64
	var fq, fr, fs, ft, fu, aL, aM, fv, fw, aN, aO, fx, fy, fz, fA, fB int64
	var fC, fD, aP, aQ, fE, fF, fG, fH, fI, fJ, fK, t, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, aR, aS, fU, fV, aT, aU, fW, fX, aV, aW, fY int64
	var fZ, aX, aY, aZ, f0, f1, a0, f2, f3, a1, f4, f5, f6, f7, f8, a2 int64
	var a3, a4, f9, ga, gb, o, a5, a6, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, a7, a8, a9, gl, gm, gn, ba, bb, bc, gp, gq, gr, gs, bd, gt int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, g, u, ha, hb, hc, hd int64
	var he, be, hf, hg, hh, hi, bf, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bg, bh int64
	var hG, hH, v, hI, hJ, bi, bj, hK, hL, hM, bk, bl, bm, hN, hO, hP int64
	var hQ, h, hR, p, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, q, is, it, iu, iv, bn, bo, iw, ix int64
	var i, w, iy, iz, iA, iB, bp, iC, iD, iE, iF, j, iG, r, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, bq, br, i3, i4, x, i5, i6, bs int64
	var i7, bt, bu, bv, bw, i8, i9, ja, bx, by, bz, jb, jc, bA, jd, bB float64
	var bC, bD, je, bE, bF, bG, y, z, bH, A, B float64
	bI = m.G0
	a = bI - 5664
	m.G0 = a
	if 33030144 <= uint32(a+3600) {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bJ-(a+3600)) < 131073 {
		goto g
	}
	Fn8678(m, a+3600)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	dC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = dD
	Fn10157(m, a+3584, a+1872, 125304, 5765424)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3592))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	i7 = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	d = e + base.I32_trunc_sat_f64_u(i7)
	bM = *(*int32)(unsafe.Add(b, uint32(d)))
	switch bM + -7 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 10:
		goto H
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695384210788057088
c:
	m.G0 = a + 5664
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bE
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bj
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hM
	Fn10157(m, a+5648, a+736, 747848, 5765928)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bk
	Fn3341(m, a+3408, l1, a+720)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if 1 < uint64(bm+-1) {
		goto I
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto i
	}
j:
	iE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iF
	Fn10157(m, a+5648, a+528, 747848, 5766288)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = j
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iG
	if j == 0 {
		goto J
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if j != 7 {
		r = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		r = j
		B = A
		goto k
	}
J:
	r = 67
	B = float64(830232)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = r
	if r&4294967167 != 67 {
		goto K
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iI
L:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if iN&4294967167 != 67 {
		goto M
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iP
N:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = iV
	Fn10157(m, a+3504, a+480, 724936, 5766360)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = iX
	Fn9896(m, a+3488, a+464)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if iY&4294967167 != 67 {
		goto O
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = i0
l:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4695378507071488000
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = i4
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4676634170280116224
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = x
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bs
	Fn10143(m, l0, 7, a+2640)
	b = m.M
	goto c
m:
	bE = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bB
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = a9
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gn
	Fn10157(m, a+5648, a+1104, 747848, 5766504)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ba
	Fn3341(m, a+3360, l1, a+1088)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	if 1 < uint64(bc+-1) {
		goto P
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto o
	}
p:
	hh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hi
	Fn10157(m, a+5648, a+896, 747848, 5766864)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bf
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = hj
	if bf&4294967167 != 67 {
		goto Q
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hl
R:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if hq&4294967167 != 67 {
		goto S
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hs
T:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hy
	Fn10157(m, a+3520, a+848, 725136, 5766936)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hA
	Fn9896(m, a+3504, a+832)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if hB&4294967167 != 67 {
		goto U
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hD
V:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4695379056827301888
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = hH
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4676634170280116224
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = v
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bi
	Fn10143(m, l0, 7, a+2352)
	b = m.M
	goto c
q:
	bB = float64(127448)
	goto n
d:
	a4 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = a4
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(S)
	T = e + S
	f9 = int64(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[4]))))
	jd = *(*float64)(unsafe.Add(b, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = jd
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gb
	Fn10157(m, a+3520, a+368, 473728, 5765784)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = o
	a5 = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gf
	Fn9876(m, a+3504, a+352, a+336, a+320, a+304)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if gg&4294967167 != 67 {
		goto W
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gi
X:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = 4695377544998813696
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = 0
	Fn10143(m, l0, 3, a+2944)
	b = m.M
	goto c
Y:
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f3
	Fn10157(m, a+5648, a+1632, 747848, 5767944)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = a1
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = f4
	if a1&4294967167 != 67 {
		goto Z
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f6
aa:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = 4695384623104917504
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 0
	Fn10143(m, l0, 3, a+1888)
	b = m.M
	goto c
ab:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = f1
	a0 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aZ
	cU = Fn10130(m, a+1664, a+1648)
	b = m.M
	if cU != 0 {
		goto Y
	}
	goto b
r:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = 4695383729751719936
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	Fn10143(m, l0, 3, a+1936)
	b = m.M
	goto c
ac:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fZ
	Fn9072(m, a+5648, a+1808)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto r
s:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4695383179995906048
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 0
	Fn10143(m, l0, 3, a+1984)
	b = m.M
	goto c
ad:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fX
	Fn9072(m, a+5648, a+1680)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto s
t:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4695382492801138688
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	Fn10143(m, l0, 3, a+2064)
	b = m.M
	goto c
ae:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fV
	Fn9072(m, a+5648, a+1552)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto t
af:
	fd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fe
	Fn10157(m, a+5648, a+1440, 444352, 5767152)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aF
	cC = Fn10129(m, a+1424, 722592, 9)
	b = m.M
	if cC == 0 {
		goto ag
	}
	ff = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fg
	Fn10157(m, a+3552, a+1408, 722640, 5767224)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fh&4294967167 != 67 {
		goto ah
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fj
ai:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4695380156338929664
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2256)
	b = m.M
	goto c
u:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4695379400424685568
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2304)
	b = m.M
	goto c
aj:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fc
	Fn9072(m, a+5648, a+1456)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto u
e:
	bB = float64(127432)
	goto n
ak:
	if s == 0 {
		goto e
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fa
	cz = Fn10003(m, a+1120)
	b = m.M
	if cz != 0 {
		goto q
	}
	goto e
f:
	bE = float64(127440)
	goto h
al:
	if ac == 0 {
		goto f
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = e8
	cy = Fn10003(m, a+752)
	b = m.M
	if cy != 0 {
		goto m
	}
	goto f
am:
	eP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eQ
	Fn10157(m, a+3568, a+400, 473728, 5765640)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(b, uint32(a)+3576))
	if cr != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	ja = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	cs = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ja))))
	bx = base.F64_convert_i32_u(cs)
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bx
	bz = bx
ao:
	if base.F64_eq(bz, float64(1)) != 0 {
		goto v
	}
	goto d
w:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(l1)
	O = e + l1
	eB = int64(*(*uint8)(unsafe.Add(b, uint32(O)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = eB
	i9 = *(*float64)(unsafe.Add(b, uint32(O)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = i9
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eD
	Fn10157(m, a+3504, a+64, 45304, 5765568)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eH
	Fn9870(m, a+3488, a+48, a+32, a+16)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if eI&4294967167 != 67 {
		goto ap
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eK
aq:
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = av
	aw = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = 4695376651645616128
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4695377270120906752
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 195
	Fn10143(m, l0, 5, a+3104)
	b = m.M
	goto c
ar:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ey
	Fn9072(m, a+5648, a+80)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto w
C:
	if f != 195 {
		goto as
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	N = ci
at:
	if N != 105 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ar
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = er
	as = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ar
	ck = Fn10130(m, a+1856, a+1840)
	b = m.M
	if ck == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = et
	Fn10157(m, a+5648, a+1824, 747848, 5767872)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = at
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = eu
	if at&4294967167 != 67 {
		goto ac
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ew
	goto r
H:
	if f != 195 {
		goto au
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	J = cd
av:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = am
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ef
	an = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = am
	cf = Fn10130(m, a+1792, a+1776)
	b = m.M
	if cf == 0 {
		goto b
	}
	ao = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(K)
	L = e + K
	eg = int64(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[4]))))
	i8 = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = i8
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ei
	Fn10157(m, a+3520, a+1760, 212688, 5767800)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = k
	ap = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ap
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = em
	Fn9876(m, a+3504, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if en&4294967167 != 67 {
		goto ad
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ep
	goto s
G:
	if f != 195 {
		goto aw
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = b9
ax:
	I = H & 65535
	if I == 105 {
		goto ab
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aj
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d8
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aj
	cb = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cb == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ea
	Fn10157(m, a+5648, a+1568, 748272, 5767728)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = al
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = eb
	if al&4294967167 != 67 {
		goto ae
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ed
	goto t
F:
	if f != 195 {
		goto ay
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = b3
az:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = af
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dZ
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = af
	b5 = Fn10130(m, a+1536, a+1520)
	b = m.M
	if b5 == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d1
	Fn10157(m, a+5648, a+1504, 444352, 5767008)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ah
	b7 = Fn10129(m, a+1488, 726216, 11)
	b = m.M
	if b7 == 0 {
		goto af
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d3
	Fn10157(m, a+3552, a+1472, 142880, 5767080)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if d4&4294967167 != 67 {
		goto aj
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = d6
	goto u
B:
	if f != 195 {
		goto aA
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = bZ
aB:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ad
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dU
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ad
	b1 = Fn10130(m, a+1168, a+1152)
	b = m.M
	if b1 == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dW
	Fn10157(m, a+5648, a+1136, 723208, 5766432)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = s
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = dX
	if 1 < uint64(s+-1) {
		goto ak
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto e
	}
	goto q
A:
	if f != 195 {
		goto aC
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = bV
aD:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aa
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dQ
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aa
	bX = Fn10130(m, a+800, a+784)
	b = m.M
	if bX == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dS
	Fn10157(m, a+3568, a+768, 723208, 5765856)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if 1 < uint64(ac+-1) {
		goto al
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
	goto m
E:
	if f != 195 {
		goto aE
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = bR
aF:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = W
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dM
	X = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = W
	bT = Fn10130(m, a+432, a+416)
	b = m.M
	if bT != 0 {
		goto am
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = Y
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dO
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	bU = Fn10130(m, a+160, a+144)
	b = m.M
	if bU == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695384210788057088
	goto c
D:
	if f != 195 {
		goto aG
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = bN
aH:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = U
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dF
	V = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = U
	bP = Fn10130(m, a+128, a+112)
	b = m.M
	if bP == 0 {
		goto b
	}
	dG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dH
	Fn10157(m, a+3568, a+96, 232304, 5765496)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if dI&4294967167 != 67 {
		goto ar
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = dK
	goto w
aG:
	bO = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = bO
	goto aH
aE:
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = bS
	goto aF
aC:
	bW = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = bW
	goto aD
aA:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = b0
	goto aB
ay:
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = b4
	goto az
aw:
	ca = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = ca
	goto ax
au:
	ce = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	J = ce
	goto av
as:
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	N = cj
	goto at
ap:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a))) = eM
	Fn9072(m, a+5648, a)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aq
v:
	ay = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = base.F64_convert_i32_u(P)
	Q = e + P
	eT = int64(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[6]))))
	jb = *(*float64)(unsafe.Add(b, uint32(Q)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eV
	Fn10157(m, a+3488, a+272, 473728, 5765712)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = az
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = az
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eX
	Fn9878(m, a+3472, a+256, a+240)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e1
	Fn9870(m, a+3456, a+224, a+208, a+192)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if e2&4294967167 != 67 {
		goto aI
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = e4
aJ:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = 4695376651645616128
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 0
	Fn10143(m, l0, 3, a+3024)
	b = m.M
	goto c
aK:
	if base.I32_wrap_i64(ax) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(by) != 1 {
		goto d
	}
	goto v
an:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eS
	Fn9872(m, a+3552, a+384)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if ax != 1 {
		goto aK
	}
	bz = by
	goto ao
aI:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e6
	Fn9072(m, a+5648, a+176)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aJ
ag:
	fm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fn
	Fn10157(m, a+5648, a+1376, 444352, 5767296)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aJ
	cG = Fn10129(m, a+1360, 206696, 8)
	b = m.M
	if cG == 0 {
		goto aL
	}
	fo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fp
	Fn10157(m, a+3552, a+1344, 206696, 5767368)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fq&4294967167 != 67 {
		goto aM
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fs
aN:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4695380912253173760
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2208)
	b = m.M
	goto c
ah:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fl
	Fn9072(m, a+5648, a+1392)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ai
aL:
	fv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fw
	Fn10157(m, a+5648, a+1312, 444352, 5767440)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aN
	cK = Fn10129(m, a+1296, 244120, 5)
	b = m.M
	if cK == 0 {
		goto aO
	}
	fx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fy
	Fn10157(m, a+3552, a+1280, 137896, 5767512)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if fz&4294967167 != 67 {
		goto aP
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fB
aQ:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4695381530728464384
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 0
	Fn10143(m, l0, 3, a+2160)
	b = m.M
	goto c
aM:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fu
	Fn9072(m, a+5648, a+1328)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(l1)
	R = e + l1
	fE = int64(*(*uint8)(unsafe.Add(b, uint32(R)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = fE
	jc = *(*float64)(unsafe.Add(b, uint32(R)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = jc
	fF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fG
	Fn10157(m, a+3536, a+1248, 444352, 5767584)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fK
	Fn9878(m, a+5648, a+1232, a+1216)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if t == 0 {
		goto x
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if t != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto x
	}
aR:
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = bA
aS:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if fP&4294967167 != 67 {
		goto aT
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fR
aU:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4695382217923231744
	Fn10143(m, l0, 3, a+2112)
	b = m.M
	goto c
aP:
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fD
	Fn9072(m, a+5648, a+1264)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aQ
x:
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fM
	Fn10157(m, a+3504, a+1200, 444352, 5767656)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = fO
	goto aS
aT:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fT
	Fn9072(m, a+5648, a+1184)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aU
Z:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = f8
	Fn9072(m, a+5648, a+1616)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aa
W:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gk
	Fn9072(m, a+5648, a+288)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto X
o:
	gr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gs
	Fn10157(m, a+5648, a+1056, 747848, 5766576)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = bd
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = gt
	if bd&4294967167 != 67 {
		goto aV
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gv
aW:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gB
	Fn10157(m, a+3536, a+1024, 760432, 5766648)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if gC&4294967167 != 67 {
		goto aX
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gE
aY:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if gJ&4294967167 != 67 {
		goto aZ
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gL
a0:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gR
	Fn10157(m, a+3488, a+976, 725136, 5766720)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gT
	Fn9896(m, a+3472, a+960)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if gU&4294967167 != 67 {
		goto a1
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gW
a2:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = g2
	Fn10157(m, a+3440, a+928, 760424, 5766792)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	if g3&4294967167 != 67 {
		goto a3
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = g5
a4:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4695379056827301888
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = g9
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = g
	u = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = u
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = u
	je = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = g
	be = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = be
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hc
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = je
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = u
	Fn10143(m, l0, 11, a+2464)
	b = m.M
	goto c
P:
	if bc == 0 {
		goto p
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gq
	c2 = Fn10003(m, a+1072)
	b = m.M
	if c2 == 0 {
		goto p
	}
	goto o
aV:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gx
	Fn9072(m, a+5648, a+1040)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aW
aX:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gG
	Fn9072(m, a+5648, a+1008)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aY
aZ:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gN
	Fn9072(m, a+5648, a+992)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto a0
a1:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gY
	Fn9072(m, a+5648, a+944)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto a2
a3:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g7
	Fn9072(m, a+5648, a+912)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto a4
Q:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hn
	Fn9072(m, a+5648, a+880)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto R
S:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hu
	Fn9072(m, a+5648, a+864)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto T
U:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hF
	Fn9072(m, a+5648, a+816)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto V
i:
	hP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hQ
	Fn10157(m, a+5648, a+688, 747848, 5766000)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = h
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = hR
	if h == 0 {
		goto a5
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if h != 7 {
		p = h
		z = y
		goto y
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		p = h
		z = y
		goto y
	}
a5:
	p = 67
	z = float64(830232)
y:
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = p
	if p&4294967167 != 67 {
		goto a6
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hT
a7:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hZ
	Fn10157(m, a+3520, a+656, 760432, 5766072)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if h0&4294967167 != 67 {
		goto a8
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = h2
a9:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if h7&4294967167 != 67 {
		goto ba
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = h9
bb:
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ig
	Fn10157(m, a+3472, a+608, 724936, 5766144)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ii
	Fn9896(m, a+3456, a+592)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if ij&4294967167 != 67 {
		goto bc
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = il
bd:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ir
	Fn10157(m, a+5648, a+560, 760424, 5766216)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if q == 0 {
		goto be
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if q != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto z
	}
be:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4695369504820035584
bf:
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = it
bg:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4695378507071488000
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ix
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = i
	w = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = w
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = w
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = i
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bp
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iD
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bp
	Fn10143(m, l0, 11, a+2752)
	b = m.M
	goto c
I:
	if bm == 0 {
		goto j
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hO
	dl = Fn10003(m, a+704)
	b = m.M
	if dl == 0 {
		goto j
	}
	goto i
a6:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = hV
	Fn9072(m, a+5648, a+672)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a7
a8:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = h4
	Fn9072(m, a+5648, a+640)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a9
ba:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ib
	Fn9072(m, a+5648, a+624)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bb
bc:
	im = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = in
	Fn9072(m, a+5648, a+576)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bd
bh:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iv
	Fn9072(m, a+2928, a+544)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bg
z:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = q
	if q&4294967167 != 67 {
		goto bh
	}
	goto bf
K:
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = iK
	Fn9072(m, a+5648, a+512)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto L
M:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = iR
	Fn9072(m, a+5648, a+496)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto N
O:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = i2
	Fn9072(m, a+5648, a+448)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bT, b, bU, bV, bW, f, e, d, bX, bY, bZ, z, b0, b1, b2, b3 int32
	var A, b4, b5, b6, b7, B, b8, b9, ca, cb, C, cc, cd, ce, cf, D int32
	var cg, ch, ci, cj, ck, cl, E, F, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, cu, H, cv, cw, cx, I, cy, cz, cA, cB, cC, cD, cE, J, K int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, L, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var N, O, da, db, dc, P, Q, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var c, dO, dP, R, dQ, dR, S, dS, dT, dU, dV, dW, T, dX, dY, U int64
	var V, dZ, d0, W, X, d1, d2, Y, d3, d4, Z, aa, d5, d6, ab, d7 int64
	var d8, q, d9, ac, ea, eb, ad, ec, ed, ae, af, ee, ef, eg, eh, ei int64
	var ag, ej, ek, ah, el, em, ai, en, eo, ep, aj, eq, er, ak, es, et int64
	var al, eu, am, ev, ew, an, ex, ey, ao, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, i, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, ap, aq, ar int64
	var eS, eT, eU, eV, eW, eX, as, eY, eZ, e0, at, au, e1, e2, j, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, av int64
	var aw, ax, fj, fk, ay, az, fl, fm, fn, fo, fp, fq, fr, aA, aB, aC int64
	var fs, ft, aD, aE, fu, fv, fw, fx, fy, fz, fA, aF, aG, aH, fB, fC int64
	var aI, aJ, fD, fE, fF, fG, fH, fI, fJ, aK, aL, aM, fK, fL, fM, fN int64
	var fO, fP, fQ, r, fR, fS, fT, fU, fV, fW, fX, fY, fZ, aN, aO, f0 int64
	var f1, aP, aQ, aR, f2, f3, aS, f4, f5, f6, f7, f8, f9, ga, aT, aU int64
	var aV, gb, gc, aW, gd, ge, aX, gf, gg, gh, gi, gj, aY, aZ, s, gk int64
	var a0, gl, gm, gn, k, a1, a2, gp, gq, gr, gs, a3, gt, gu, gv, gw int64
	var a4, a5, gx, gy, a6, a7, gz, gA, gB, l, a8, a9, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, ba, bb, bc, bd, gL, gM, gN, be, bf, bg, gO int64
	var gP, gQ, gR, bh, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, hl, hm, hn, bi, bj, bk, ho, hp, t, bl, hq, hr, hs, ht, hu int64
	var hv, bm, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, bn, bo, bp, hT, hU, bq, hV int64
	var hW, br, hX, hY, hZ, bs, bt, bu, h0, h1, h2, h3, g, h4, n, h5 int64
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, o, iw, ix, iy, iz, bv, bw int64
	var bx, iA, iB, u, by, iC, iD, iE, iF, iG, iH, h, iI, p, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, bz, bA, bB, i5, i6, bC, i7, i8 int64
	var i9, bD, bE, bF, bG, ja, jb, jc, bH, bI, bJ, jd, je, jf, bK, jg float64
	var bL, jh, ji, jj, bM, bN, bO, bP, bQ, bR, v, w, bS, x, y float64
	bT = m.G0
	b = bT - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bU-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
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
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dP
	Fn10157(m, b+3552, b+1872, 125304, 5751672)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i9)
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bX + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695296249857835008
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = br
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hZ
	Fn10157(m, b+5616, b+704, 747848, 5752176)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn3556(m, b+3392, l1, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto i
	}
j:
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iH
	Fn10157(m, b+5616, b+528, 747848, 5752464)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iI
	if h == 0 {
		goto M
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		p = h
		y = x
		goto k
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = h
		y = x
		goto k
	}
M:
	p = 67
	y = float64(819968)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto N
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iK
O:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iP&4294967167 != 67 {
		goto P
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iR
Q:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iX
	Fn10157(m, b+3472, b+480, 724936, 5752536)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iZ
	Fn9896(m, b+3456, b+464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i0&4294967167 != 67 {
		goto R
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i2
l:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bA
	bB = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695290065104928768
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i6
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695290889738649600
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bP = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bM
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bd
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gN
	Fn10157(m, b+5616, b+1040, 747848, 5752680)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = be
	Fn3556(m, b+3344, l1, b+1024)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bg+-1) {
		goto S
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto o
	}
p:
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hv
	Fn10157(m, b+5616, b+864, 747848, 5752968)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bm
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hw
	if bm&4294967167 != 67 {
		goto T
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hy
U:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hD&4294967167 != 67 {
		goto V
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hF
W:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hL
	Fn10157(m, b+3488, b+816, 725136, 5753040)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hN
	Fn9896(m, b+3472, b+800)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hO&4294967167 != 67 {
		goto X
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hQ
Y:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bo
	bp = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695291302055510016
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hU
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695290889738649600
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bM = float64(127448)
	goto n
d:
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(P)
	Q = e + P
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	jj = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gB
	Fn10157(m, b+3488, b+368, 473728, 5752032)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	a8 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gF
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gG&4294967167 != 67 {
		goto Z
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gI
aa:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bb
	bc = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695289171751731200
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4695289858946498560
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gk
	a0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(N)
	O = e + N
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gl
	jh = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jh
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	Fn10157(m, b+3424, b+1696, 212688, 5753976)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	a1 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a1
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gs
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ji
	if a3&4294967167 != 67 {
		goto ab
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gu
ac:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695295356504637440
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	s = 67
	bL = float64(820560)
	goto r
ad:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ge
	Fn10157(m, b+5616, b+1568, 747848, 5754120)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aX
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gf
	if aX&4294967167 != 67 {
		goto ae
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gh
af:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695296524735741952
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aV
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gc
	aW = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aV
	c7 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c7 != 0 {
		goto ad
	}
	goto b
t:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695295906260451328
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ga
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4607182418800017408
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aS
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f4 != aS {
		goto ai
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jg, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f3
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto u
w:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aQ
	aR = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695294600590393344
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695294875468300288
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f1
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto w
al:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fk
	Fn10157(m, b+5616, b+1376, 444352, 5753256)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	cN = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cN == 0 {
		goto am
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fm
	Fn10157(m, b+3520, b+1344, 722640, 5753328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fn&4294967167 != 67 {
		goto an
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fp
ao:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aB
	aC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695291989250277376
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695292676445044736
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aw
	ax = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695291989250277376
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695292264128184320
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fi
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
e:
	bM = float64(127432)
	goto n
aq:
	if q == 0 {
		goto e
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	cK = Fn10003(m, b+1056)
	a = m.M
	if cK != 0 {
		goto q
	}
	goto e
f:
	bP = float64(127440)
	goto h
ar:
	if Z == 0 {
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fe
	cJ = Fn10003(m, b+720)
	a = m.M
	if cJ != 0 {
		goto m
	}
	goto f
as:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn10157(m, b+3536, b+400, 473728, 5751888)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cC != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cD = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jc))))
	bH = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bH
	bJ = bH
au:
	if base.F64_eq(bJ, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eF
	I = e + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(I)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eG
	jb = *(*float64)(unsafe.Add(a, uint32(I)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jb
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	Fn10157(m, b+3472, b+64, 45304, 5751816)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eN&4294967167 != 67 {
		goto av
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eP
aw:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aq
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695288209679056896
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695288896873824256
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	Fn9072(m, b+5616, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ct
az:
	if H != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = am
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	an = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = am
	cv = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cv == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ey
	Fn10157(m, b+5616, b+1824, 747848, 5754048)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ez
	if ao&4294967167 != 67 {
		goto ah
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eB
	goto t
K:
	if f != 195 {
		goto aA
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = co
aB:
	if G != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aj
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = er
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	cq = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cq == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = et
	Fn10157(m, b+5616, b+1760, 212688, 5753904)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eu
	if base.I32_wrap_i64(al) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ja))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cs)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = ck
aD:
	F = E & 65535
	if F == 105 {
		goto ag
	}
	if F != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ag
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	cm = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cm == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = em
	Fn10157(m, b+5616, b+1504, 748272, 5753832)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ai
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = en
	if ai&4294967167 != 67 {
		goto ak
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ep
	goto w
I:
	if f != 195 {
		goto aE
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = ce
aF:
	if D != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ac
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eb
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	cg = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cg == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ed
	Fn10157(m, b+5616, b+1440, 444352, 5753112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	ci = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ci == 0 {
		goto al
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	Fn10157(m, b+3520, b+1408, 142880, 5753184)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if eg&4294967167 != 67 {
		goto ap
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ei
	goto x
E:
	if f != 195 {
		goto aG
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = ca
aH:
	if C != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aa
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d6
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	cc = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cc == 0 {
		goto b
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d8
	Fn10157(m, b+5616, b+1072, 723208, 5752608)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = q
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d9
	if 1 < uint64(q+-1) {
		goto aq
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = b6
aJ:
	if B != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = X
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d2
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	b8 = Fn10130(m, b+768, b+752)
	a = m.M
	if b8 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	Fn10157(m, b+3536, b+736, 723208, 5752104)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(Z+-1) {
		goto ar
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = b2
aL:
	if A != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = T
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	U = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	b4 = Fn10130(m, b+432, b+416)
	a = m.M
	if b4 != 0 {
		goto as
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = V
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	W = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	b5 = Fn10130(m, b+160, b+144)
	a = m.M
	if b5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695296249857835008
	goto c
G:
	if f != 195 {
		goto aM
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = bY
aN:
	if z != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = R
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	S = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	b0 = Fn10130(m, b+128, b+112)
	a = m.M
	if b0 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	Fn10157(m, b+3536, b+96, 232304, 5751744)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dU&4294967167 != 67 {
		goto ax
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dW
	goto z
aM:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = bZ
	goto aN
aK:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = b3
	goto aL
aI:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b7
	goto aJ
aG:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = cb
	goto aH
aE:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = cf
	goto aF
aC:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = cl
	goto aD
aA:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cp
	goto aB
ay:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cu
	goto az
av:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	Fn9072(m, b+5616, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(J)
	K = e + J
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[6]))))
	jd = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	Fn10157(m, b+3456, b+272, 473728, 5751960)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e7&4294967167 != 67 {
		goto aO
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e9
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fc
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695288209679056896
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bI) != 1 {
		goto d
	}
	goto y
at:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9872(m, b+3520, b+384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if as != 1 {
		goto aQ
	}
	bJ = bI
	goto au
aO:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	Fn9072(m, b+5616, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aP
am:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ft
	Fn10157(m, b+5616, b+1312, 444352, 5753400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	cR = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cR == 0 {
		goto aR
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fv
	Fn10157(m, b+3520, b+1280, 206696, 5753472)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fw&4294967167 != 67 {
		goto aS
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fy
aT:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aG
	aH = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695291989250277376
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695293157481381888
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fr
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ao
aR:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fC
	Fn10157(m, b+5616, b+1248, 444352, 5753544)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	cV = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cV == 0 {
		goto aU
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	Fn10157(m, b+3520, b+1216, 137896, 5753616)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fF&4294967167 != 67 {
		goto aV
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fH
aW:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aL
	aM = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695293569798242304
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695293844676149248
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	L = e + l1
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fK
	jf = *(*float64)(unsafe.Add(a, uint32(L)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jf
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fM
	Fn10157(m, b+3504, b+1184, 444352, 5753688)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fQ
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if r == 0 {
		goto A
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if r != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bK
aY:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fV&4294967167 != 67 {
		goto aZ
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fX
a0:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695294463151439872
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fJ
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aW
A:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fS
	Fn10157(m, b+3472, b+1136, 444352, 5753760)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fU
	goto aY
aZ:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fZ
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a0
v:
	s = 195
	bL = float64(0)
	goto r
ai:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f8
	c4 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 1 {
		goto s
	}
	goto v
ae:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gj
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto af
ab:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gw
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ac
Z:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	Fn9072(m, b+5616, b+288)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aa
o:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gR
	Fn10157(m, b+5616, b+992, 747848, 5752752)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gS
	if bh&4294967167 != 67 {
		goto a1
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gU
a2:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gZ&4294967167 != 67 {
		goto a3
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g1
a4:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g7
	Fn10157(m, b+3488, b+944, 725136, 5752824)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g9
	Fn9896(m, b+3472, b+928)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if ha&4294967167 != 67 {
		goto a5
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hc
a6:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	Fn10157(m, b+3440, b+896, 760424, 5752896)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hj&4294967167 != 67 {
		goto a7
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hl
a8:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bj
	bk = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695291302055510016
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hp
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = t
	bl = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695290889738649600
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bg == 0 {
		goto p
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
	di = Fn10003(m, b+1008)
	a = m.M
	if di == 0 {
		goto p
	}
	goto o
a1:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gW
	Fn9072(m, b+5616, b+976)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a2
a3:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g3
	Fn9072(m, b+5616, b+960)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a4
a5:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = he
	Fn9072(m, b+5616, b+912)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a6
a7:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hn
	Fn9072(m, b+5616, b+880)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a8
T:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hA
	Fn9072(m, b+5616, b+848)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto U
V:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hH
	Fn9072(m, b+5616, b+832)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto W
X:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hS
	Fn9072(m, b+5616, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto Y
i:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h3
	Fn10157(m, b+5616, b+656, 747848, 5752248)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h4
	if g == 0 {
		goto a9
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		w = v
		goto B
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		n = g
		w = v
		goto B
	}
a9:
	n = 67
	w = float64(819968)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h6
bb:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ib&4294967167 != 67 {
		goto bc
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = id
bd:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ik
	Fn10157(m, b+3472, b+608, 724936, 5752320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = im
	Fn9896(m, b+3456, b+592)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if in&4294967167 != 67 {
		goto be
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ip
bf:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iv
	Fn10157(m, b+3424, b+560, 760424, 5752392)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if o == 0 {
		goto bg
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if o != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4695280444378185728
bh:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ix
bi:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	bx = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695290065104928768
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iB
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = u
	by = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = by
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695290889738649600
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h1
	dz = Fn10003(m, b+672)
	a = m.M
	if dz == 0 {
		goto j
	}
	goto i
ba:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h8
	Fn9072(m, b+5616, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bb
bc:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ig
	Fn9072(m, b+5616, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bd
be:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ir
	Fn9072(m, b+5616, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bf
bj:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iz
	Fn9072(m, b+2912, b+544)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	if o&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iM
	Fn9072(m, b+5616, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto O
P:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iT
	Fn9072(m, b+5616, b+496)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto Q
R:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i4
	Fn9072(m, b+5616, b+448)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, b, bO, bP, bQ, f, e, d, bR, bS, bT, A, bU, bV, bW, bX int32
	var B, bY, bZ, b0, b1, C, b2, b3, b4, b5, D, b6, b7, b8, b9, E int32
	var ca, cb, cc, cd, ce, cf, F, G, cg, ch, ci, cj, H, ck, cl, cm int32
	var cn, co, I, cp, cq, cr, J, cs, ct, cu, cv, cw, cx, cy, K, L int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, N, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var O, P, c4, c5, c6, Q, R, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var c, dI, dJ, S, dK, dL, T, dM, dN, dO, dP, dQ, U, dR, dS, V int64
	var W, dT, dU, X, Y, dV, dW, Z, dX, dY, aa, ab, dZ, d0, ac, d1 int64
	var d2, s, d3, ad, d4, d5, ae, d6, d7, af, ag, d8, d9, ea, eb, ec int64
	var ah, ed, ee, ai, ef, eg, aj, eh, ei, ej, ak, ek, el, al, em, en int64
	var am, eo, an, ep, eq, ao, er, es, ap, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, i, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aq, ar, as int64
	var eM, eN, eO, eP, eQ, eR, at, eS, eT, eU, au, av, eV, eW, j, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, aw, e6, e7, e8, e9, fa, fb, fc int64
	var ax, ay, fd, fe, az, aA, ff, fg, fh, fi, fj, fk, fl, aB, aC, aD int64
	var fm, fn, aE, aF, fo, fp, fq, fr, fs, ft, fu, aG, aH, aI, fv, fw int64
	var aJ, aK, fx, fy, fz, fA, fB, fC, fD, aL, aM, fE, fF, fG, fH, fI int64
	var fJ, fK, t, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aN, aO, aP, fU int64
	var fV, aQ, aR, aS, fW, fX, aT, fY, fZ, f0, f1, f2, f3, f4, aU, aV int64
	var aW, f5, f6, aX, f7, f8, aY, f9, ga, gb, gc, gd, aZ, a0, a1, ge int64
	var a2, gf, gg, gh, k, a3, a4, gi, gj, gk, gl, a5, gm, gn, gp, gq int64
	var a6, a7, gr, gs, a8, a9, gt, gu, gv, l, ba, bb, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, bc, bd, be, bf, gF, gG, gH, bg, bh, bi, gI int64
	var gJ, gK, gL, bj, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, hf, hg, hh, bk, bl, n, hi, hj, hk, hl, hm, hn, ho, hp, bm int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, bn, bo, u, hN, hO, hP, hQ, bp, hR int64
	var hS, hT, bq, br, bs, hU, hV, hW, hX, g, hY, o, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, p, iq, ir, is, it, bt, bu, q, iu, iv int64
	var iw, ix, iy, iz, iA, iB, h, iC, r, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, bv int64
	var bw, v, iZ, i0, i1, i2 int64
	var i3, bx, by, bz, bA, i4, i5, i6, bB, bC, bD, i7, i8, i9, bE, ja float64
	var bF, jb, jc, jd, bG, bH, bI, bJ, bK, bL, w, x, bM, y, z float64
	bN = m.G0
	b = bN - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bO-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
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
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dJ
	Fn10157(m, b+3552, b+1872, 125304, 5731512)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i3)
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bR + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695187329487208448
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bJ
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bp
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hT
	Fn10157(m, b+5616, b+704, 747848, 5732016)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	Fn3756(m, b+3392, l1, b+688)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bs+-1) {
		goto L
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto i
	}
j:
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iB
	Fn10157(m, b+5616, b+528, 747848, 5732304)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iC
	if h == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		r = h
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		r = h
		z = y
		goto k
	}
M:
	r = 195
	z = float64(3152)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = r
	if r&4294967167 != 67 {
		goto N
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iE
O:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iJ&4294967167 != 67 {
		goto P
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iL
Q:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iR
	Fn10157(m, b+3472, b+480, 724936, 5732376)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iT
	Fn9896(m, b+3456, b+464)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iU&4294967167 != 67 {
		goto R
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iW
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bw
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695182175526453248
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4687098222441660416
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695182725282267136
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bJ = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bf
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gH
	Fn10157(m, b+5616, b+1040, 747848, 5732520)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bg
	Fn3756(m, b+3344, l1, b+1024)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bi+-1) {
		goto S
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto o
	}
p:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hp
	Fn10157(m, b+5616, b+864, 747848, 5732808)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bm
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hq
	if bm&4294967167 != 67 {
		goto T
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hs
U:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hx&4294967167 != 67 {
		goto V
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hz
W:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hF
	Fn10157(m, b+3488, b+816, 725136, 5732880)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hH
	Fn9896(m, b+3472, b+800)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hI&4294967167 != 67 {
		goto X
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hK
Y:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bo
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695183000160174080
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4687098222441660416
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695182725282267136
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bG = float64(127448)
	goto n
d:
	a9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	jd = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gv
	Fn10157(m, b+3488, b+368, 473728, 5731872)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = l
	ba = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gz
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gA&4294967167 != 67 {
		goto Z
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gC
aa:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695181900648546304
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bF
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a1
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ge
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(O)
	P = e + O
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gf
	jb = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jb
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gh
	Fn10157(m, b+3424, b+1696, 212688, 5733816)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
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
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gl
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jc
	if a5&4294967167 != 67 {
		goto ab
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gn
ac:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695185474061336576
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gs
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bF = float64(474904)
	goto r
ad:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f8
	Fn10157(m, b+5616, b+1568, 747848, 5733960)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aY
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = f9
	if aY&4294967167 != 67 {
		goto ae
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gb
af:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695186779731394560
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aW
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f6
	aX = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aW
	c1 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c1 != 0 {
		goto ad
	}
	goto b
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695185886378196992
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f4
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4607182418800017408
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aT
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fY != aT {
		goto ai
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(ja, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fX
	Fn9872(m, b+3520, b+1744)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aR
	aS = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695184855586045952
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695185130463952896
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fV
	Fn9072(m, b+5616, b+1488)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto w
al:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fe
	Fn10157(m, b+5616, b+1376, 444352, 5733096)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cH = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cH == 0 {
		goto am
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fg
	Fn10157(m, b+3520, b+1344, 722640, 5733168)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fh&4294967167 != 67 {
		goto an
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fj
ao:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695183206318604288
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695183756074418176
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695183206318604288
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695183412477034496
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fc
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto x
e:
	bG = float64(127432)
	goto n
aq:
	if s == 0 {
		goto e
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fa
	cE = Fn10003(m, b+1056)
	a = m.M
	if cE != 0 {
		goto q
	}
	goto e
f:
	bJ = float64(127440)
	goto h
ar:
	if aa == 0 {
		goto f
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e8
	cD = Fn10003(m, b+720)
	a = m.M
	if cD != 0 {
		goto m
	}
	goto f
as:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eP
	Fn10157(m, b+3536, b+400, 473728, 5731728)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cw != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cx = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i6))))
	bB = base.F64_convert_i32_u(cx)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bB
	bD = bB
au:
	if base.F64_eq(bD, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ez
	J = e + l1
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eA
	i5 = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = i5
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	Fn10157(m, b+3472, b+64, 45304, 5731656)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eH&4294967167 != 67 {
		goto av
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eJ
aw:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695181488331685888
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695181694490116096
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = as
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ex
	Fn9072(m, b+5616, b+80)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cn
az:
	if I != 105 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = an
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eq
	ao = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = an
	cp = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = es
	Fn10157(m, b+5616, b+1824, 747848, 5733888)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ap
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if ap&4294967167 != 67 {
		goto ah
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ev
	goto t
K:
	if f != 195 {
		goto aA
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ci
aB:
	if H != 117 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ak
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = el
	al = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	ck = Fn10130(m, b+1792, b+1776)
	a = m.M
	if ck == 0 {
		goto b
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = en
	Fn10157(m, b+5616, b+1760, 212688, 5733744)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = am
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eo
	if base.I32_wrap_i64(am) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cm = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i4))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cm)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ce
aD:
	G = F & 65535
	if G == 105 {
		goto ag
	}
	if G != 110 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ah
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	ai = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ah
	cg = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cg == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eg
	Fn10157(m, b+5616, b+1504, 748272, 5733672)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aj
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eh
	if aj&4294967167 != 67 {
		goto ak
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ej
	goto w
I:
	if f != 195 {
		goto aE
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b8
aF:
	if E != 105 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ad
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d5
	ae = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	ca = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ca == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d7
	Fn10157(m, b+5616, b+1440, 444352, 5732952)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	cc = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cc == 0 {
		goto al
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d9
	Fn10157(m, b+3520, b+1408, 142880, 5733024)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ea&4294967167 != 67 {
		goto ap
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ec
	goto x
E:
	if f != 195 {
		goto aG
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b4
aH:
	if D != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ab
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d0
	ac = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	b6 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b6 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d2
	Fn10157(m, b+5616, b+1072, 723208, 5732448)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = s
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d3
	if 1 < uint64(s+-1) {
		goto aq
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b0
aJ:
	if C != 116 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Y
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dW
	Z = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	b2 = Fn10130(m, b+768, b+752)
	a = m.M
	if b2 == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dY
	Fn10157(m, b+3536, b+736, 723208, 5731944)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(aa+-1) {
		goto ar
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bW
aL:
	if B != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = U
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	V = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	bY = Fn10130(m, b+432, b+416)
	a = m.M
	if bY != 0 {
		goto as
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = W
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dU
	X = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bZ = Fn10130(m, b+160, b+144)
	a = m.M
	if bZ == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695186436134010880
	goto c
G:
	if f != 195 {
		goto aM
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bS
aN:
	if A != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = S
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
	T = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bU = Fn10130(m, b+128, b+112)
	a = m.M
	if bU == 0 {
		goto b
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	Fn10157(m, b+3536, b+96, 232304, 5731584)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dO&4294967167 != 67 {
		goto ax
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dQ
	goto z
aM:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bT
	goto aN
aK:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bX
	goto aL
aI:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b1
	goto aJ
aG:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b5
	goto aH
aE:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b9
	goto aF
aC:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cf
	goto aD
aA:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cj
	goto aB
ay:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = co
	goto az
av:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eL
	Fn9072(m, b+5616, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(K)
	L = e + K
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))))
	i7 = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eU
	Fn10157(m, b+3456, b+272, 473728, 5731800)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eW
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e1&4294967167 != 67 {
		goto aO
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e3
aP:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e6
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695181488331685888
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bC) != 1 {
		goto d
	}
	goto y
at:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eR
	Fn9872(m, b+3520, b+384)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if at != 1 {
		goto aQ
	}
	bD = bC
	goto au
aO:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	Fn9072(m, b+5616, b+176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aP
am:
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fn
	Fn10157(m, b+5616, b+1312, 444352, 5733240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	cL = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cL == 0 {
		goto aR
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fp
	Fn10157(m, b+3520, b+1280, 206696, 5733312)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fq&4294967167 != 67 {
		goto aS
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fs
aT:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695183206318604288
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695183962232848384
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fl
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ao
aR:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fw
	Fn10157(m, b+5616, b+1248, 444352, 5733384)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	cP = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cP == 0 {
		goto aU
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fy
	Fn10157(m, b+3520, b+1216, 137896, 5733456)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fz&4294967167 != 67 {
		goto aV
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fB
aW:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695184168391278592
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695184374549708800
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fu
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(N)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fE
	i9 = *(*float64)(unsafe.Add(a, uint32(N)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = i9
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fG
	Fn10157(m, b+3504, b+1184, 444352, 5733528)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fK
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if t == 0 {
		goto A
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if t != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bE
aY:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fP&4294967167 != 67 {
		goto aZ
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fR
a0:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695184718147092480
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fD
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aW
A:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fM
	Fn10157(m, b+3472, b+1136, 444352, 5733600)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fO
	goto aY
aZ:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fT
	Fn9072(m, b+5616, b+1120)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a0
v:
	bF = float64(0)
	goto r
ai:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f2
	cY = Fn10149(m, b+1728, b+1712)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 1 {
		goto s
	}
	goto v
ae:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gd
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto af
ab:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gq
	Fn9072(m, b+2912, b+1616)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ac
Z:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gE
	Fn9072(m, b+5616, b+288)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aa
o:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gL
	Fn10157(m, b+5616, b+992, 747848, 5732592)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bj
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gM
	if bj&4294967167 != 67 {
		goto a1
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gO
a2:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gT&4294967167 != 67 {
		goto a3
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gV
a4:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g1
	Fn10157(m, b+3488, b+944, 725136, 5732664)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g3
	Fn9896(m, b+3472, b+928)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g4&4294967167 != 67 {
		goto a5
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g6
a6:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hc
	Fn10157(m, b+3440, b+896, 760424, 5732736)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hd&4294967167 != 67 {
		goto a7
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hf
a8:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bl
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695183000160174080
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4687098222441660416
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695182381684883456
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bi == 0 {
		goto p
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gJ
	dc = Fn10003(m, b+1008)
	a = m.M
	if dc == 0 {
		goto p
	}
	goto o
a1:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gQ
	Fn9072(m, b+5616, b+976)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto a2
a3:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gX
	Fn9072(m, b+5616, b+960)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto a4
a5:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g8
	Fn9072(m, b+5616, b+912)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a6
a7:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hh
	Fn9072(m, b+5616, b+880)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a8
T:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hu
	Fn9072(m, b+5616, b+848)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto U
V:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hB
	Fn9072(m, b+5616, b+832)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto W
X:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hM
	Fn9072(m, b+5616, b+784)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto Y
i:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hX
	Fn10157(m, b+5616, b+656, 747848, 5732088)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hY
	if g == 0 {
		goto a9
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		o = g
		x = w
		goto B
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		o = g
		x = w
		goto B
	}
a9:
	o = 195
	x = float64(3152)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = o
	if o&4294967167 != 67 {
		goto ba
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h0
bb:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if h5&4294967167 != 67 {
		goto bc
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h7
bd:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = id
	Fn10157(m, b+3472, b+608, 724936, 5732160)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn9896(m, b+3456, b+592)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ih&4294967167 != 67 {
		goto be
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ij
bf:
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ip
	Fn10157(m, b+3424, b+560, 760424, 5732232)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if p == 0 {
		goto bg
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if p != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bM) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4683735366128107520
bh:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ir
bi:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bu
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695182175526453248
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4687098222441660416
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695182381684883456
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bs == 0 {
		goto j
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hV
	dt = Fn10003(m, b+672)
	a = m.M
	if dt == 0 {
		goto j
	}
	goto i
ba:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h2
	Fn9072(m, b+5616, b+640)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bb
bc:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h9
	Fn9072(m, b+5616, b+624)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto bd
be:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = il
	Fn9072(m, b+5616, b+576)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bf
bj:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = it
	Fn9072(m, b+2912, b+544)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	if p&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iG
	Fn9072(m, b+5616, b+512)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto O
P:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iN
	Fn9072(m, b+5616, b+496)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto Q
R:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iY
	Fn9072(m, b+5616, b+448)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, l, h, aQ, g, e, u, aR, v, n, aS, w int32
	var aT, aU, aV, aW, x, aX, aY, aZ, a0, a1, y, z, a2, A, B, a3 int32
	var C, D, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, E, d int32
	var F, bg, bh, bi, bj, G, k, H, bk, bl, bm, bn, bo, bp, bq, br int32
	var I, i, J, bs, bt, bu, bv, bw, bx, by, K, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var L, c, bU, N, bV, bW, bX, bY, bZ, b0, O, j, P, b1, b2, b3 int32
	var o, p, Q, b4, b5, b6, b7, b8, b9, ca, cb int32
	var f, cc, cd, R, ce, cf, cg, S, T, ch, ci, cj, ck, U, cl, q int64
	var cm, cn, co, cp, cq, cr, cs, ct, V, cu, cv, cw, cx, cy, W, r int64
	var cz, X, Y, s, cA, Z, aa, t, cB, ab, cC, cD, ac, ad, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ae, c9, da int64
	var db, af, dc, dd, ag, ah, de, df, dg, dh, di, dj, ai, dk, dl, dm int64
	var aj, dn, do, ak, al, dp, dq, dr, ds, dt, am, du, dv, dw, dx, dy int64
	var dz, an, dA, dB, dC, dD, dE, dF, dG, ao, dH, dI, dJ, ap, dK, dL int64
	var aq, ar, dM, dN, dO, dP, dQ, as, dR, dS, dT, dU, dV, dW, at, dX int64
	var dY, dZ, au, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, av, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aw, eU, eV, eW int64
	var ax, eX, eY, ay, az, eZ, e0, e1, e2, e3, aA, e4, e5, e6, e7, e8 int64
	var e9, fa, aB, fb, fc, fd, fe, ff, aC, fg, fh, fi, aD, fj, fk, aE int64
	var aF, aG, aH, fl, fm, fn, fo, fp, fq, fr, aI int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH float64
	var fI, aJ, fJ, fK, aK, fL, fM, fN, fO, fP, fQ, aL, fR, fS, fT, fU float64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga float64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm float64
	_ = aP
	aM = m.G0
	b = aM - 3776
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+1728)) < 131073 {
		goto b
	}
	Fn8678(m, b+1728)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f
	aP = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	h = Fn10114(m, l1, 9)
	a = m.M
	aQ = Fn10113(m, l+4430, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + g
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(aQ)
	Fn10056(m, h)
	a = m.M
	aR = Fn10113(m, l+4434, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = base.F64_convert_i32_u(aR)
	Fn10056(m, h)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cd
	v = 2
	Fn9120(m, b+1696, v)
	a = m.M
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	n = g + base.I32_trunc_sat_f64_u(fs)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aS)
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if w != 0 {
		goto c
	}
	aT = Fn10115(m, 510392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aT)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
	Fn9394(m, b+1520, b+1296, 2309712, b+1280)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = S
	T = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = T
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ck
	Fn9304(m, b+1520, b+1264, b+1248, b+1232)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = U
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cl
	if base.I32_wrap_i64(U) == 0 {
		goto e
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = q
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	Fn9166(m, b+1520, b+1216, 507632, b+1200, 4393824, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cp
	x = 0
	aX = Fn10113(m, l+4438, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY == x {
		goto f
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ct
	Fn9166(m, b+1712, b+1184, 510416, b+1168, 4394256, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn10113(m, l+4431, h)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(a0)
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	Fn9166(m, b+1520, b+1152, 129600, b+1136, 4395984, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(y)
	z = g + y
	W = int64(*(*uint8)(unsafe.Add(a, uint32(z)+3440)))
	ft = *(*float64)(unsafe.Add(a, uint32(z)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = W
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r
	Fn9881(m, b+1520, b+1120, b+1104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+136)) = fu
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto g
	}
	Fn10056(m, h)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(A)
	B = g + A
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3456)))
	fv = *(*float64)(unsafe.Add(a, uint32(B)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fv
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cA
	Fn9881(m, b+1648, b+1088, b+1072)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = fw
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto h
	}
	Fn10056(m, h)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(C)
	D = g + C
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3472)))
	fx = *(*float64)(unsafe.Add(a, uint32(D)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aa
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cB
	Fn9881(m, b+1520, b+1056, b+1040)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fy
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cD
	Fn10157(m, b+1520, b+1024, 509208, 4396056)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ac
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cF
	Fn10157(m, b+1520, b+1008, 509208, 4396128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1632, b+992, 508880, 4396200)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Fn10157(m, b+1520, b+976, 508336, 4396272)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1616, b+960, 507984, 4396344)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	Fn10157(m, b+1520, b+944, 509208, 4396416)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1600, b+928, 509208, 4396488)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	Fn10157(m, b+1520, b+912, 507920, 4396560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+896, 507920, 4396632)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+880, 507920, 4396704)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+864, 509208, 4396776)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	E = 11
	Fn9120(m, b+1584, E)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	d = g + base.I32_trunc_sat_f64_u(aJ)
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = fJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = fz
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = fA
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cI)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = fB
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cL)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = fC
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cO)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = fD
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = fE
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(cU)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = fF
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(cX)
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = fG
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = fH
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(c3)
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = fI
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(c7)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if F != 0 {
		goto j
	}
	bg = Fn10115(m, 511256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bg)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = db
	Fn9394(m, b+1520, b+848, 2309928, b+832)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = aJ
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto l
	}
	Fn10056(m, h)
	a = m.M
l:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dd
	Fn10157(m, b+1520, b+816, 507920, 4396848)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ag
	de = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	Fn10157(m, b+1520, b+800, 507768, 4396920)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	G = 2
	Fn9120(m, b+1520, G)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = di
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	k = g + base.I32_trunc_sat_f64_u(aK)
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = fL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = fK
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if H != 0 {
		goto m
	}
	bk = Fn10115(m, 511392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bk)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dm
	Fn9394(m, b+1520, b+784, 2310000, b+768)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = aK
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto o
	}
	Fn10056(m, h)
	a = m.M
o:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = do
	Fn10157(m, b+1520, b+752, 509208, 4396992)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dq
	Fn10157(m, b+1520, b+736, 508464, 4397064)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ds
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+720, 508464, 4397136)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = am
	du = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Fn10157(m, b+1520, b+704, 509224, 4397208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dy
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+688, 508336, 4397280)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = an
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dC
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	Fn10157(m, b+1520, b+672, 509208, 4397352)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	I = 6
	Fn9120(m, b+1520, I)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dF
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	i = g + base.I32_trunc_sat_f64_u(aL)
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = fR
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(dD)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fM
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fN
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = fO
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = fP
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = fQ
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if J != 0 {
		goto p
	}
	bs = Fn10115(m, 511432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bs)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dJ
	Fn9394(m, b+1520, b+656, 2310072, b+640)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aL
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto r
	}
	Fn10056(m, h)
	a = m.M
r:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dL
	Fn10157(m, b+1520, b+624, 508560, 4397424)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aq
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dN
	Fn10157(m, b+1520, b+608, 508648, 4397496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+592, 508648, 4397568)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = as
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dT
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Fn10157(m, b+1520, b+576, 507920, 4397640)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+560, 507568, 4397712)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = at
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dX
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = Fn10113(m, K+4436, h)
	a = m.M
	bA = Fn10113(m, K+4437, h)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	Fn10157(m, b+1520, b+544, 508240, 4399080)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = au
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	Fn10157(m, b+1520, b+528, 508240, 4399152)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+512, 508240, 4399224)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+496, 507920, 4399296)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+480, 507920, 4399368)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+464, 200056, 4399440)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = av
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eh
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	Fn10157(m, b+1520, b+448, 508168, 4399512)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+432, 507920, 4399584)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+416, 509208, 4399656)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+400, 509208, 4399728)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+384, 509112, 4399800)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+368, 200056, 4399872)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+352, 507920, 4399944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn10157(m, b+1520, b+336, 509008, 4400016)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eE
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+320, 509008, 4400088)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eH
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+304, 509208, 4400160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eK
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+288, 509208, 4400232)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+272, 508632, 4400304)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eQ
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+256, 508632, 4400376)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	L = 26
	Fn9120(m, b+1568, L)
	a = m.M
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	c = g + base.I32_trunc_sat_f64_u(gf)
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = gg
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = fS
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eT)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = fT
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dQ)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = fU
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = fV
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bA)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = fW
	bU = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(bU)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = fX
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = fY
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(d5)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = fZ
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(d8)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = f0
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(eb)
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = f1
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(ee)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = f2
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = f3
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(en)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = f4
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(eq)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = f5
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(et)
	*(*float64)(unsafe.Add(a, uint32(c)+176)) = f6
	*(*uint8)(unsafe.Add(a, uint32(c)+161)) = uint8(ew)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = f7
	*(*float64)(unsafe.Add(a, uint32(c)+192)) = f8
	*(*uint8)(unsafe.Add(a, uint32(c)+162)) = uint8(ez)
	*(*uint8)(unsafe.Add(a, uint32(c)+163)) = uint8(eC)
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(eF)
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(c)+166)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(c)+167)) = uint8(eO)
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(c)+233)) = uint8(eS)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = f9
	*(*float64)(unsafe.Add(a, uint32(c)+208)) = ga
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = gb
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = gc
	*(*float64)(unsafe.Add(a, uint32(c)+240)) = gd
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = ge
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if N != 0 {
		goto s
	}
	bV = Fn10115(m, 511800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bV)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eW
	Fn9394(m, b+1520, b+240, 2310288, b+224)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
t:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = gh
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto u
	}
	Fn10056(m, h)
	a = m.M
u:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eY
	Fn10157(m, b+1520, b+208, 200056, 4400448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ay
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	Fn10157(m, b+1520, b+192, 509208, 4400520)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	Fn10157(m, b+1520, b+176, 507920, 4400592)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aA
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e6
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	Fn10157(m, b+1520, b+160, 509208, 4400664)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	O = 4
	Fn9120(m, b+1520, O)
	a = m.M
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e9
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	j = g + base.I32_trunc_sat_f64_u(gl)
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = gm
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fa)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(e7)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = gi
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = gj
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = gk
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if P != 0 {
		goto v
	}
	b1 = Fn10115(m, 512024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(b1)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
	Fn9394(m, b+1520, b+144, 2310360, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
w:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	o = Fn10049(m, b3, 72)
	a = m.M
	p = g + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ff
	Fn10109(m, o, Q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(o)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fi
	Fn9309(m, b+1520, b+96, b+80)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn10115(m, 512584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(b5)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aD
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fk
	aE = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aE
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aG
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fl
	Fn8869(m, b+1520, b+64, b+48, b+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fn
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if b7 == 0 {
		goto x
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	Fn9166(m, b+1520, b+16, 507632, b, 4400736, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
		*(*int64)(unsafe.Add(a, uint32(l0))) = aI
		m.G0 = b + 3776
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(w)
	goto d
x:
	Fn10017(m, 42, 96824)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto k
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(H)
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	goto q
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(N)
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(P)
	goto w
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, dk, b, aY, n, l, o, r, N, au, av, aw, ax, ay, aZ, dl int32
	var dm, a0, c, u, U, dn, V, e, f, h, i, az, do, a1, a2, a3 int32
	var dp, dq, a4, W, dr, X, aA, ds, a5, a6, a7, dt, du, dv, dw, dx int32
	var dy, aB, k, a8, Y, dz, Z, aC, dA, a9, ba, bb, dB, dC, bc, aa int32
	var dD, ab, aD, dE, bd, be, bf, dF, dG, bg, ac, dH, ad, aE, dI, bh int32
	var bi, bj, dJ, bk, ae, dK, af, v, aF, dL, bl, bm, bn, dM, dN, D int32
	var E, I, dO, bo, ag, dP, ah, aG, dQ, bp, bq, br, dR, dS, bs, ai int32
	var dT, aj, aH, dU, bt, bu, bv, dV, dW, dX, bw, bx, dY, dZ, by, aI int32
	var aJ, T, bz, d0, d1, bA, d2, bB, d3, bC, bD, P, Q, R, S, O int32
	var F, G, H, j, J, aK, bE, ak, d4, al, aL, d5, bF, bG, bH, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, bI, am, ee, an, aM, ef, bJ, bK, bL int32
	var eg, eh, ei, bM, ao, ej, ap, aN, ek, bN, bO, bP, el, em, en, bQ int32
	var bR, eo, ep, eq, er, s, z, t, A, w, x, B, C, p, y, es int32
	var et, eu, ev, ew, ex, aO, ey, ez, eA, eB, bS, aq, eC, ar, aP, eD int32
	var bT, bU, bV, eE, eF, eG, eH, eI, eJ, bW, bX, aQ, bY, bZ, eK, aR int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var aS, b0, d, eW, b1, eX, b2, b3, eY, b4, b5, aT, b6, b7, eZ, b8 float64
	var e0, b9, e1, ca, e2, e3, e4, cb, cc, cd, e5, ce, e6, K, cf, e7 float64
	var cg, e8, e9, ch, fa, fb, fc, fd, fe, q, ff, ci, cj, ck, fg, cl float64
	var cm, fh, fi, fj, fk float64
	var g, cn, fl, fm, fn, co, cp, fo, fp, cq, fq, fr, fs, cr, cs, ft int64
	var fu, ct, fv, fw, as, fx, fy, cu, cv, cw, fz, cx, fA, fB, cy, fC int64
	var fD, fE, cz, cA, fF, fG, fH, fI, cB, fJ, fK, fL, aU, aV, fM, fN int64
	var fO, fP, cC, cD, fQ, fR, fS, cE, cF, cG, fT, fU, fV, cH, cI, fW int64
	var fX, fY, fZ, cJ, aW, cK, f0, f1, cL, f2, f3, f4, cM, cN, cO, cP int64
	var cQ, f5, f6, f7, cR, cS, f8, f9, cT, ga, gb, gc, cU, cV, cW, cX int64
	var cY, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, cZ, gp, gq, gr int64
	var c0, c1, gs, gt, gu, gv, c2, gw, gx, gy, c3, c4, gz, gA, gB, gC int64
	var gD, gE, aX, gF, c5, gG, gH, gI, c6, c7, gJ, gK, gL, gM, c8, c9 int64
	var da, db, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, dc, gZ int64
	var g0, dd, g1, g2, at, g3, g4, de, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, df, dg, hf, hg, hh, dh, di, dj, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw int64
	_, _, _, _, _ = dX, dZ, d0, ea, ec
	L = 0
	dk = m.G0
	b = dk - 3984
	m.G0 = b
	aY = -1
	n = L
	l = L
	o = L
	r = L
	N = L
	au = L
	av = L
	aw = L
	ax = L
	ay = L
	aS = float64(0)
	aZ = L
B:
	if aY == 1 {
		P = n
		Q = l
		R = o
		S = r
		O = N
		F = au
		G = av
		H = aw
		j = ax
		J = ay
		K = aS
		aK = aZ
		goto f
	}
	if 33030144 <= uint32(b+1888) {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dl-(b+1888)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = aS
	Fn8678(m, b+1888)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g
	a0 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = c + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(u)+56))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(u)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = b0
	if cn == 7 {
		goto C
	}
	U = a0
D:
	if U == 0 {
		V = a0
		goto E
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = dn
E:
	e = u + 64
	f = u + 56
	h = b + 1832
	i = b + 1848
	d = base.F64_convert_i32_u(l1)
	if V == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[18])))
	if int32(uint32(az)>>16) != V {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	a1 = c + do
	a2 = az & 65535
	a3 = a2 << 3
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	eW = *(*float64)(unsafe.Add(a, uint32(a1+a3+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eW
F:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	Fn10157(m, b+1792, b+1048, 128016, 3601680)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = d
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fp
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	b1 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	a4 = 0
	if cq == 7 {
		goto G
	}
	W = a4
H:
	if W == 0 {
		X = a4
		goto I
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = dr
I:
	if X == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[19])))
	if int32(uint32(aA)>>16) != X {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	a5 = c + ds
	a6 = aA & 65535
	a7 = a6 << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fq
	eX = *(*float64)(unsafe.Add(a, uint32(a5+a7+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eX
J:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fu
	Fn9886(m, b+1552, b+1016, b+1000)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(ct+-1) {
		goto K
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = d
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cu
	cv = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eY = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cu
	Fn9906(m, b+1504, b+936, b+920)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(cx+-1) {
		goto L
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	b5 = float64(0)
	aB = base.F64_gt(b4, b5) | base.F64_lt(b4, b5) ^ 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	aT = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = aT
	k = b + 1816
	b6 = float64(0)
	if base.F64_gt(aT, b6)|base.F64_lt(aT, b6) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = d
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cy
	b7 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b7
	a8 = 0
	if cy == 7 {
		goto N
	}
	Y = a8
O:
	if Y == 0 {
		Z = a8
		goto P
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = dz
P:
	if Z == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[20])))
	if int32(uint32(aC)>>16) != Z {
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	a9 = c + dA
	ba = aC & 65535
	bb = ba << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fC
	eZ = *(*float64)(unsafe.Add(a, uint32(a9+bb+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = eZ
Q:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	Fn10157(m, b+1728, b+872, 263632, 3601896)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fG
M:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fI
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	b8 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cB
	bc = 0
	if cB == 7 {
		goto R
	}
	aa = bc
S:
	if aa == 0 {
		ab = bc
		goto T
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = dD
T:
	if ab == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[21])))
	if int32(uint32(aD)>>16) != ab {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	bd = c + dE
	be = aD & 65535
	bf = be << 3
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fJ
	e0 = *(*float64)(unsafe.Add(a, uint32(bd+bf+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e0
U:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fP
	Fn9870(m, b+1712, b+840, b+824, b+808)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = d
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cD
	b9 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = b9
	bg = 0
	if cD == 7 {
		goto V
	}
	ac = bg
W:
	if ac == 0 {
		ad = bg
		goto X
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = dH
X:
	if ad == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[22])))
	if int32(uint32(aE)>>16) != ad {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	bh = c + dI
	bi = aE & 65535
	bj = bi << 3
	fQ = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fQ
	e1 = *(*float64)(unsafe.Add(a, uint32(bh+bj+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e1
Y:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cE
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ca = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cG
	bk = 0
	if cG == 7 {
		goto Z
	}
	ae = bk
aa:
	if ae == 0 {
		af = bk
		goto ab
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = dK
ab:
	v = b + 1736
	if af == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[23])))
	if int32(uint32(aF)>>16) != af {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	bl = c + dL
	bm = aF & 65535
	bn = bm << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fT
	e2 = *(*float64)(unsafe.Add(a, uint32(bl+bn+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e2
ac:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	Fn9870(m, b+1680, b+760, b+744, b+728)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = e3
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(u)+48)) = uint8(cJ)
	D = u + 48
	E = u + 40
	if uint32(base.I32_wrap_i64(cJ)) < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	Fn10056(m, l1)
	a = m.M
ad:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aW
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aW
	I = b + 1672
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(cK+-1) {
		goto ae
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto p
	}
q:
	aX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = d
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(u)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gF
	fb = *(*float64)(unsafe.Add(a, uint32(u)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aX
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	bR = c + bQ
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c5
	fc = *(*float64)(unsafe.Add(a, uint32(bR)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c5
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gG
	Fn10157(m, b+1744, b+616, 376, 3602688)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gI
	Fn8763(m, b+1232, b+600)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c6
	c7 = 4688551914252533760
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c6
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gM
	Fn9218(m, b+1248, b+584, b+568, b+552)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c9
	da = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = da
	fd = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = d
	db = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = db
	fe = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c9
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = da
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = db
	Fn9876(m, b+1200, b+536, b+520, b+504, b+488)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gS
	s = D
	z = I
	t = E
	A = v
	w = k
	x = h
	B = e
	C = f
	p = c
	y = i
	q = d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	Fn10157(m, b+1840, b+248, 97528, 3602760)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gW
	et = Fn10129(m, b+232, 97848, 23)
	a = m.M
	if et == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gY
	Fn10157(m, b+1824, b+216, 207456, 3602832)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if dc == 0 {
		goto b
	}
	if dc != 7 {
		goto ag
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto b
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g0
	Fn10157(m, b+1808, b+200, 244688, 3602904)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(dd+-1) {
		goto ah
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(y))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = q
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ck = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = base.I64_extend_i32_u(aO)
	if aO == 0 {
		goto ai
	}
	if aO != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(ck) != 0 {
		goto r
	}
ai:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = de
e:
	*(*int64)(unsafe.Add(a, uint32(w))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = q
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dg
	cm = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = cm
	bS = 0
	if dg == 7 {
		goto aj
	}
	aq = bS
ak:
	if aq == 0 {
		ar = bS
		goto al
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(p+aq)+6)))
	ar = eC
al:
	if ar == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p+ar<<2&28)+uint32(_consts[24])))
	if int32(uint32(aP)>>16) != ar {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p+aq)+12))
	bT = p + eD
	bU = aP & 65535
	bV = bU << 3
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hf
	fh = *(*float64)(unsafe.Add(a, uint32(bT+bV+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fh
am:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dh
	*(*int64)(unsafe.Add(a, uint32(A))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = q
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	fi = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn9876(m, b+1104, b+88, b+72, b+56, b+40)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
t:
	*(*int64)(unsafe.Add(a, uint32(y))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = q
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(x))) = hp
	fj = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fj
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if eG != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hw
	m.G0 = b + 3984
	return
a:
	eJ = int32(m.ExcTag)
	hu = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eJ == 0 {
		goto aq
	}
	m.ExcPending = 1
ar:
	return
f:
	if aK != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = K
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*int64)(unsafe.Add(a, uint32(F))) = cT
	cf = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cf
	bE = 0
	if cT == 7 {
		goto at
	}
	ak = bE
au:
	if ak == 0 {
		al = bE
		goto av
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(j+ak)+6)))
	al = d4
av:
	if al == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+al<<2&28)+uint32(_consts[25])))
	if int32(uint32(aL)>>16) != al {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j+ak)+12))
	bF = j + d5
	bG = aL & 65535
	bH = bG << 3
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ga
	e7 = *(*float64)(unsafe.Add(a, uint32(bF+bH+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = e7
aw:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	d7 = *(*int32)(unsafe.Add(a, _consts[10]))
	d8 = Fn10113(m, d7+2406, l1)
	a = m.M
	cW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(d8)
	cX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cX
	cY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	Fn9933(m, b+1328, b+456, b+440, b+424, b+408, b+392)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = eb + -1
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gl
ax:
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*int64)(unsafe.Add(a, uint32(F))) = cZ
	cg = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cg
	bI = 0
	if cZ == 7 {
		goto ay
	}
	am = bI
az:
	if am == 0 {
		an = bI
		goto aA
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(j+am)+6)))
	an = ee
aA:
	if an == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+an<<2&28)+uint32(_consts[27])))
	if int32(uint32(aM)>>16) != an {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j+am)+12))
	bJ = j + ef
	bK = aM & 65535
	bL = bK << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gp
	e8 = *(*float64)(unsafe.Add(a, uint32(bJ+bL+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e8
aB:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gt
	Fn9900(m, b+1616, b+360, b+344)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gv
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	if ei != 0 {
		goto aC
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.I32_trunc_sat_f64_u(e9) == 0 {
		goto aD
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(F))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = K
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*int64)(unsafe.Add(a, uint32(O))) = c2
	ch = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = ch
	bM = 0
	if c2 == 7 {
		goto aE
	}
	ao = bM
aF:
	if ao == 0 {
		ap = bM
		goto aG
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(j+ao)+6)))
	ap = ej
aG:
	if ap == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+ap<<2&28)+uint32(_consts[28])))
	if int32(uint32(aN)>>16) != ap {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j+ao)+12))
	bN = j + ek
	bO = aN & 65535
	bP = bO << 3
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gw
	fa = *(*float64)(unsafe.Add(a, uint32(bN+bP+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = fa
aH:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gC
	Fn9901(m, b+1264, b+312, b+296, b+280)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aD:
	if aK == 0 {
		s = P
		z = Q
		t = R
		A = S
		w = O
		x = F
		B = G
		C = H
		p = j
		y = J
		q = K
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gE
	Fn10015(m, b+264)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto ao
C:
	U = base.I32_trunc_sat_f64_u(b0)
	goto D
h:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fn
	Fn9162(m, b+1584, b+1064, 245536, 3601608)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto F
G:
	W = base.I32_trunc_sat_f64_u(b1)
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fs
	Fn9162(m, b+1568, b+1032, 262272, 3601752)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto J
j:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = as
	Fn9881(m, b+1520, b+968, b+952)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
K:
	if ct == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fw
	dv = Fn10003(m, b+984)
	a = m.M
	if dv == 0 {
		goto c
	}
	goto j
L:
	if base.B2i32(cx == 0) != 0 {
		aB = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fB
	dy = Fn10003(m, b+904)
	a = m.M
	aB = base.B2i32(dy == 0)
	goto k
N:
	Y = base.I32_trunc_sat_f64_u(b7)
	goto O
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fE
	Fn9162(m, b+1472, b+888, 245536, 3601824)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto Q
R:
	aa = base.I32_trunc_sat_f64_u(b8)
	goto S
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fL
	Fn9162(m, b+1456, b+856, 308560, 3601968)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto U
V:
	ac = base.I32_trunc_sat_f64_u(b9)
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fS
	Fn9162(m, b+1440, b+792, 305936, 3602040)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Y
Z:
	ae = base.I32_trunc_sat_f64_u(ca)
	goto aa
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fV
	Fn9162(m, b+1424, b+776, 304280, 3602112)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto ac
p:
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cL
	cd = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cd
	bo = 0
	if cL == 7 {
		goto aI
	}
	ag = bo
aJ:
	if ag == 0 {
		ah = bo
		goto aK
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = dP
aK:
	if ah == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[29])))
	if int32(uint32(aG)>>16) != ah {
		goto x
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	bp = c + dQ
	bq = aG & 65535
	br = bq << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f2
	e5 = *(*float64)(unsafe.Add(a, uint32(bp+br+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e5
aL:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cN
	Fn10157(m, b+1392, b+680, 128016, 3602256)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cO
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ce = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cQ
	bs = 0
	if cQ == 7 {
		goto aM
	}
	ai = bs
aN:
	if ai == 0 {
		aj = bs
		goto aO
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = dT
aO:
	if aj == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[30])))
	if int32(uint32(aH)>>16) != aj {
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	bt = c + dU
	bu = aH & 65535
	bv = bu << 3
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f5
	e6 = *(*float64)(unsafe.Add(a, uint32(bt+bv+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e6
aP:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cS
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f9
	Fn9905(m, b+1360, b+648, b+632)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = 0
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	bx = bw + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = bx
	dY = *(*int32)(unsafe.Add(a, _consts[31]))
	if bw < dY {
		bB = bx
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	dZ = 0
	by = *(*int32)(unsafe.Add(a, _consts[26]))
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	if by <= aI {
		bz = aI
		goto aQ
	}
	aJ = aI
aR:
	if aJ != 0 {
		goto aS
	}
	T = 8
aT:
	if T < by {
		aJ = T
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = T
	bz = T
aQ:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[32]))
	bA = Fn8674(m, d1, bz*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = bA
	if bA != 0 {
		goto aU
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if cK == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f1
	dO = Fn10003(m, b+712)
	a = m.M
	if dO == 0 {
		goto q
	}
	goto p
aI:
	ag = base.I32_trunc_sat_f64_u(cd)
	goto aJ
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	Fn9162(m, b+1408, b+696, 245536, 3602184)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aL
aM:
	ai = base.I32_trunc_sat_f64_u(ce)
	goto aN
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = d
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	Fn9162(m, b+1376, b+664, 304832, 3602328)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aP
z:
	d3 = *(*int32)(unsafe.Add(a, _consts[32]))
	bC = d3 + bB*164 + -164
	bD = b + 1084
	if bD == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	P = D
	Q = I
	R = E
	S = v
	O = k
	F = h
	G = e
	H = f
	j = c
	J = i
	K = d
	aK = 0
	goto f
aU:
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	bB = d2
	goto z
aS:
	T = aJ << 1
	goto aT
aV:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ed + -1
	gm = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gm
	gn = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gn
	goto ax
at:
	ak = base.I32_trunc_sat_f64_u(cf)
	goto au
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gc
	Fn9162(m, b+1344, b+472, 308640, 3602400)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aw
ay:
	am = base.I32_trunc_sat_f64_u(cg)
	goto az
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gr
	Fn9162(m, b+1296, b+376, 304832, 3602544)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto aB
aE:
	ao = base.I32_trunc_sat_f64_u(ch)
	goto aF
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = K
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gy
	Fn9162(m, b+1280, b+328, 304832, 3602616)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aH
d:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9881(m, b+1168, b+168, b+152)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
ah:
	if dd == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g2
	ew = Fn10003(m, b+184)
	a = m.M
	if ew == 0 {
		goto b
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g6
	Fn10157(m, b+1152, b+136, 135176, 3602976)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g8
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	if ez != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	eA = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(fg))))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(eA)
aX:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = he
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	df = *(*int64)(unsafe.Add(a, uint32(x)))
	if df != 1 {
		goto aY
	}
	if base.F64_ne(cl, float64(0)) != 0 {
		goto e
	}
	goto t
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ha
	Fn9872(m, b+1136, b+120)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hc
	goto aX
aY:
	if base.I32_wrap_i64(df) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto t
	}
	goto e
aj:
	aq = base.I32_trunc_sat_f64_u(cm)
	goto ak
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hh
	Fn9162(m, b+1120, b+104, 244976, 3603048)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+3936)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3940)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3944)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3948)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3952)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3960)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3968)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3972)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3976)) = q
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ht
	Fn9166(m, b+1088, b+24, 127936, b+8, 3603120, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto ap
aq:
	bW = int32(hu)
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = b + 1084
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bZ == 0 {
		goto A
	}
	if bY == 0 {
		goto A
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eK == bY {
		goto aZ
	}
	aR = 0
a0:
	if aR != 0 {
		fk = *(*float64)(unsafe.Add(a, uint32(b)+3976))
		eL = *(*int32)(unsafe.Add(a, uint32(b)+3972))
		eM = *(*int32)(unsafe.Add(a, uint32(b)+3968))
		eN = *(*int32)(unsafe.Add(a, uint32(b)+3964))
		eO = *(*int32)(unsafe.Add(a, uint32(b)+3960))
		eP = *(*int32)(unsafe.Add(a, uint32(b)+3956))
		eQ = *(*int32)(unsafe.Add(a, uint32(b)+3952))
		eR = *(*int32)(unsafe.Add(a, uint32(b)+3948))
		eS = *(*int32)(unsafe.Add(a, uint32(b)+3944))
		eT = *(*int32)(unsafe.Add(a, uint32(b)+3940))
		eU = *(*int32)(unsafe.Add(a, uint32(b)+3936))
		aY = aR
		n = eT
		l = eU
		o = eS
		r = eR
		N = eQ
		au = eP
		av = eO
		aw = eN
		ax = eM
		ay = eL
		aS = fk
		aZ = bX
		goto B
	}
	Fn66(m, aQ, bX)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	aR = bZ
	goto a0
}
