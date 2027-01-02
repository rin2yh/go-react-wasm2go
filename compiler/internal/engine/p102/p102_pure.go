package p102

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p101"
	"unsafe"
)

func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bP, a, bQ, bR, bS, f, e, d, bT, bU, bV, C, bW, bX, bY, bZ int32
	var b0, D, b1, b2, b3, b4, E, b5, b6, b7, b8, F, b9, ca, cb, cc int32
	var G, cd, ce, cf, cg, ch, ci, H, I, cj, ck, cl, cm, J, cn, co int32
	var cp, cq, cr, K, cs, ct, cu, L, cv, cw, cx, cy, cz, cA, cB, cC int32
	var N, O, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, P, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, Q, R, c8, c9, da, S, T, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP int32
	var c, dQ, dR, U, dS, dT, V, dU, dV, dW, dX, dY, dZ, d0, W, d1 int64
	var d2, X, Y, d3, d4, Z, aa, d5, d6, ab, d7, d8, ac, ad, d9, ea int64
	var ae, eb, ec, w, ed, af, ee, ef, ag, eg, eh, ah, ai, ei, ej, ek int64
	var el, em, aj, en, eo, ak, ep, eq, al, er, es, et, am, eu, ev, an int64
	var ew, ex, ao, ey, ap, ez, eA, aq, eB, eC, ar, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, k, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, x, eY, eZ, e0, e1, e2, e3, e4, as, at, e5, e6, e7, au, av int64
	var e8, e9, l, fa, fb, fc, fd, fe, ff, fg, fh, fi, aw, fj, fk, fl int64
	var fm, fn, fo, fp, ax, ay, az, fq, fr, aA, aB, fs, ft, fu, fv, fw int64
	var fx, fy, aC, aD, aE, fz, fA, aF, aG, fB, fC, fD, fE, fF, fG, fH int64
	var aH, aI, aJ, fI, fJ, aK, aL, fK, fL, fM, fN, fO, fP, fQ, aM, aN int64
	var aO, fR, fS, fT, fU, fV, fW, fX, y, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, aP, aQ, aR, f7, f8, aS, aT, aU, f9, ga, aV, gb, gc, gd int64
	var ge, gf, gg, gh, aW, aX, aY, aZ, gi, gj, a0, gk, gl, a1, gm, gn int64
	var gp, gq, gr, a2, a3, a4, a5, gs, a6, gt, gu, gv, n, a7, a8, gw int64
	var gx, gy, gz, a9, gA, gB, gC, gD, z, ba, gE, gF, gG, bb, gH, gI int64
	var gJ, o, bc, bd, gK, gL, gM, gN, gO, gP, gQ, gR, gS, be, bf, bg int64
	var bh, gT, gU, gV, bi, bj, gW, gX, bk, bl, bm, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, h, hF, hG, p, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, bn, bo, q, ib, ic, id, ie, bp int64
	var ig, ih, ii, bq, br, ij, ik, bs, bt, g, bu, il, im, r, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, s, iW, iX, iY, iZ, bv, bw, i, i0, i1, t, i2, i3, i4, i5 int64
	var i6, i7, u, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, bx, by, v, ju, jv, jw, jx int64
	var jy, bz, bA, bB, bC, jz, jA, jB, jC, bD, bE, bF, jD, jE, jF, bG float64
	var jG, bH, jH, jI, jJ, jK, bI, bJ, bK, jL, bL, j, bM, bN, A, bO float64
	var B float64
	bP = m.G0
	a = bP - 5808
	m.G0 = a
	if 33030144 <= uint32(a+3744) {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bQ-(a+3744)) < 131073 {
		goto g
	}
	Fn8678(m, a+3744)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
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
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dR
	Fn10157(m, a+3728, a+1968, 125304, 5667360)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3736))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	jy = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	d = e + base.I32_trunc_sat_f64_u(jy)
	bT = *(*int32)(unsafe.Add(b, uint32(d)))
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
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694873212759048192
c:
	m.G0 = a + 5808
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = bL
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bp
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ii
	Fn10157(m, a+5792, a+768, 747848, 5667864)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bq
	Fn1320(m, a+3568, l1, a+752)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ik
	Fn10157(m, a+5792, a+736, 747848, 5667936)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bs
	Fn1321(m, a+5792, l1, a+720)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	j = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto i
	}
j:
	if g == 0 {
		goto M
	}
	if g != 7 {
		u = g
		B = j
		goto k
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		u = g
		B = j
		goto k
	}
M:
	u = 195
	B = float64(3152)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = u
	if u&4294967167 != 67 {
		goto N
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = i9
O:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if je&4294967167 != 67 {
		goto P
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jg
Q:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jm
	Fn10157(m, a+3664, a+512, 724936, 5668224)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jo
	Fn9896(m, a+3648, a+496)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if jp&4294967167 != 67 {
		goto R
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jr
l:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = by
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 4694869295748874240
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = 4694869570626781184
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 0
	Fn10143(m, l0, 7, a+2784)
	b = m.M
	goto c
m:
	bL = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = bI
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bh
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gV
	Fn10157(m, a+5792, a+1136, 747848, 5668368)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bi
	Fn1320(m, a+3520, l1, a+1120)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gX
	Fn10157(m, a+5792, a+1104, 747848, 5668440)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bk
	Fn1321(m, a+3504, l1, a+1088)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if 1 < uint64(bm+-1) {
		goto S
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto o
	}
p:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if hO&4294967167 != 67 {
		goto T
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hQ
U:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if hV&4294967167 != 67 {
		goto V
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hX
W:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h3
	Fn10157(m, a+3680, a+880, 725136, 5668728)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = h5
	Fn9896(m, a+3664, a+864)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if h6&4294967167 != 67 {
		goto X
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = h8
Y:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bo
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4694869708065734656
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ic
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4694869570626781184
	id = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 0
	Fn10143(m, l0, 7, a+2496)
	b = m.M
	goto c
q:
	bI = float64(127448)
	goto n
d:
	bb = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bb
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(S)
	T = e + S
	gH = int64(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[4]))))
	jK = *(*float64)(unsafe.Add(b, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = jK
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gJ
	Fn10157(m, a+3664, a+400, 473728, 5667720)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = o
	bc = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bc
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gN
	Fn9876(m, a+3648, a+384, a+368, a+352, a+336)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if gO&4294967167 != 67 {
		goto Z
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gQ
aa:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = 4694868883432013824
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 0
	Fn10143(m, l0, 3, a+3088)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = bH
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = a5
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = gs
	a6 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = a6
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gt = int64(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = gt
	jH = *(*float64)(unsafe.Add(b, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = jH
	gu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gv
	Fn10157(m, a+3600, a+1792, 212688, 5669664)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = n
	a7 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = a7
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gz
	Fn9876(m, a+5792, a+1776, a+1760, a+1744, a+1728)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	jI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = a9
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = jI
	if a9&4294967167 != 67 {
		goto ab
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gB
ac:
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ba
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ba
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gG
	jJ = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4691705451039948800
	Fn10143(m, l0, 5, a+2080)
	b = m.M
	goto c
s:
	bH = float64(771224)
	goto r
ad:
	gk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gl
	Fn10157(m, a+5792, a+1664, 747848, 5669808)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = a1
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = gm
	if a1&4294967167 != 67 {
		goto ae
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = gp
af:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4694873006600617984
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 0
	Fn10143(m, l0, 3, a+1984)
	b = m.M
	goto c
ag:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aZ
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gj
	a0 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aZ
	c5 = Fn10130(m, a+1696, a+1680)
	b = m.M
	if c5 != 0 {
		goto ad
	}
	goto b
t:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 4694872319405850624
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 0
	Fn10143(m, l0, 3, a+2032)
	b = m.M
	goto c
ah:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gh
	Fn9072(m, a+5792, a+1904)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4607182418800017408
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = aV
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if gb != aV {
		goto ai
	}
	jG = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	if base.F64_gt(jG, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ga
	Fn9872(m, a+3696, a+1840)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto u
w:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4694871563491606528
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 0
	Fn10143(m, l0, 3, a+2208)
	b = m.M
	goto c
ak:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f8
	Fn9072(m, a+5792, a+1584)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto w
al:
	fq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fr
	Fn10157(m, a+5792, a+1472, 444352, 5668944)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	cL = Fn10129(m, a+1456, 722592, 9)
	b = m.M
	if cL == 0 {
		goto am
	}
	fs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ft
	Fn10157(m, a+3696, a+1440, 722640, 5669016)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if fu&4294967167 != 67 {
		goto an
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fw
ao:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4694870326541025280
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2400)
	b = m.M
	goto c
x:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4694869982943641600
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2448)
	b = m.M
	goto c
ap:
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fp
	Fn9072(m, a+5792, a+1488)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto x
e:
	bI = float64(127432)
	goto n
aq:
	if w == 0 {
		goto e
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fn
	cI = Fn10003(m, a+1152)
	b = m.M
	if cI != 0 {
		goto q
	}
	goto e
f:
	bL = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fl
	cH = Fn10003(m, a+784)
	b = m.M
	if cH != 0 {
		goto m
	}
	goto f
as:
	e1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e2
	Fn10157(m, a+3712, a+432, 473728, 5667576)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(b, uint32(a)+3720))
	if cA != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	jC = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	cB = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jC))))
	bD = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = bD
	bF = bD
au:
	if base.F64_eq(bF, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(l1)
	L = e + l1
	eK = int64(*(*uint8)(unsafe.Add(b, uint32(L)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = eK
	jA = *(*float64)(unsafe.Add(b, uint32(L)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = jA
	eL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eM
	Fn10157(m, a+3632, a+80, 45304, 5667504)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	Fn9870(m, a+3616, a+64, a+48, a+32)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eS
	Fn1321(m, a+3600, l1, a+16)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if eT&4294967167 != 67 {
		goto av
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eV
aw:
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4694868196237246464
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 0
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = e0
	jB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4694868471115153408
	Fn10143(m, l0, 5, a+3248)
	b = m.M
	goto c
ax:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eH
	Fn9072(m, a+5792, a+96)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	K = cq
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ap
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eA
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ap
	cs = Fn10130(m, a+1952, a+1936)
	b = m.M
	if cs == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eC
	Fn10157(m, a+5792, a+1920, 747848, 5669736)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ar
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = eD
	if ar&4294967167 != 67 {
		goto ah
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eF
	goto t
K:
	if f != 195 {
		goto aA
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	J = cl
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = am
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ev
	an = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = am
	cn = Fn10130(m, a+1888, a+1872)
	b = m.M
	if cn == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ex
	Fn10157(m, a+5792, a+1856, 212688, 5669592)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ao
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ey
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	jz = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	cp = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jz))))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(cp)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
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
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aj
	en = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eo
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aj
	cj = Fn10130(m, a+1632, a+1616)
	b = m.M
	if cj == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eq
	Fn10157(m, a+5792, a+1600, 748272, 5669520)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = al
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = er
	if al&4294967167 != 67 {
		goto ak
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = et
	goto w
I:
	if f != 195 {
		goto aE
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = cb
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = af
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ef
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = af
	cd = Fn10130(m, a+1568, a+1552)
	b = m.M
	if cd == 0 {
		goto b
	}
	eg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eh
	Fn10157(m, a+5792, a+1536, 444352, 5668800)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ah
	cf = Fn10129(m, a+1520, 726216, 11)
	b = m.M
	if cf == 0 {
		goto al
	}
	ei = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ej
	Fn10157(m, a+3696, a+1504, 142880, 5668872)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if ek&4294967167 != 67 {
		goto ap
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = em
	goto x
E:
	if f != 195 {
		goto aG
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = b7
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ad
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ea
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ad
	b9 = Fn10130(m, a+1200, a+1184)
	b = m.M
	if b9 == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ec
	Fn10157(m, a+5792, a+1168, 723208, 5668296)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = w
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ed
	if 1 < uint64(w+-1) {
		goto aq
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = b3
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = aa
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d6
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	b5 = Fn10130(m, a+832, a+816)
	b = m.M
	if b5 == 0 {
		goto b
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d8
	Fn10157(m, a+3712, a+800, 723208, 5667792)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = bZ
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = W
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d2
	X = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = W
	b1 = Fn10130(m, a+464, a+448)
	b = m.M
	if b1 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Y
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d4
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Y
	b2 = Fn10130(m, a+192, a+176)
	b = m.M
	if b2 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694872525564280832
	goto c
G:
	if f != 195 {
		goto aM
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = bU
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = U
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dT
	V = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	bW = Fn10130(m, a+160, a+144)
	b = m.M
	if bW == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dV
	Fn10157(m, a+3712, a+128, 232304, 5667432)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dX
	Fn1321(m, a+3696, l1, a+112)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if dY&4294967167 != 67 {
		goto ax
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = d0
	goto z
aM:
	bV = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = bV
	goto aN
aK:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = b0
	goto aL
aI:
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = b4
	goto aJ
aG:
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = b8
	goto aH
aE:
	cc = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = cc
	goto aF
aC:
	ci = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = ci
	goto aD
aA:
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	J = cm
	goto aB
ay:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	K = cr
	goto az
av:
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a))) = eX
	Fn9072(m, a+5792, a)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aw
y:
	at = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	N = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(N)
	O = e + N
	e5 = int64(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[6]))))
	jD = *(*float64)(unsafe.Add(b, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e7
	Fn10157(m, a+3632, a+304, 473728, 5667648)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = au
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = au
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e9
	Fn9878(m, a+3616, a+288, a+272)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fd
	Fn9870(m, a+3600, a+256, a+240, a+224)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if fe&4294967167 != 67 {
		goto aO
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fg
aP:
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = 0
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fj
	jE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = jE
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 4694868608554106880
	Fn10143(m, l0, 3, a+3168)
	b = m.M
	goto c
aQ:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bE) != 1 {
		goto d
	}
	goto y
at:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e4
	Fn9872(m, a+3696, a+416)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	as = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if as != 1 {
		goto aQ
	}
	bF = bE
	goto au
aO:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fi
	Fn9072(m, a+5792, a+208)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aP
am:
	fz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fA
	Fn10157(m, a+5792, a+1408, 444352, 5669088)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aF
	cP = Fn10129(m, a+1392, 206696, 8)
	b = m.M
	if cP == 0 {
		goto aR
	}
	fB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fC
	Fn10157(m, a+3696, a+1376, 206696, 5669160)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if fD&4294967167 != 67 {
		goto aS
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fF
aT:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4694870670138408960
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2352)
	b = m.M
	goto c
an:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fy
	Fn9072(m, a+5792, a+1424)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto ao
aR:
	fI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fJ
	Fn10157(m, a+5792, a+1344, 444352, 5669232)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aK
	cT = Fn10129(m, a+1328, 244120, 5)
	b = m.M
	if cT == 0 {
		goto aU
	}
	fK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fL
	Fn10157(m, a+3696, a+1312, 137896, 5669304)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if fM&4294967167 != 67 {
		goto aV
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = fO
aW:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4694871013735792640
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 0
	Fn10143(m, l0, 3, a+2304)
	b = m.M
	goto c
aS:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fH
	Fn9072(m, a+5792, a+1360)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fR = int64(*(*uint8)(unsafe.Add(b, uint32(P)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = fR
	jF = *(*float64)(unsafe.Add(b, uint32(P)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = jF
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fT
	Fn10157(m, a+3680, a+1280, 444352, 5669376)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fX
	Fn9878(m, a+5792, a+1264, a+1248)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if y == 0 {
		goto A
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if y != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bG
aY:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if f2&4294967167 != 67 {
		goto aZ
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = f4
a0:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4694871426052653056
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 0
	Fn10143(m, l0, 3, a+2256)
	b = m.M
	goto c
aV:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fQ
	Fn9072(m, a+5792, a+1296)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aW
A:
	fY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fZ
	Fn10157(m, a+3648, a+1232, 444352, 5669448)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = f1
	goto aY
aZ:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = f6
	Fn9072(m, a+5792, a+1216)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto a0
v:
	bH = float64(771248)
	goto r
ai:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gf
	c2 = Fn10149(m, a+1824, a+1808)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 1 {
		goto s
	}
	goto v
ae:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gr
	Fn9072(m, a+5792, a+1648)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto af
ab:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gD
	Fn9072(m, a+3072, a+1712)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ac
Z:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gS
	Fn9072(m, a+5792, a+320)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aa
o:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if g0&4294967167 != 67 {
		goto a1
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = g2
a2:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g8
	Fn10157(m, a+3696, a+1040, 760432, 5668512)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if g9&4294967167 != 67 {
		goto a3
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hb
a4:
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if hg&4294967167 != 67 {
		goto a5
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hi
a6:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ho
	Fn10157(m, a+3648, a+992, 725136, 5668584)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hq
	Fn9896(m, a+3632, a+976)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if hr&4294967167 != 67 {
		goto a7
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ht
a8:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hz
	Fn10157(m, a+3600, a+944, 760424, 5668656)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if hA&4294967167 != 67 {
		goto a9
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = hC
ba:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4694869708065734656
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hG
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = h
	p = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = p
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = p
	jL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = p
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hJ
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = p
	Fn10143(m, l0, 11, a+2608)
	b = m.M
	goto c
S:
	if bm == 0 {
		goto p
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gZ
	di = Fn10003(m, a+1072)
	b = m.M
	if di == 0 {
		goto p
	}
	goto o
a1:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g4
	Fn9072(m, a+5792, a+1056)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hd
	Fn9072(m, a+5792, a+1024)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a4
a5:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hk
	Fn9072(m, a+5792, a+1008)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a6
a7:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hv
	Fn9072(m, a+5792, a+960)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
a9:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hE
	Fn9072(m, a+5792, a+928)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ba
T:
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hS
	Fn9072(m, a+5792, a+912)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto U
V:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hZ
	Fn9072(m, a+5792, a+896)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto W
X:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ia
	Fn9072(m, a+5792, a+848)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto Y
i:
	if g == 0 {
		goto bb
	}
	if g != 7 {
		r = g
		A = j
		goto B
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		r = g
		A = j
		goto B
	}
bb:
	r = 195
	A = float64(3152)
B:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = r
	if r&4294967167 != 67 {
		goto bc
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = io
bd:
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iu
	Fn10157(m, a+3680, a+672, 760432, 5668008)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if iv&4294967167 != 67 {
		goto be
	}
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ix
bf:
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if iC&4294967167 != 67 {
		goto bg
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iE
bh:
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iK
	Fn10157(m, a+3632, a+624, 724936, 5668080)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iM
	Fn9896(m, a+3616, a+608)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if iN&4294967167 != 67 {
		goto bi
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = iP
bj:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iV
	Fn10157(m, a+5792, a+576, 760424, 5668152)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if s == 0 {
		goto bk
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if s != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bO) != 0 {
		goto C
	}
bk:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = 4694861255570096128
bl:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = iX
bm:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bw
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4694869295748874240
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = i
	t = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = t
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = t
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = t
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 0
	Fn10143(m, l0, 11, a+2896)
	b = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = im
	dB = Fn10003(m, a+704)
	b = m.M
	if dB == 0 {
		goto j
	}
	goto i
bc:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iq
	Fn9072(m, a+5792, a+688)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bd
be:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iz
	Fn9072(m, a+5792, a+656)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bg:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iG
	Fn9072(m, a+5792, a+640)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bh
bi:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iR
	Fn9072(m, a+5792, a+592)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bj
bn:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iZ
	Fn9072(m, a+3072, a+560)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bm
C:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = s
	if s&4294967167 != 67 {
		goto bn
	}
	goto bl
N:
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jb
	Fn9072(m, a+5792, a+544)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto O
P:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ji
	Fn9072(m, a+5792, a+528)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto Q
R:
	js = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jt
	Fn9072(m, a+5792, a+480)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bU, a, bV, bW, bX, f, e, d, bY, bZ, b0, A, b1, b2, b3, b4 int32
	var b5, B, b6, b7, b8, b9, C, ca, cb, cc, cd, D, ce, cf, cg, ch int32
	var E, ci, cj, ck, cl, cm, cn, F, G, co, cp, cq, cr, H, cs, ct int32
	var cu, cv, cw, I, cx, cy, cz, cA, J, cB, cC, cD, cE, cF, cG, cH int32
	var cI, K, L, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, N, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, O, dm, dn, do, P int32
	var Q, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ int32
	var c, d0, d1, R, d2, d3, S, d4, d5, d6, d7, d8, d9, ea, T, eb int64
	var ec, U, V, ed, ee, W, X, ef, eg, Y, eh, ei, Z, aa, ej, ek int64
	var ab, el, em, v, en, ac, eo, ep, ad, eq, er, ae, af, es, et, eu int64
	var ev, ew, ag, ex, ey, ah, ez, eA, ai, eB, eC, eD, aj, eE, eF, ak int64
	var eG, eH, al, eI, am, eJ, eK, an, eL, eM, ao, ap, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, l, eX, eY, eZ, e0, e1, e2, aq, e3, e4 int64
	var e5, e6, w, e7, e8, e9, fa, fb, fc, fd, ar, as, fe, ff, fg, at int64
	var au, fh, fi, n, fj, fk, fl, fm, av, fn, fo, fp, fq, aw, fr, fs int64
	var ft, fu, fv, fw, fx, ax, ay, az, fy, fz, aA, aB, fA, fB, fC, fD int64
	var fE, fF, fG, aC, aD, aE, fH, fI, aF, aG, fJ, fK, fL, fM, fN, fO int64
	var fP, aH, aI, aJ, fQ, fR, aK, aL, fS, fT, fU, fV, fW, fX, fY, aM int64
	var aN, aO, fZ, f0, f1, f2, f3, f4, f5, x, f6, f7, f8, f9, ga, gb int64
	var gc, gd, ge, aP, aQ, aR, gf, gg, aS, aT, aU, gh, gi, aV, gj, gk int64
	var gl, gm, gn, gp, gq, aW, aX, aY, aZ, gr, gs, a0, gt, gu, a1, a2 int64
	var gv, gw, gx, gy, gz, a3, a4, a5, a6, gA, gB, gC, gD, gE, a7, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, o, a8, a9, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, ba, bb, i, gX, gY, bc, gZ, g0, g1, p, bd, be int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, bf, bg, bh, hb, hc, bi, bj int64
	var hd, he, bk, bl, bm, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, bn, bo, j, hN, hO, hP, hQ, bp, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, bq, br, q, ih, ii, ij, ik, bs int64
	var bt, il, im, in, bu, bv, io, ip, bw, bx, g, by, iq, ir, r, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, s, iS, iT, iU, iV, k, iW int64
	var iX, iY, iZ, bz, i0, i1, i2, t, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, bA, bB int64
	var u, jp, jq, jr, js, bC int64
	var jt, bD, bE, bF, bG, ju, jv, jw, jx, jy, bH, bI, bJ, jz, jA, jB float64
	var jC, bK, jD, bL, jE, jF, bM, jG, jH, jI, bN, bO, bP, bQ, h, bR float64
	var bS, y, bT, jJ, z float64
	bU = m.G0
	a = bU - 5824
	m.G0 = a
	if 33030144 <= uint32(a+3760) {
		goto g
	}
	bV = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bV-(a+3760)) < 131073 {
		goto g
	}
	Fn8678(m, a+3760)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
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
	d0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d1
	Fn10157(m, a+3744, a+2000, 125304, 5678304)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3752))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	jt = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	d = e + base.I32_trunc_sat_f64_u(jt)
	bY = *(*int32)(unsafe.Add(b, uint32(d)))
	switch bY + -7 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694921797429100544
c:
	m.G0 = a + 5824
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = bQ
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bt
	il = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = il
	im = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = im
	in = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = in
	Fn10157(m, a+5808, a+736, 747848, 5678808)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bu
	Fn2292(m, a+3600, l1, a+720)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ip
	Fn10157(m, a+5808, a+704, 747848, 5678880)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bw
	Fn2293(m, a+5808, l1, a+688)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	h = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	by = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(by+-1) {
		goto M
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto i
	}
j:
	if g == 0 {
		goto N
	}
	if g != 7 {
		t = g
		z = h
		goto k
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		t = g
		z = h
		goto k
	}
N:
	t = 195
	z = float64(776640)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = t
	if t&4294967167 != 67 {
		goto O
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = i4
P:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if i9&4294967167 != 67 {
		goto Q
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = jb
R:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jh
	Fn10157(m, a+3680, a+512, 724936, 5679096)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jj
	Fn9896(m, a+3664, a+496)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if jk&4294967167 != 67 {
		goto S
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = jm
l:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bB
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = 4694918155296833536
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = 4694918773772124160
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = js
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = u
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bC
	Fn10143(m, l0, 7, a+2816)
	b = m.M
	goto c
m:
	bQ = float64(127456)
	goto h
n:
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 195
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = bN
	hb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hc
	Fn10157(m, a+5808, a+1072, 747848, 5679240)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bi
	Fn2292(m, a+3584, l1, a+1056)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = he
	Fn10157(m, a+5808, a+1040, 747848, 5679312)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bk
	Fn2293(m, a+3568, l1, a+1024)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if 1 < uint64(bm+-1) {
		goto T
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto o
	}
p:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if hT&4294967167 != 67 {
		goto U
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hV
V:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if h0&4294967167 != 67 {
		goto W
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = h2
X:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h8
	Fn10157(m, a+3696, a+848, 725136, 5679528)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ia
	Fn9896(m, a+3680, a+832)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if ib&4294967167 != 67 {
		goto Y
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = id
Z:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = br
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = 4694918911211077632
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ii
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 4694918773772124160
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = q
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bs
	Fn10143(m, l0, 7, a+2560)
	b = m.M
	goto c
q:
	bN = float64(127448)
	goto n
d:
	bc = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bc
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(P)
	Q = e + P
	gZ = int64(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[4]))))
	jI = *(*float64)(unsafe.Add(b, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g1
	Fn10157(m, a+3680, a+400, 473728, 5678664)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = p
	bd = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bd
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g5
	Fn9876(m, a+3664, a+384, a+368, a+352, a+336)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if g6&4294967167 != 67 {
		goto aa
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = g8
ab:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4694917811699449856
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = 0
	Fn10143(m, l0, 3, a+3072)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = bL
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a6
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gC
	Fn10157(m, a+3664, a+1808, 212688, 5680464)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(b, uint32(a)+3672))
	if dg != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 1
	jE = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	dh = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jE))))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(dh)
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 4607182418800017408
	a7 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = a7
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if gF != a7 {
		goto ae
	}
	jF = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	if base.F64_gt(jF, float64(1)) == 0 {
		goto s
	}
af:
	bM = float64(474904)
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 195
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = bM
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gK
	jG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	dl = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	O = e + dl
	gL = int64(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = gL
	jH = *(*float64)(unsafe.Add(b, uint32(O)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = jH
	gM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gN
	Fn10157(m, a+3536, a+1744, 212688, 5680536)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = o
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = a8
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gR
	Fn9876(m, a+3520, a+1728, a+1712, a+1696, a+1680)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if gS&4294967167 != 67 {
		goto ah
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gU
ai:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bb
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4694921316392763392
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = jG
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4694921453831716864
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 0
	Fn10143(m, l0, 7, a+2112)
	b = m.M
	goto c
t:
	bL = float64(474904)
	goto r
aj:
	gt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gu
	Fn10157(m, a+5808, a+1616, 747848, 5680680)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = a1
	Fn2293(m, a+3712, l1, a+1600)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if gv&4294967167 != 67 {
		goto ak
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gx
al:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4694922003587530752
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 0
	Fn10143(m, l0, 3, a+2016)
	b = m.M
	goto c
am:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aZ
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gs
	a0 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aZ
	db = Fn10130(m, a+1648, a+1632)
	b = m.M
	if db != 0 {
		goto aj
	}
	goto b
u:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4694921591270670336
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	Fn10143(m, l0, 3, a+2064)
	b = m.M
	goto c
an:
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gq
	Fn9072(m, a+5808, a+1920)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 4607182418800017408
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = aV
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if gj != aV {
		goto ao
	}
	jD = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	if base.F64_gt(jD, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gi
	Fn9872(m, a+3712, a+1856)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto v
x:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4694920904075902976
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 0
	Fn10143(m, l0, 3, a+2272)
	b = m.M
	goto c
aq:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gg
	Fn9072(m, a+5808, a+1520)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto x
ar:
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fz
	Fn10157(m, a+5808, a+1408, 444352, 5679744)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aA
	cR = Fn10129(m, a+1392, 722592, 9)
	b = m.M
	if cR == 0 {
		goto as
	}
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fB
	Fn10157(m, a+3712, a+1376, 722640, 5679816)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if fC&4294967167 != 67 {
		goto at
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fE
au:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4694919598405844992
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2464)
	b = m.M
	goto c
y:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 4694919254808461312
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2512)
	b = m.M
	goto c
av:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fx
	Fn9072(m, a+5808, a+1424)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto y
e:
	bN = float64(127432)
	goto n
aw:
	if v == 0 {
		goto e
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fv
	cO = Fn10003(m, a+1088)
	b = m.M
	if cO != 0 {
		goto q
	}
	goto e
f:
	bQ = float64(127440)
	goto h
ax:
	if Z == 0 {
		goto f
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ft
	cN = Fn10003(m, a+752)
	b = m.M
	if cN != 0 {
		goto m
	}
	goto f
ay:
	fa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = fb
	Fn10157(m, a+3728, a+432, 473728, 5678520)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(b, uint32(a)+3736))
	if cG != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 1
	jy = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	cH = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jy))))
	bH = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = bH
	bJ = bH
aA:
	if base.F64_eq(bJ, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	J = e + l1
	eU = int64(*(*uint8)(unsafe.Add(b, uint32(J)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = eU
	jv = *(*float64)(unsafe.Add(b, uint32(J)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = jv
	eV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eW
	Fn10157(m, a+3648, a+80, 45304, 5678448)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e0
	Fn9870(m, a+3632, a+64, a+48, a+32)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e2
	Fn2293(m, a+5808, l1, a+16)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	jw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = jw
	if aq&4294967167 != 67 {
		goto aB
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = e4
aC:
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = 4694917330663112704
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = 0
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = e9
	jx = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = 4694917674260496384
	Fn10143(m, l0, 5, a+3232)
	b = m.M
	goto c
aD:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eR
	Fn9072(m, a+5808, a+96)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = cv
aF:
	if I != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = am
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eK
	an = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = am
	cx = Fn10130(m, a+1984, a+1968)
	b = m.M
	if cx == 0 {
		goto b
	}
	eL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eM
	Fn10157(m, a+5808, a+1952, 747848, 5680608)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ao
	Fn2293(m, a+3712, l1, a+1936)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if eN&4294967167 != 67 {
		goto an
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = eP
	goto u
L:
	if f != 195 {
		goto aG
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cq
aH:
	if H != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aj
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = eF
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aj
	cs = Fn10130(m, a+1904, a+1888)
	b = m.M
	if cs == 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = eH
	Fn10157(m, a+5808, a+1872, 212688, 5680392)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = al
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = eI
	if base.I32_wrap_i64(al) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 1
	ju = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	cu = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ju))))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(cu)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = cm
aJ:
	G = F & 65535
	if G == 105 {
		goto am
	}
	if G != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ag
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ey
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ag
	co = Fn10130(m, a+1568, a+1552)
	b = m.M
	if co == 0 {
		goto b
	}
	ez = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eA
	Fn10157(m, a+5808, a+1536, 748272, 5680320)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = ai
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = eB
	if ai&4294967167 != 67 {
		goto aq
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = eD
	goto x
J:
	if f != 195 {
		goto aK
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = cg
aL:
	if E != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ac
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ep
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ac
	ci = Fn10130(m, a+1504, a+1488)
	b = m.M
	if ci == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = er
	Fn10157(m, a+5808, a+1472, 444352, 5679600)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ae
	ck = Fn10129(m, a+1456, 726216, 11)
	b = m.M
	if ck == 0 {
		goto ar
	}
	es = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = et
	Fn10157(m, a+3712, a+1440, 142880, 5679672)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if eu&4294967167 != 67 {
		goto av
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = ew
	goto y
F:
	if f != 195 {
		goto aM
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = cc
aN:
	if D != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aa
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ek
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aa
	ce = Fn10130(m, a+1136, a+1120)
	b = m.M
	if ce == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = el
	em = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = em
	Fn10157(m, a+5808, a+1104, 723208, 5679168)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = v
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = en
	if 1 < uint64(v+-1) {
		goto aw
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = b8
aP:
	if C != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = X
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eg
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = X
	ca = Fn10130(m, a+800, a+784)
	b = m.M
	if ca == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ei
	Fn10157(m, a+3728, a+768, 723208, 5678736)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	if 1 < uint64(Z+-1) {
		goto ax
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = b4
aR:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = T
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ec
	U = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	b6 = Fn10130(m, a+464, a+448)
	b = m.M
	if b6 != 0 {
		goto ay
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = V
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ee
	W = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = V
	b7 = Fn10130(m, a+192, a+176)
	b = m.M
	if b7 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694921797429100544
	goto c
H:
	if f != 195 {
		goto aS
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	A = bZ
aT:
	if A != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = R
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d3
	S = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	b1 = Fn10130(m, a+160, a+144)
	b = m.M
	if b1 == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d5
	Fn10157(m, a+3728, a+128, 232304, 5678376)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d7
	Fn2293(m, a+3712, l1, a+112)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if d8&4294967167 != 67 {
		goto aD
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = ea
	goto A
aS:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	A = b0
	goto aT
aQ:
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = b5
	goto aR
aO:
	b9 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = b9
	goto aP
aM:
	cd = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = cd
	goto aN
aK:
	ch = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = ch
	goto aL
aI:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = cn
	goto aJ
aG:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cr
	goto aH
aE:
	cw = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cw
	goto aF
aB:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a))) = e6
	Fn9072(m, a+3312, a)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aC
z:
	as = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = as
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(K)
	L = e + K
	fe = int64(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[6]))))
	jz = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fg
	Fn10157(m, a+3648, a+304, 473728, 5678592)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = at
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fi
	Fn9878(m, a+3632, a+288, a+272)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fm
	Fn9870(m, a+5808, a+256, a+240, a+224)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	jA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = av
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = jA
	if av&4294967167 != 67 {
		goto aU
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = fo
aV:
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = 0
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = fr
	jB = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = 4694917330663112704
	Fn10143(m, l0, 3, a+3152)
	b = m.M
	goto c
aW:
	if base.I32_wrap_i64(ar) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bI) != 1 {
		goto d
	}
	goto z
az:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = fd
	Fn9872(m, a+3712, a+416)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if ar != 1 {
		goto aW
	}
	bJ = bI
	goto aA
aU:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = fq
	Fn9072(m, a+3312, a+208)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aV
as:
	fH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fI
	Fn10157(m, a+5808, a+1344, 444352, 5679888)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aF
	cV = Fn10129(m, a+1328, 206696, 8)
	b = m.M
	if cV == 0 {
		goto aX
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fK
	Fn10157(m, a+3712, a+1312, 206696, 5679960)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if fL&4294967167 != 67 {
		goto aY
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fN
aZ:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4694919942003228672
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2416)
	b = m.M
	goto c
at:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fG
	Fn9072(m, a+5808, a+1360)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto au
aX:
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fR
	Fn10157(m, a+5808, a+1280, 444352, 5680032)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aK
	cZ = Fn10129(m, a+1264, 244120, 5)
	b = m.M
	if cZ == 0 {
		goto a0
	}
	fS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fT
	Fn10157(m, a+3712, a+1248, 137896, 5680104)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if fU&4294967167 != 67 {
		goto a1
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = fW
a2:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4694920285600612352
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
	Fn10143(m, l0, 3, a+2368)
	b = m.M
	goto c
aY:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fP
	Fn9072(m, a+5808, a+1296)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fZ = int64(*(*uint8)(unsafe.Add(b, uint32(N)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = fZ
	jC = *(*float64)(unsafe.Add(b, uint32(N)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = jC
	f0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f1
	Fn10157(m, a+3696, a+1216, 444352, 5680176)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f5
	Fn9878(m, a+5808, a+1200, a+1184)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	if x == 0 {
		goto B
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	if x != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = bK
a4:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if ga&4294967167 != 67 {
		goto a5
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = gc
a6:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4694920766636949504
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 0
	Fn10143(m, l0, 3, a+2320)
	b = m.M
	goto c
a1:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fY
	Fn9072(m, a+5808, a+1232)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a2
B:
	f6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = f7
	Fn10157(m, a+3664, a+1168, 444352, 5680248)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = f9
	goto a4
a5:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ge
	Fn9072(m, a+5808, a+1152)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a6
w:
	bL = float64(0)
	goto r
ao:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gn
	c8 = Fn10149(m, a+1840, a+1824)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 1 {
		goto t
	}
	goto w
ak:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gz
	Fn9072(m, a+5808, a+1584)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto al
ac:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gE
	Fn9872(m, a+3648, a+1792)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ad
s:
	bM = float64(0)
	goto ag
ae:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gJ
	dj = Fn10149(m, a+1776, a+1760)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 1 {
		goto af
	}
	goto s
ah:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gW
	Fn9072(m, a+5808, a+1664)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ai
aa:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ha
	Fn9072(m, a+5808, a+320)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ab
o:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if hh&4294967167 != 67 {
		goto a7
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hj
a8:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if ho&4294967167 != 67 {
		goto a9
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hq
ba:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hw
	Fn10157(m, a+3696, a+960, 725136, 5679384)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hy
	Fn9896(m, a+3680, a+944)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if hz&4294967167 != 67 {
		goto bb
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hB
bc:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hH
	Fn10157(m, a+3648, a+912, 760424, 5679456)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if hI&4294967167 != 67 {
		goto bd
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = hK
be:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bo
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4694918911211077632
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = 4694918636333170688
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = j
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bp
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bp
	Fn10143(m, l0, 9, a+2672)
	b = m.M
	goto c
T:
	if bm == 0 {
		goto p
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hg
	dw = Fn10003(m, a+1008)
	b = m.M
	if dw == 0 {
		goto p
	}
	goto o
a7:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hl
	Fn9072(m, a+5808, a+992)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto a8
a9:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hs
	Fn9072(m, a+5808, a+976)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ba
bb:
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hD
	Fn9072(m, a+5808, a+928)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bc
bd:
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hM
	Fn9072(m, a+5808, a+896)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto be
U:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hX
	Fn9072(m, a+5808, a+880)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto V
W:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = h4
	Fn9072(m, a+5808, a+864)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto X
Y:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ig
	Fn9072(m, a+5808, a+816)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto Z
i:
	if g == 0 {
		goto bf
	}
	if g != 7 {
		r = g
		y = h
		goto C
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		r = g
		y = h
		goto C
	}
bf:
	r = 195
	y = float64(776640)
C:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = r
	if r&4294967167 != 67 {
		goto bg
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = it
bh:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if iy&4294967167 != 67 {
		goto bi
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = iA
bj:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iG
	Fn10157(m, a+3680, a+624, 724936, 5678952)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iI
	Fn9896(m, a+3664, a+608)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if iJ&4294967167 != 67 {
		goto bk
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = iL
bl:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iR
	Fn10157(m, a+3632, a+576, 760424, 5679024)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if s == 0 {
		goto bm
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+3632))
	if s != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bT) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 4694907503777939456
bn:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = iT
bo:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = 4694918155296833536
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = 4694918636333170688
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = k
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bz
	jJ = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = i0
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = 4676634170280116224
	Fn10143(m, l0, 9, a+2928)
	b = m.M
	goto c
M:
	if by == 0 {
		goto j
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ir
	dN = Fn10003(m, a+672)
	b = m.M
	if dN == 0 {
		goto j
	}
	goto i
bg:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iv
	Fn9072(m, a+5808, a+656)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bh
bi:
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iC
	Fn9072(m, a+5808, a+640)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto bj
bk:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iN
	Fn9072(m, a+5808, a+592)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bl
bp:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iV
	Fn9072(m, a+3312, a+560)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = s
	if s&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = i6
	Fn9072(m, a+5808, a+544)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto P
Q:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jd
	Fn9072(m, a+5808, a+528)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto R
S:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jo
	Fn9072(m, a+5808, a+480)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bY, a, bZ, b0, b1, f, e, d, b2, b3, b4, z, b5, b6, b7, b8 int32
	var A, b9, ca, cb, cc, B, cd, ce, cf, cg, C, ch, ci, cj, ck, D int32
	var cl, cm, cn, co, cp, cq, E, F, cr, cs, ct, cu, G, cv, cw, cx int32
	var cy, cz, H, cA, cB, cC, I, J, cD, cE, cF, cG, cH, cI, cJ, K int32
	var L, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, N, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, O, P, df, dg, dh, Q, R, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW int32
	var c, dX, dY, S, dZ, d0, T, d1, d2, d3, d4, d5, U, d6, d7, V int64
	var W, d8, d9, X, Y, ea, eb, Z, ec, ed, aa, ab, ee, ef, ac, eg int64
	var eh, r, ei, ad, ej, ek, ae, el, em, af, ag, en, eo, ep, eq, er int64
	var ah, es, et, ai, eu, ev, aj, ew, ex, ey, ak, ez, eA, al, eB, eC int64
	var am, eD, an, eE, eF, ao, eG, eH, ap, eI, eJ, eK, eL, eM, eN, eO int64
	var aq, eP, eQ, eR, k, eS, eT, eU, eV, eW, eX, eY, eZ, e0, ar, as int64
	var at, e1, e2, e3, e4, e5, e6, au, av, e7, e8, e9, aw, ax, fa, fb int64
	var l, fc, fd, fe, ff, fg, fh, fi, fj, fk, ay, az, fl, fm, fn, fo int64
	var fp, fq, aA, aB, aC, fr, fs, aD, aE, ft, fu, fv, fw, fx, fy, fz int64
	var aF, aG, aH, fA, fB, aI, aJ, fC, fD, fE, fF, fG, fH, fI, aK, aL int64
	var aM, fJ, fK, aN, aO, fL, fM, fN, fO, fP, fQ, fR, aP, aQ, fS, fT int64
	var fU, fV, fW, fX, fY, s, fZ, f0, f1, f2, f3, f4, f5, f6, f7, aR int64
	var aS, f8, f9, aT, aU, aV, ga, gb, aW, gc, gd, ge, gf, gg, gh, gi int64
	var aX, aY, aZ, a0, gj, gk, a1, gl, gm, a2, gn, gp, gq, gr, gs, a3 int64
	var a4, a5, a6, gt, a7, gu, gv, gw, n, a8, a9, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, ba, bb, gG, gH, bc, bd, gI, gJ, gK, o, be, bf int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, bg, bh, bi, bj, gU, gV, gW int64
	var bk, bl, bm, gX, gY, gZ, g0, bn, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, bo, bp, hG, hH, g, t, hI, hJ, hK, hL, bq, hM, hN, hO, hP int64
	var br, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, bs, bt, bu, id, ie, ig, ih, bv int64
	var bw, bx, ii, ij, ik, by, bz, bA, il, im, in, io, h, ip, p, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, bB, bC, i4, i5, i, u, i6, i7, i8 int64
	var i9, bD, ja, jb, jc, jd, j, je, q, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bE int64
	var bF, bG, jB, jC, jD, jE, bH, bI int64
	var jF, bJ, bK, bL, bM, jG, jH, jI, bN, bO, bP, jJ, jK, bQ, jL, bR float64
	var jM, jN, bS, bT, bU, bV, bW, bX, v, w, x, y float64
	bY = m.G0
	a = bY - 5776
	m.G0 = a
	if 33030144 <= uint32(a+3712) {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bZ-(a+3712)) < 131073 {
		goto g
	}
	Fn8678(m, a+3712)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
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
	dX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dY
	Fn10157(m, a+3696, a+1936, 125304, 5708472)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3704))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	jF = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	d = e + base.I32_trunc_sat_f64_u(jF)
	b2 = *(*int32)(unsafe.Add(b, uint32(d)))
	switch b2 + -7 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	case 10:
		goto J
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695064733940711424
c:
	m.G0 = a + 5776
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bV
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bx
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ik
	Fn10157(m, a+5760, a+736, 747848, 5708976)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = by
	Fn4756(m, a+3520, l1, a+720)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if 1 < uint64(bA+-1) {
		goto K
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto i
	}
j:
	jc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jd
	Fn10157(m, a+5760, a+528, 747848, 5709336)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = j
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = je
	if j == 0 {
		goto L
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	if j != 7 {
		q = j
		y = x
		goto k
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		q = j
		y = x
		goto k
	}
L:
	q = 67
	y = float64(792976)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = q
	if q&4294967167 != 67 {
		goto M
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jg
N:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if jl&4294967167 != 67 {
		goto O
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jn
P:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jt
	Fn10157(m, a+3616, a+480, 724936, 5709408)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jv
	Fn9896(m, a+3600, a+464)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if jw&4294967167 != 67 {
		goto Q
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jy
l:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bF
	bG = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4695058274309898240
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 4695059098943619072
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jE
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bH
	bI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bI
	Fn10143(m, l0, 7, a+2752)
	b = m.M
	goto c
m:
	bV = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bS
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bj
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gW
	Fn10157(m, a+5760, a+1104, 747848, 5709552)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bk
	Fn4756(m, a+3456, l1, a+1088)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if 1 < uint64(bm+-1) {
		goto R
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto o
	}
p:
	hO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hP
	Fn10157(m, a+5760, a+896, 747848, 5709912)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = br
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = hQ
	if br&4294967167 != 67 {
		goto S
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hS
T:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if hX&4294967167 != 67 {
		goto U
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hZ
V:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h5
	Fn10157(m, a+3632, a+848, 725136, 5709984)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h7
	Fn9896(m, a+3616, a+832)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if h8&4294967167 != 67 {
		goto W
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ia
X:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bt
	bu = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4695059236382572544
	id = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4695059098943619072
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ih
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bv
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bw
	Fn10143(m, l0, 7, a+2464)
	b = m.M
	goto c
q:
	bS = float64(127448)
	goto n
d:
	bd = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gI = int64(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[4]))))
	jN = *(*float64)(unsafe.Add(b, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gK
	Fn10157(m, a+3632, a+368, 473728, 5708832)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = o
	be = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = be
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gO
	Fn9876(m, a+3616, a+352, a+336, a+320, a+304)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if gP&4294967167 != 67 {
		goto Y
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gR
Z:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bh
	bi = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = 4695057380956700672
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4695058136870944768
	Fn10143(m, l0, 3, a+3040)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = bR
	a6 = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = a6
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = gt
	a7 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = a7
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(O)
	P = e + O
	gu = int64(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = gu
	jM = *(*float64)(unsafe.Add(b, uint32(P)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = jM
	gv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gw
	Fn10157(m, a+3568, a+1760, 212688, 5710920)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = n
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = a8
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gA
	Fn9876(m, a+3552, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if gB&4294967167 != 67 {
		goto aa
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gD
ab:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4695063771868037120
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = gH
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bc
	Fn10143(m, l0, 5, a+2048)
	b = m.M
	goto c
s:
	bR = float64(793584)
	goto r
ac:
	gl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gm
	Fn10157(m, a+5760, a+1632, 747848, 5711064)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a2
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = gn
	if a2&4294967167 != 67 {
		goto ad
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gq
ae:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = a4
	a5 = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4695065077538095104
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 4695064596501757952
	Fn10143(m, l0, 3, a+1952)
	b = m.M
	goto c
af:
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a0
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gk
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a0
	dc = Fn10130(m, a+1664, a+1648)
	b = m.M
	if dc != 0 {
		goto ac
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aY
	aZ = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4695064252904374272
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 4695064596501757952
	Fn10143(m, l0, 3, a+2000)
	b = m.M
	goto c
ag:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gi
	Fn9072(m, a+5760, a+1872)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = aW
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if gc != aW {
		goto ah
	}
	jL = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	if base.F64_gt(jL, float64(1)) == 0 {
		goto v
	}
	goto s
ai:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gb
	Fn9872(m, a+3664, a+1808)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto u
w:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aU
	aV = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4695063015953793024
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4695063565709606912
	Fn10143(m, l0, 3, a+2176)
	b = m.M
	goto c
aj:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = f9
	Fn9072(m, a+5760, a+1552)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto w
ak:
	fr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fs
	Fn10157(m, a+5760, a+1440, 444352, 5710200)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aD
	cS = Fn10129(m, a+1424, 722592, 9)
	b = m.M
	if cS == 0 {
		goto al
	}
	ft = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fu
	Fn10157(m, a+3664, a+1408, 722640, 5710272)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if fv&4294967167 != 67 {
		goto am
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fx
an:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aG
	aH = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4695060542052630528
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4695060404613677056
	Fn10143(m, l0, 3, a+2368)
	b = m.M
	goto c
x:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aB
	aC = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4695059786138386432
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4695060404613677056
	Fn10143(m, l0, 3, a+2416)
	b = m.M
	goto c
ao:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fq
	Fn9072(m, a+5760, a+1456)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto x
e:
	bS = float64(127432)
	goto n
ap:
	if r == 0 {
		goto e
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fo
	cP = Fn10003(m, a+1120)
	b = m.M
	if cP != 0 {
		goto q
	}
	goto e
f:
	bV = float64(127440)
	goto h
aq:
	if aa == 0 {
		goto f
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fm
	cO = Fn10003(m, a+752)
	b = m.M
	if cO != 0 {
		goto m
	}
	goto f
ar:
	e3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e4
	Fn10157(m, a+3680, a+400, 473728, 5708688)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(b, uint32(a)+3688))
	if cH != 72 {
		goto as
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	jI = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	cI = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jI))))
	bN = base.F64_convert_i32_u(cI)
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bN
	bP = bN
at:
	if base.F64_eq(bP, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = eO
	aq = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(I)
	J = e + I
	eP = int64(*(*uint8)(unsafe.Add(b, uint32(J)+uint32(_consts[12]))))
	jH = *(*float64)(unsafe.Add(b, uint32(J)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = jH
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eR
	Fn10157(m, a+3600, a+64, 45304, 5708616)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eV
	Fn9870(m, a+3584, a+48, a+32, a+16)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if eW&4294967167 != 67 {
		goto au
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eY
av:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = as
	at = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = 4695056556322979840
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = e2
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = 4695057106078793728
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 195
	Fn10143(m, l0, 5, a+3200)
	b = m.M
	goto c
aw:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eM
	Fn9072(m, a+5760, a+80)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto z
E:
	if f != 195 {
		goto ax
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cy
ay:
	if H != 105 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = an
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eF
	ao = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = an
	cA = Fn10130(m, a+1920, a+1904)
	b = m.M
	if cA == 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eH
	Fn10157(m, a+5760, a+1888, 747848, 5710992)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ap
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = eI
	if ap&4294967167 != 67 {
		goto ag
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eK
	goto t
J:
	if f != 195 {
		goto az
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = ct
aA:
	if G != 117 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ak
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eA
	al = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ak
	cv = Fn10130(m, a+1856, a+1840)
	b = m.M
	if cv == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eC
	Fn10157(m, a+5760, a+1824, 212688, 5710848)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = am
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = eD
	if base.I32_wrap_i64(am) != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	jG = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	cx = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jG))))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(cx)
	goto u
I:
	if f != 195 {
		goto aB
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = cp
aC:
	F = E & 65535
	if F == 105 {
		goto af
	}
	if F != 110 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ah
	es = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = et
	ai = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ah
	cr = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cr == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ev
	Fn10157(m, a+5760, a+1568, 748272, 5710776)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aj
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ew
	if aj&4294967167 != 67 {
		goto aj
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ey
	goto w
H:
	if f != 195 {
		goto aD
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = cj
aE:
	if D != 105 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ad
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ek
	ae = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ad
	cl = Fn10130(m, a+1536, a+1520)
	b = m.M
	if cl == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = el
	em = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = em
	Fn10157(m, a+5760, a+1504, 444352, 5710056)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = af
	cn = Fn10129(m, a+1488, 726216, 11)
	b = m.M
	if cn == 0 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = eo
	Fn10157(m, a+3664, a+1472, 142880, 5710128)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if ep&4294967167 != 67 {
		goto ao
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = er
	goto x
D:
	if f != 195 {
		goto aF
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = cf
aG:
	if C != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ab
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ef
	ac = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ab
	ch = Fn10130(m, a+1168, a+1152)
	b = m.M
	if ch == 0 {
		goto b
	}
	eg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eh
	Fn10157(m, a+5760, a+1136, 723208, 5709480)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = r
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ei
	if 1 < uint64(r+-1) {
		goto ap
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto e
	}
	goto q
C:
	if f != 195 {
		goto aH
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = cb
aI:
	if B != 116 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eb
	Z = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Y
	cd = Fn10130(m, a+800, a+784)
	b = m.M
	if cd == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ed
	Fn10157(m, a+3680, a+768, 723208, 5708904)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if 1 < uint64(aa+-1) {
		goto aq
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto f
	}
	goto m
G:
	if f != 195 {
		goto aJ
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	A = b7
aK:
	if A != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = U
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d7
	V = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = U
	b9 = Fn10130(m, a+432, a+416)
	b = m.M
	if b9 != 0 {
		goto ar
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d9
	X = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = W
	ca = Fn10130(m, a+160, a+144)
	b = m.M
	if ca == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695064733940711424
	goto c
F:
	if f != 195 {
		goto aL
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	z = b3
aM:
	if z != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = S
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d0
	T = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	b5 = Fn10130(m, a+128, a+112)
	b = m.M
	if b5 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d2
	Fn10157(m, a+3680, a+96, 232304, 5708544)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if d3&4294967167 != 67 {
		goto aw
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = d5
	goto z
aL:
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	z = b4
	goto aM
aJ:
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	A = b8
	goto aK
aH:
	cc = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = cc
	goto aI
aF:
	cg = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = cg
	goto aG
aD:
	ck = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = ck
	goto aE
aB:
	cq = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = cq
	goto aC
az:
	cu = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = cu
	goto aA
ax:
	cz = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cz
	goto ay
au:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a))) = e0
	Fn9072(m, a+5760, a)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto av
y:
	av = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = av
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(K)
	L = e + K
	e7 = int64(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[6]))))
	jJ = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e9
	Fn10157(m, a+3600, a+272, 473728, 5708760)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aw
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aw
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fb
	Fn9878(m, a+3584, a+256, a+240)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ff
	Fn9870(m, a+3568, a+224, a+208, a+192)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if fg&4294967167 != 67 {
		goto aN
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fi
aO:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4695056556322979840
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = 0
	Fn10143(m, l0, 3, a+3120)
	b = m.M
	goto c
aP:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bO) != 1 {
		goto d
	}
	goto y
as:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e6
	Fn9872(m, a+3664, a+384)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	au = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if au != 1 {
		goto aP
	}
	bP = bO
	goto at
aN:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fk
	Fn9072(m, a+5760, a+176)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aO
al:
	fA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fB
	Fn10157(m, a+5760, a+1376, 444352, 5710344)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aI
	cW = Fn10129(m, a+1360, 206696, 8)
	b = m.M
	if cW == 0 {
		goto aQ
	}
	fC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fD
	Fn10157(m, a+3664, a+1344, 206696, 5710416)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if fE&4294967167 != 67 {
		goto aR
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fG
aS:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aL
	aM = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4695061229247397888
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4695061847722688512
	Fn10143(m, l0, 3, a+2320)
	b = m.M
	goto c
am:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fz
	Fn9072(m, a+5760, a+1392)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto an
aQ:
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fK
	Fn10157(m, a+5760, a+1312, 444352, 5710488)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aN
	c0 = Fn10129(m, a+1296, 244120, 5)
	b = m.M
	if c0 == 0 {
		goto aT
	}
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fM
	Fn10157(m, a+3664, a+1280, 137896, 5710560)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if fN&4294967167 != 67 {
		goto aU
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fP
aV:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4695061985161641984
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 0
	Fn10143(m, l0, 3, a+2272)
	b = m.M
	goto c
aR:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fI
	Fn9072(m, a+5760, a+1328)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aS
aT:
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fS = int64(*(*uint8)(unsafe.Add(b, uint32(N)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = fS
	jK = *(*float64)(unsafe.Add(b, uint32(N)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = jK
	fT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fU
	Fn10157(m, a+3648, a+1248, 444352, 5710632)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fY
	Fn9878(m, a+5760, a+1232, a+1216)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if s == 0 {
		goto A
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if s != 7 {
		goto aW
	}
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto A
	}
aW:
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = bQ
aX:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if f3&4294967167 != 67 {
		goto aY
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = f5
aZ:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = 4695062809795362816
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 0
	Fn10143(m, l0, 3, a+2224)
	b = m.M
	goto c
aU:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fR
	Fn9072(m, a+5760, a+1264)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aV
A:
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f0
	Fn10157(m, a+3616, a+1200, 444352, 5710704)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = f2
	goto aX
aY:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f7
	Fn9072(m, a+5760, a+1184)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aZ
v:
	bR = float64(793600)
	goto r
ah:
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gg
	c9 = Fn10149(m, a+1792, a+1776)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 1 {
		goto s
	}
	goto v
ad:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gs
	Fn9072(m, a+5760, a+1616)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ae
aa:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gF
	Fn9072(m, a+5760, a+1680)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ab
Y:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gT
	Fn9072(m, a+5760, a+288)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto Z
o:
	gZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g0
	Fn10157(m, a+5760, a+1056, 747848, 5709624)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bn
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = g1
	if bn&4294967167 != 67 {
		goto a0
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = g3
a1:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = g9
	Fn10157(m, a+3648, a+1024, 760432, 5709696)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if ha&4294967167 != 67 {
		goto a2
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hc
a3:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if hh&4294967167 != 67 {
		goto a4
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hj
a5:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hp
	Fn10157(m, a+3600, a+976, 725136, 5709768)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hr
	Fn9896(m, a+3584, a+960)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if hs&4294967167 != 67 {
		goto a6
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hu
a7:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hA
	Fn10157(m, a+3552, a+928, 760424, 5709840)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if hB&4294967167 != 67 {
		goto a8
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hD
a9:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4695059236382572544
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hH
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = g
	t = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = t
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = t
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = g
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bq
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hN
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bq
	Fn10143(m, l0, 11, a+2576)
	b = m.M
	goto c
R:
	if bm == 0 {
		goto p
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gY
	dn = Fn10003(m, a+1072)
	b = m.M
	if dn == 0 {
		goto p
	}
	goto o
a0:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = g5
	Fn9072(m, a+5760, a+1040)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a1
a2:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = he
	Fn9072(m, a+5760, a+1008)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a3
a4:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hl
	Fn9072(m, a+5760, a+992)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto a5
a6:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hw
	Fn9072(m, a+5760, a+944)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto a7
a8:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hF
	Fn9072(m, a+5760, a+912)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto a9
S:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hU
	Fn9072(m, a+5760, a+880)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto T
U:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = h1
	Fn9072(m, a+5760, a+864)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto V
W:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ic
	Fn9072(m, a+5760, a+816)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto X
i:
	in = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = in
	io = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = io
	Fn10157(m, a+5760, a+688, 747848, 5709048)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = h
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ip
	if h == 0 {
		goto ba
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	if h != 7 {
		p = h
		w = v
		goto B
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		p = h
		w = v
		goto B
	}
ba:
	p = 67
	w = float64(792976)
B:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = p
	if p&4294967167 != 67 {
		goto bb
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ir
bc:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ix
	Fn10157(m, a+3632, a+656, 760432, 5709120)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if iy&4294967167 != 67 {
		goto bd
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iA
be:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if iF&4294967167 != 67 {
		goto bf
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iH
bg:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iN
	Fn10157(m, a+3584, a+608, 724936, 5709192)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iP
	Fn9896(m, a+3568, a+592)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if iQ&4294967167 != 67 {
		goto bh
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iS
bi:
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iY
	Fn10157(m, a+3504, a+560, 760424, 5709264)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if iZ&4294967167 != 67 {
		goto bj
	}
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = i1
bk:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4695058274309898240
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = i5
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = i
	u = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = u
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = u
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = i
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bD
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bD
	Fn10143(m, l0, 11, a+2864)
	b = m.M
	goto c
K:
	if bA == 0 {
		goto j
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = im
	dG = Fn10003(m, a+704)
	b = m.M
	if dG == 0 {
		goto j
	}
	goto i
bb:
	is = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = it
	Fn9072(m, a+5760, a+672)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bc
bd:
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iC
	Fn9072(m, a+5760, a+640)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto be
bf:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iJ
	Fn9072(m, a+5760, a+624)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto bg
bh:
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iU
	Fn9072(m, a+5760, a+576)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bi
bj:
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = i3
	Fn9072(m, a+5760, a+544)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto bk
M:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ji
	Fn9072(m, a+5760, a+512)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto N
O:
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jp
	Fn9072(m, a+5760, a+496)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto P
Q:
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jA
	Fn9072(m, a+5760, a+448)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bN, a, bO, bP, bQ, f, e, d, bR, bS, bT, B, bU, bV, bW, bX int32
	var C, bY, bZ, b0, b1, D, b2, b3, b4, b5, E, b6, b7, b8, b9, F int32
	var ca, cb, cc, cd, ce, cf, G, H, cg, ch, ci, cj, I, ck, cl, cm int32
	var cn, co, J, cp, cq, cr, K, cs, ct, cu, cv, cw, cx, cy, L, N int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, O, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var P, Q, c4, c5, c6, R, S, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var c, dM, dN, T, dO, dP, U, dQ, dR, dS, dT, dU, V, dV, dW, W int64
	var X, dX, dY, Y, Z, dZ, d0, aa, d1, d2, ab, ac, d3, d4, ad, d5 int64
	var d6, s, d7, ae, d8, d9, af, ea, eb, ag, ah, ec, ed, ee, ef, eg int64
	var ai, eh, ei, aj, ej, ek, ak, el, em, en, al, eo, ep, am, eq, er int64
	var an, es, ao, et, eu, ap, ev, ew, aq, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, k, eH, eI, eJ, eK, eL, eM, eN, eO, eP, ar, as, at int64
	var eQ, eR, eS, eT, eU, eV, au, av, eW, eX, eY, aw, ax, eZ, e0, l int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, ay, az, fa, fb, fc, fd, fe int64
	var ff, aA, aB, fg, fh, aC, aD, fi, fj, fk, fl, fm, fn, fo, aE, aF int64
	var fp, fq, aG, aH, fr, fs, ft, fu, fv, fw, fx, aI, aJ, fy, fz, aK int64
	var aL, fA, fB, fC, fD, fE, fF, fG, aM, aN, fH, fI, fJ, fK, fL, fM int64
	var fN, t, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aO, aP, fX, fY, aQ int64
	var aR, fZ, f0, aS, f1, f2, f3, f4, f5, f6, f7, aT, aU, aV, f8, f9 int64
	var aW, ga, gb, aX, gc, gd, ge, gf, gg, aY, aZ, u, gh, a0, gi, gj int64
	var gk, n, a1, a2, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, a3 int64
	var gx, a4, gy, gz, gA, o, a5, a6, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, a7, a8, a9, gK, gL, gM, ba, bb, bc, gN, gO, gP, gQ, bd, gR int64
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, g, v, hy, hz, hA, hB int64
	var hC, be, hD, hE, hF, hG, bf, hH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bg, bh int64
	var bi, h4, h5, h6, h7, bj, bk, bl, h8, h9, ia, bm, bn, bo, ib, ic int64
	var id, ie, h, ig, p, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, q, iQ, iR, iS, iT, bp, bq, iU int64
	var iV, i, w, iW, iX, iY, iZ, br, i0, i1, i2, i3, j, i4, r, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, bs, bt, bu, jr, js, jt, ju, bv, bw int64
	var jv, bx, by, bz, bA, jw, jx, jy, bB, bC, bD, jz, jA, bE, jB, bF float64
	var jC, jD, jE, bG, bH, bI, jF, bJ, bK, bL, x, y, bM, z, A float64
	bN = m.G0
	a = bN - 5776
	m.G0 = a
	if 33030144 <= uint32(a+3712) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bO-(a+3712)) < 131073 {
		goto g
	}
	Fn8678(m, a+3712)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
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
	dM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dN
	Fn10157(m, a+3696, a+1936, 125304, 5759808)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3704))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	jv = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	d = e + base.I32_trunc_sat_f64_u(jv)
	bR = *(*int32)(unsafe.Add(b, uint32(d)))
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
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695347789465387008
c:
	m.G0 = a + 5776
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bJ
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bl
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ia
	Fn10157(m, a+5760, a+736, 747848, 5760312)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bm
	Fn4949(m, a+3520, l1, a+720)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if 1 < uint64(bo+-1) {
		goto L
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto i
	}
j:
	i2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i3
	Fn10157(m, a+5760, a+528, 747848, 5760672)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = j
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = i4
	if j == 0 {
		goto M
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	if j != 7 {
		r = j
		A = z
		goto k
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		r = j
		A = z
		goto k
	}
M:
	r = 67
	A = float64(825928)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = r
	if r&4294967167 != 67 {
		goto N
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = i6
O:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if jb&4294967167 != 67 {
		goto P
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jd
Q:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jj
	Fn10157(m, a+3616, a+480, 724936, 5760744)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jl
	Fn9896(m, a+3600, a+464)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if jm&4294967167 != 67 {
		goto R
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = jo
l:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bt
	bu = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4695341261115097088
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = js
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 4695342085748817920
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ju
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bv
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bw
	Fn10143(m, l0, 7, a+2752)
	b = m.M
	goto c
m:
	bJ = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bG
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a9
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gM
	Fn10157(m, a+5760, a+1104, 747848, 5760888)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ba
	Fn4949(m, a+3472, l1, a+1088)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if 1 < uint64(bc+-1) {
		goto S
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto o
	}
p:
	hF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hG
	Fn10157(m, a+5760, a+896, 747848, 5761248)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bf
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = hH
	if bf&4294967167 != 67 {
		goto T
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hJ
U:
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if hO&4294967167 != 67 {
		goto V
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hQ
W:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hW
	Fn10157(m, a+3632, a+848, 725136, 5761320)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hY
	Fn9896(m, a+3616, a+832)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if hZ&4294967167 != 67 {
		goto X
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = h1
Y:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bh
	bi = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4695342223187771392
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = h5
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4695342085748817920
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = h7
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bj
	bk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bk
	Fn10143(m, l0, 7, a+2464)
	b = m.M
	goto c
q:
	bG = float64(127448)
	goto n
d:
	a4 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = a4
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(R)
	S = e + R
	gy = int64(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[4]))))
	jE = *(*float64)(unsafe.Add(b, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = jE
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gA
	Fn10157(m, a+3632, a+368, 473728, 5760168)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = o
	a5 = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gE
	Fn9876(m, a+3616, a+352, a+336, a+320, a+304)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gH
aa:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 4695340573920329728
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = 0
	Fn10143(m, l0, 3, a+3056)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = u
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = gh
	a0 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = a0
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(P)
	Q = e + P
	gi = int64(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = gi
	jC = *(*float64)(unsafe.Add(b, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = jC
	gj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gk
	Fn10157(m, a+3568, a+1760, 212688, 5762256)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = n
	a1 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = a1
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gp
	Fn9876(m, a+3552, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if gq&4294967167 != 67 {
		goto ab
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gs
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4695346964831666176
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = gw
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 0
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = gx
	jD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 4691705451039948800
	Fn10143(m, l0, 5, a+2048)
	b = m.M
	goto c
s:
	u = 67
	bF = float64(826560)
	goto r
ad:
	ga = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gb
	Fn10157(m, a+5760, a+1632, 747848, 5762400)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aX
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = gc
	if aX&4294967167 != 67 {
		goto ae
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ge
af:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4695348270501724160
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 0
	Fn10143(m, l0, 3, a+1952)
	b = m.M
	goto c
ag:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = aV
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = f9
	aW = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aV
	c1 = Fn10130(m, a+1664, a+1648)
	b = m.M
	if c1 != 0 {
		goto ad
	}
	goto b
t:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4695347377148526592
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 0
	Fn10143(m, l0, 3, a+2000)
	b = m.M
	goto c
ah:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = f7
	Fn9072(m, a+5760, a+1872)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 4607182418800017408
	aS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = aS
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if f1 != aS {
		goto ai
	}
	jB = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	if base.F64_gt(jB, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = f0
	Fn9872(m, a+3664, a+1808)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4695346208917422080
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 0
	Fn10143(m, l0, 3, a+2176)
	b = m.M
	goto c
ak:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fY
	Fn9072(m, a+5760, a+1552)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto w
al:
	fg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fh
	Fn10157(m, a+5760, a+1440, 444352, 5761536)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aC
	cH = Fn10129(m, a+1424, 722592, 9)
	b = m.M
	if cH == 0 {
		goto am
	}
	fi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fj
	Fn10157(m, a+3664, a+1408, 722640, 5761608)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if fk&4294967167 != 67 {
		goto an
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fm
ao:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4695343528857829376
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2368)
	b = m.M
	goto c
x:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4695342772943585280
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2416)
	b = m.M
	goto c
ap:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ff
	Fn9072(m, a+5760, a+1456)
	b = m.M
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
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fd
	cE = Fn10003(m, a+1120)
	b = m.M
	if cE != 0 {
		goto q
	}
	goto e
f:
	bJ = float64(127440)
	goto h
ar:
	if ab == 0 {
		goto f
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fb
	cD = Fn10003(m, a+752)
	b = m.M
	if cD != 0 {
		goto m
	}
	goto f
as:
	eS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eT
	Fn10157(m, a+3680, a+400, 473728, 5760024)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, uint32(a)+3688))
	if cw != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	jy = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	cx = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jy))))
	bB = base.F64_convert_i32_u(cx)
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = bB
	bD = bB
au:
	if base.F64_eq(bD, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(l1)
	K = e + l1
	eE = int64(*(*uint8)(unsafe.Add(b, uint32(K)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = eE
	jx = *(*float64)(unsafe.Add(b, uint32(K)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = jx
	eF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eG
	Fn10157(m, a+3616, a+64, 45304, 5759952)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eK
	Fn9870(m, a+3600, a+48, a+32, a+16)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if eL&4294967167 != 67 {
		goto av
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eN
aw:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = as
	at = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4695339611847655424
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = eR
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4695340299042422784
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	Fn10143(m, l0, 5, a+3216)
	b = m.M
	goto c
ax:
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eB
	Fn9072(m, a+5760, a+80)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	J = cn
az:
	if J != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ao
	et = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eu
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ao
	cp = Fn10130(m, a+1920, a+1904)
	b = m.M
	if cp == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ew
	Fn10157(m, a+5760, a+1888, 747848, 5762328)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aq
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ex
	if aq&4294967167 != 67 {
		goto ah
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ez
	goto t
K:
	if f != 195 {
		goto aA
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = ci
aB:
	if I != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = al
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ep
	am = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = al
	ck = Fn10130(m, a+1856, a+1840)
	b = m.M
	if ck == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = er
	Fn10157(m, a+5760, a+1824, 212688, 5762184)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = an
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = es
	if base.I32_wrap_i64(an) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	jw = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	cm = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jw))))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(cm)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = ce
aD:
	H = G & 65535
	if H == 105 {
		goto ag
	}
	if H != 110 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ai
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ei
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ai
	cg = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cg == 0 {
		goto b
	}
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ek
	Fn10157(m, a+5760, a+1568, 748272, 5762112)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ak
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = el
	if ak&4294967167 != 67 {
		goto ak
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = en
	goto w
I:
	if f != 195 {
		goto aE
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = b8
aF:
	if F != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ae
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d9
	af = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ae
	ca = Fn10130(m, a+1536, a+1520)
	b = m.M
	if ca == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eb
	Fn10157(m, a+5760, a+1504, 444352, 5761392)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ag
	cc = Fn10129(m, a+1488, 726216, 11)
	b = m.M
	if cc == 0 {
		goto al
	}
	ec = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ed
	Fn10157(m, a+3664, a+1472, 142880, 5761464)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if ee&4294967167 != 67 {
		goto ap
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = eg
	goto x
E:
	if f != 195 {
		goto aG
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = b4
aH:
	if E != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ac
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d4
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ac
	b6 = Fn10130(m, a+1168, a+1152)
	b = m.M
	if b6 == 0 {
		goto b
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d6
	Fn10157(m, a+5760, a+1136, 723208, 5760816)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = s
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = d7
	if 1 < uint64(s+-1) {
		goto aq
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = b0
aJ:
	if D != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = Z
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d0
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Z
	b2 = Fn10130(m, a+800, a+784)
	b = m.M
	if b2 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d2
	Fn10157(m, a+3680, a+768, 723208, 5760240)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if 1 < uint64(ab+-1) {
		goto ar
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = bW
aL:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = V
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dW
	W = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = V
	bY = Fn10130(m, a+432, a+416)
	b = m.M
	if bY != 0 {
		goto as
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = X
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dY
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	bZ = Fn10130(m, a+160, a+144)
	b = m.M
	if bZ == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695347789465387008
	goto c
G:
	if f != 195 {
		goto aM
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = bS
aN:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = T
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dP
	U = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	bU = Fn10130(m, a+128, a+112)
	b = m.M
	if bU == 0 {
		goto b
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dR
	Fn10157(m, a+3680, a+96, 232304, 5759880)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if dS&4294967167 != 67 {
		goto ax
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = dU
	goto z
aM:
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = bT
	goto aN
aK:
	bX = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = bX
	goto aL
aI:
	b1 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = b1
	goto aJ
aG:
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = b5
	goto aH
aE:
	b9 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = b9
	goto aF
aC:
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = cf
	goto aD
aA:
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cj
	goto aB
ay:
	co = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	J = co
	goto az
av:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a))) = eP
	Fn9072(m, a+5760, a)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aw
y:
	av = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = av
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(L)
	N = e + L
	eW = int64(*(*uint8)(unsafe.Add(b, uint32(N)+uint32(_consts[6]))))
	jz = *(*float64)(unsafe.Add(b, uint32(N)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eY
	Fn10157(m, a+3600, a+272, 473728, 5760096)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aw
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e0
	Fn9878(m, a+3584, a+256, a+240)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e4
	Fn9870(m, a+3568, a+224, a+208, a+192)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if e5&4294967167 != 67 {
		goto aO
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = e7
aP:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4695339611847655424
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 0
	Fn10143(m, l0, 3, a+3136)
	b = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bC) != 1 {
		goto d
	}
	goto y
at:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eV
	Fn9872(m, a+3664, a+384)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	au = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if au != 1 {
		goto aQ
	}
	bD = bC
	goto au
aO:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e9
	Fn9072(m, a+5760, a+176)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aP
am:
	fp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fq
	Fn10157(m, a+5760, a+1376, 444352, 5761680)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aG
	cL = Fn10129(m, a+1360, 206696, 8)
	b = m.M
	if cL == 0 {
		goto aR
	}
	fr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fs
	Fn10157(m, a+3664, a+1344, 206696, 5761752)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if ft&4294967167 != 67 {
		goto aS
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fv
aT:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4695344353491550208
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2320)
	b = m.M
	goto c
an:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fo
	Fn9072(m, a+5760, a+1392)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ao
aR:
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fz
	Fn10157(m, a+5760, a+1312, 444352, 5761824)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aK
	cP = Fn10129(m, a+1296, 244120, 5)
	b = m.M
	if cP == 0 {
		goto aU
	}
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fB
	Fn10157(m, a+3664, a+1280, 137896, 5761896)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if fC&4294967167 != 67 {
		goto aV
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fE
aW:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4695345040686317568
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 0
	Fn10143(m, l0, 3, a+2272)
	b = m.M
	goto c
aS:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fx
	Fn9072(m, a+5760, a+1328)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(l1)
	O = e + l1
	fH = int64(*(*uint8)(unsafe.Add(b, uint32(O)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = fH
	jA = *(*float64)(unsafe.Add(b, uint32(O)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = jA
	fI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fJ
	Fn10157(m, a+3648, a+1248, 444352, 5761968)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fN
	Fn9878(m, a+5760, a+1232, a+1216)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if t == 0 {
		goto A
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if t != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = bE
aY:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if fS&4294967167 != 67 {
		goto aZ
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = fU
a0:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = 4695345934039515136
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 0
	Fn10143(m, l0, 3, a+2224)
	b = m.M
	goto c
aV:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fG
	Fn9072(m, a+5760, a+1264)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aW
A:
	fO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fP
	Fn10157(m, a+3616, a+1200, 444352, 5762040)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = fR
	goto aY
aZ:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fW
	Fn9072(m, a+5760, a+1184)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a0
v:
	u = 195
	bF = float64(0)
	goto r
ai:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = f5
	cY = Fn10149(m, a+1792, a+1776)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 1 {
		goto s
	}
	goto v
ae:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gg
	Fn9072(m, a+5760, a+1616)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto af
ab:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gu
	Fn9072(m, a+5760, a+1680)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gJ
	Fn9072(m, a+5760, a+288)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gQ
	Fn10157(m, a+5760, a+1056, 747848, 5760960)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bd
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = gR
	if bd&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gZ
	Fn10157(m, a+3648, a+1024, 760432, 5761032)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if g0&4294967167 != 67 {
		goto a3
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = g2
a4:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if g7&4294967167 != 67 {
		goto a5
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = g9
a6:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hf
	Fn10157(m, a+3600, a+976, 725136, 5761104)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hh
	Fn9896(m, a+3584, a+960)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = hk
a8:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hq
	Fn10157(m, a+3552, a+928, 760424, 5761176)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if hr&4294967167 != 67 {
		goto a9
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ht
ba:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4695342223187771392
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hx
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = g
	v = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = v
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = v
	jF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = g
	be = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = be
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hA
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = jF
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = v
	Fn10143(m, l0, 11, a+2576)
	b = m.M
	goto c
S:
	if bc == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gO
	dc = Fn10003(m, a+1072)
	b = m.M
	if dc == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gV
	Fn9072(m, a+5760, a+1040)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto a2
a3:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g4
	Fn9072(m, a+5760, a+1008)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto a4
a5:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hb
	Fn9072(m, a+5760, a+992)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hm
	Fn9072(m, a+5760, a+944)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a8
a9:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hv
	Fn9072(m, a+5760, a+912)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ba
T:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hL
	Fn9072(m, a+5760, a+880)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto U
V:
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hS
	Fn9072(m, a+5760, a+864)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto W
X:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = h3
	Fn9072(m, a+5760, a+816)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto Y
i:
	id = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ie
	Fn10157(m, a+5760, a+688, 747848, 5760384)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = h
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ig
	if h == 0 {
		goto bb
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	if h != 7 {
		p = h
		y = x
		goto B
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = h
		y = x
		goto B
	}
bb:
	p = 67
	y = float64(825928)
B:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = p
	if p&4294967167 != 67 {
		goto bc
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ii
bd:
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = io
	Fn10157(m, a+3632, a+656, 760432, 5760456)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if ip&4294967167 != 67 {
		goto be
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = ir
bf:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if iw&4294967167 != 67 {
		goto bg
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iy
bh:
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iE
	Fn10157(m, a+3584, a+608, 724936, 5760528)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iG
	Fn9896(m, a+3568, a+592)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if iH&4294967167 != 67 {
		goto bi
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = iJ
bj:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iP
	Fn10157(m, a+5760, a+560, 760424, 5760600)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	if q == 0 {
		goto bk
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	if q != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bM) != 0 {
		goto C
	}
bk:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 4695331983985737728
bl:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = iR
bm:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4695341261115097088
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = iV
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = i
	w = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = w
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = iX
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = w
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = i
	br = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = br
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = br
	Fn10143(m, l0, 11, a+2864)
	b = m.M
	goto c
L:
	if bo == 0 {
		goto j
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ic
	dv = Fn10003(m, a+704)
	b = m.M
	if dv == 0 {
		goto j
	}
	goto i
bc:
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ik
	Fn9072(m, a+5760, a+672)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bd
be:
	is = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = it
	Fn9072(m, a+5760, a+640)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bf
bg:
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iA
	Fn9072(m, a+5760, a+624)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bh
bi:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iL
	Fn9072(m, a+5760, a+576)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto bj
bn:
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iT
	Fn9072(m, a+3040, a+544)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bm
C:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = q
	if q&4294967167 != 67 {
		goto bn
	}
	goto bl
N:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = i8
	Fn9072(m, a+5760, a+512)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto O
P:
	je = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jf
	Fn9072(m, a+5760, a+496)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto Q
R:
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jq
	Fn9072(m, a+5760, a+448)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, b, bt, bu, bv, c, e, V, f, bw, g, E, bx, W, X, Y int32
	var by, bz, bA, Z, h, bB, i, F, bC, aa, ab, ac, bD, bE, ad, j int32
	var bF, k, G, bG, ae, af, ag, bH, bI, bJ, ah, l, bK, n, H, bL int32
	var ai, aj, ak, bM, bN, bO, al, o, bP, p, I, bQ, am, an, ao, bR int32
	var bS, bT, ap, q, bU, r, J, bV, aq, ar, as, bW, bX, bY, bZ, at int32
	var s, b0, t, K, b1, au, av, aw, b2, b3, L, b4, b5, b6, b7, u int32
	var b8, v, N, b9, ax, ay, az, ca, cb, aA, w, cc, x, O, cd, aB int32
	var aC, aD, ce, cf, cg, ch, ci, aE, y, cj, z, P, ck, aF, aG, aH int32
	var cl, cm, aI, A, cn, B, Q, co, aJ, aK, aL, cp, cq, cr, cs, ct int32
	var aM, C, cu, D, R, cv, aN, aO, aP, cw, cx, cy, cz, cA, cB int32
	var d, aQ, cC, cD, cE, cF, aR, aS, cG, cH, cI, cJ, cK, cL, aT, aU int64
	var cM, cN, cO, cP, cQ, cR, aV, aW, S, cS, cT, cU, cV, cW, cX, cY int64
	var aX, aY, cZ, c0, aZ, c1, c2, c3, c4, c5, c6, c7, c8, T, U, a0 int64
	var a1, c9, da, a2, db, dc, dd, de, df, dg, dh, di, dj, dk, a3, a4 int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var a5, a6, a7, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, a8, a9, ba, bb, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, bc, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, bd, be, bf, bg, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, bh, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, bi, bj, bk, bl, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, bm, bn, eX, eY, bo, bp, eZ, e0, bq float64
	var br, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe float64
	bs = m.G0
	b = bs - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bt-(b+1120)) < 131073 {
		goto e
	}
	Fn8678(m, b+1120)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	bv = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	V = c + e
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(V)+8)) = eQ
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto u
	}
	f = 0
v:
	if f == 0 {
		g = bv
		goto w
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bw
w:
	if g == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(E)>>16) != g {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	W = c + bx
	X = E & 65535
	Y = X << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cD
	eS = *(*float64)(unsafe.Add(a, uint32(W+Y+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eS
x:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	Fn10157(m, b+1088, b+848, 263400, 3529104)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cH
	Fn5125(m, b+976, b+832)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Z = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cI == 7 {
		goto y
	}
	h = Z
z:
	if h == 0 {
		i = Z
		goto A
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bB
A:
	if i == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(F)>>16) != i {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aa = c + bC
	ab = F & 65535
	ac = ab << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cJ
	eU = *(*float64)(unsafe.Add(a, uint32(aa+ac+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eU
B:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	Fn9881(m, b+1072, b+800, b+784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ad = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto C
	}
	j = ad
D:
	if j == 0 {
		k = ad
		goto E
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bF
E:
	if k == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(G)>>16) != k {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ae = c + bG
	af = G & 65535
	ag = af << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cP
	eW = *(*float64)(unsafe.Add(a, uint32(ae+ag+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eW
F:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	Fn10157(m, b+976, b+752, 263512, 3529320)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	cS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cS
	if 1 < uint64(S+-1) {
		goto G
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto c
	}
b:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
H:
	m.G0 = b + 3168
	return
a:
	return
u:
	f = base.I32_trunc_sat_f64_u(eR)
	goto v
f:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cF
	Fn9162(m, b+976, b+864, 245536, 3529032)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto x
y:
	h = base.I32_trunc_sat_f64_u(eT)
	goto z
g:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cL
	Fn9162(m, b+976, b+816, 307616, 3529176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto B
C:
	j = base.I32_trunc_sat_f64_u(eV)
	goto D
h:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	Fn9162(m, b+976, b+768, 245536, 3529248)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto F
I:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dg
	ap = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto M
	}
	q = ap
N:
	if q == 0 {
		r = ap
		goto O
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bU
O:
	if r == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[17])))
	if int32(uint32(J)>>16) != r {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aq = c + bV
	ar = J & 65535
	as = ar << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = di
	e2 = *(*float64)(unsafe.Add(a, uint32(aq+as+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e2
P:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dl
	Fn9870(m, b+1008, b+560, b+544, b+528)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bY == 0 {
		goto L
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	Fn9166(m, b+1104, b+512, 172760, b+496, 3529608, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dw
	at = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto Q
	}
	s = at
R:
	if s == 0 {
		t = at
		goto S
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b0
S:
	if t == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[18])))
	if int32(uint32(K)>>16) != t {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	au = c + b1
	av = K & 65535
	aw = av << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dy
	e4 = *(*float64)(unsafe.Add(a, uint32(au+aw+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e4
T:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	b3 = 0
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	b4 = Fn10113(m, L+2290, e)
	a = m.M
	a7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(b4)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	Fn9870(m, b+992, b+464, b+448, b+432)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if b6 == 0 {
		goto K
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dJ
	Fn9166(m, b+976, b+416, 172776, b+400, 3529824, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dL
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dM == 7 {
		goto U
	}
	u = 0
V:
	if u == 0 {
		v = b3
		goto W
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b8
W:
	if v == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[20])))
	if int32(uint32(N)>>16) != v {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ax = c + b9
	ay = N & 65535
	az = ay << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dN
	e6 = *(*float64)(unsafe.Add(a, uint32(ax+az+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e6
X:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a9
	ba = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	Fn9870(m, b+976, b+368, b+352, b+336)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dV
	aA = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dW == 7 {
		goto Y
	}
	w = aA
Z:
	if w == 0 {
		x = aA
		goto aa
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cc
aa:
	if x == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[21])))
	if int32(uint32(O)>>16) != x {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aB = c + cd
	aC = O & 65535
	aD = aC << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dX
	e8 = *(*float64)(unsafe.Add(a, uint32(aB+aD+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e8
ab:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d1
	cf = Fn10113(m, L+2291, e)
	a = m.M
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(cf)
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	Fn9870(m, b+976, b+304, b+288, b+272)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d8
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if ch == 0 {
		goto J
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ec
	Fn9166(m, b+976, b+256, 172792, b+240, 3530112, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ee
	aE = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ef == 7 {
		goto ac
	}
	y = aE
ad:
	if y == 0 {
		z = aE
		goto ae
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cj
ae:
	if z == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[22])))
	if int32(uint32(P)>>16) != z {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aF = c + ck
	aG = P & 65535
	aH = aG << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eg
	fa = *(*float64)(unsafe.Add(a, uint32(aF+aH+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fa
af:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = be
	bf = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ej
	Fn9870(m, b+976, b+208, b+192, b+176)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eo
	aI = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ep == 7 {
		goto ag
	}
	A = aI
ah:
	if A == 0 {
		B = aI
		goto ai
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cn
ai:
	if B == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[23])))
	if int32(uint32(Q)>>16) != B {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aJ = c + co
	aK = Q & 65535
	aL = aK << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eq
	fc = *(*float64)(unsafe.Add(a, uint32(aJ+aL+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fc
aj:
	et = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eu
	cq = Fn10113(m, L+2292, e)
	a = m.M
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(cq)
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ex
	Fn9870(m, b+976, b+144, b+128, b+112)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eB
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cs == 0 {
		goto I
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eF
	Fn9166(m, b+976, b+96, 172808, b+80, 3530400, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eH
	aM = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eI == 7 {
		goto ak
	}
	C = aM
al:
	if C == 0 {
		D = aM
		goto am
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cu
am:
	if D == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[24])))
	if int32(uint32(R)>>16) != D {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aN = c + cv
	aO = R & 65535
	aP = aO << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eJ
	fe = *(*float64)(unsafe.Add(a, uint32(aN+aP+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fe
q:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	bl = 4682174609372479488
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eM
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto H
c:
	ah = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto an
	}
	l = ah
ao:
	if l == 0 {
		n = ah
		goto ap
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bK
ap:
	if n == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[25])))
	if int32(uint32(H)>>16) != n {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ai = c + bL
	aj = H & 65535
	ak = aj << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cW
	eY = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eY
aq:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	Fn9881(m, b+960, b+704, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aZ+-1) {
		goto ar
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto d
	}
	goto b
G:
	if S == 0 {
		goto c
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	bJ = Fn10003(m, b+736)
	a = m.M
	if bJ != 0 {
		goto b
	}
	goto c
an:
	l = base.I32_trunc_sat_f64_u(eX)
	goto ao
r:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cY
	Fn9162(m, b+976, b+720, 267976, 3529392)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aq
d:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c4
	al = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto as
	}
	o = al
at:
	if o == 0 {
		p = al
		goto au
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bP
au:
	if p == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[26])))
	if int32(uint32(I)>>16) != p {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	am = c + bQ
	an = I & 65535
	ao = an << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c6
	e0 = *(*float64)(unsafe.Add(a, uint32(am+ao+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e0
av:
	T = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	a0 = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c9
	Fn9870(m, b+944, b+640, b+624, b+608)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(a2+-1) {
		goto aw
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto b
	}
	goto i
ar:
	if aZ == 0 {
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	bO = Fn10003(m, b+672)
	a = m.M
	if bO != 0 {
		goto b
	}
	goto d
as:
	o = base.I32_trunc_sat_f64_u(eZ)
	goto at
s:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	Fn9162(m, b+976, b+656, 264544, 3529464)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto av
aw:
	if a2 == 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dc
	bT = Fn10003(m, b+592)
	a = m.M
	if bT != 0 {
		goto i
	}
	goto b
M:
	q = base.I32_trunc_sat_f64_u(e1)
	goto N
j:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	Fn9162(m, b+976, b+576, 244376, 3529536)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto P
Q:
	s = base.I32_trunc_sat_f64_u(e3)
	goto R
k:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	Fn9162(m, b+976, b+480, 307200, 3529680)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto T
U:
	u = base.I32_trunc_sat_f64_u(e5)
	goto V
l:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	Fn9162(m, b+976, b+384, 268080, 3529896)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto X
Y:
	w = base.I32_trunc_sat_f64_u(e7)
	goto Z
m:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dZ
	Fn9162(m, b+976, b+320, 306832, 3529968)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ab
ac:
	y = base.I32_trunc_sat_f64_u(e9)
	goto ad
n:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ei
	Fn9162(m, b+976, b+224, 268080, 3530184)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto af
ag:
	A = base.I32_trunc_sat_f64_u(fb)
	goto ah
o:
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	Fn9162(m, b+976, b+160, 306832, 3530256)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aj
ak:
	C = base.I32_trunc_sat_f64_u(fd)
	goto al
p:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eL
	Fn9162(m, b+976, b+64, 245008, 3530472)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d7, b, d8, d9, ea, eb, c, j, d, ec, n, B, ed, f, aW, ee int32
	var ef, eg, eh, ei, ej, i, aX, ao, ek, el, em, aY, en, aZ, ap, eo int32
	var ep, eq, er, es, aq, a0, C, et, D, ar, eu, a1, a2, a3, ev, ew int32
	var E, a4, ex, o, ey, F, as, ez, a5, a6, a7, a8, eA, eB, G, eC int32
	var H, eD, I, at, eE, a9, ba, bb, eF, eG, bc, eH, eI, au, bd, J int32
	var eJ, K, av, eK, be, bf, bg, eL, eM, bh, eN, eO, bi, h, eP, bj int32
	var eQ, eR, eS, bk, p, eT, L, aw, eU, bl, bm, bn, bo, eV, bp, N int32
	var eW, O, ax, eX, bq, br, bs, eY, ay, bt, P, eZ, Q, az, e0, bu int32
	var bv, bw, e1, e2, bx, e3, e4, aA, by, R, e5, S, aB, e6, bz, bA int32
	var bB, e7, bC, bD, e8, e9, bE, k, bF, fa, fb, aC, q, T, aD, fc int32
	var fd, r, fe, U, aE, ff, bG, bH, bI, bJ, fg, bK, V, fh, W, aF int32
	var fi, bL, bM, bN, fj, fk, fl, bO, s, fm, bP, fn, fo, t, X, aG int32
	var fp, fq, u, fr, Y, aH, fs, bQ, bR, bS, bT, ft, bU, Z, fu, aa int32
	var aI, fv, bV, bW, bX, fw, aJ, bY, ab, fx, ac, aK, fy, bZ, b0, b1 int32
	var fz, fA, b2, fB, fC, fD, b3, l, fE, b4, fF, fG, v, ad, aL, fH int32
	var fI, w, fJ, ae, aM, fK, b5, b6, b7, b8, fL, b9, ca, x, af, fM int32
	var g, cb, fN, fO, fP, fQ, fR, fS, cc, fT, fU, y, fV, ag, aN, fW int32
	var cd, ce, cf, cg, fX, ch, ah, fY, ai, aO, fZ, ci, cj, ck, f0, f1 int32
	var f2, cl, z, f3, aj, aP, f4, cm, cn, co, cp, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, aQ, ak, cq, gf, A, gg, al, aR, gh, cr, cs int32
	var ct, cu, gi, cv, am, gj, an, aS, gk, cw, cx, cy, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var e, cz, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, cA, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, cB, cC, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, cD, cE, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, cF, hG, cG, hH, hI, hJ, hK, hL, aT, cH, hM int64
	var hN, hO, cI, hP, hQ, hR, hS, hT, hU, cJ, hV, hW, cK, cL, hX, hY int64
	var hZ, h0, cM, cN, cO, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, cP int64
	var cQ, cR, ib, ic, id, ie, ig, ih, ii, ij, ik, cS, il, im, in, io int64
	var cT, ip, iq, ir, is, cU, it, iu, iv, iw, cV, cW, cX, ix, iy, iz int64
	var iA, cY, cZ, iB, iC, iD, c0, c1, c2, iE, iF, iG, iH, iI, iJ, iK int64
	var iL, iM, iN, c3, c4, c5, iO, iP, iQ, iR, iS, iT, iU, iV, iW, c6 int64
	var iX, iY, iZ, i0, i1, i2, i3, c7, i4, i5, i6, i7, c8, i8, i9, ja int64
	var jb, c9, jc, jd, da, db, dc, je, jf, jg, jh, dd, de, ji, jj, df int64
	var jk, jl, jm, jn, jo, jp, jq, dg, jr, js, jt, ju, jv, jw, dh, jx int64
	var jy, jz, jA, di, jB, jC, dj, dk, dl, jD, jE, jF, jG, dm, dn, jH int64
	var jI, jJ, do, dp, dq, jK, dr, ds, jL, jM, jN, jO, jP, jQ, jR, dt int64
	var jS, jT, jU, jV, jW, jX, jY, du, jZ, j0, j1, j2, j3, j4, dv, j5 int64
	var j6, j7, j8, j9, ka, dw, kb, kc, dx, kd, ke, kf, kg, kh, dy, ki int64
	var kj, kk, kl, km, kn, ko, kp, dz, dA, kq, kr, ks, dB, kt, ku, kv int64
	var kw, dC, kx, ky, kz, kA, aU, aV, dD, dE, kB, kC, kD, kE, dF, kF int64
	var dG, kG, kH, kI, kJ, kK, kL, dH, dI, kM, kN, kO, kP, kQ, dJ, dK int64
	var dL, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, dM, k8, k9, la, dN, lb, lc, ld, le, lf, lg, dO, lh, li int64
	var lj, lk, ll, lm, ln, dP int64
	var dQ, dR, lo, dS, dT, dU, dV, dW, dX, dY, lp, lq, lr, ls, lt, lu float64
	var dZ, lv, lw, lx, ly, d0, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI float64
	var lJ, d1, lK, lL, d2, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW float64
	var d3, lX, lY, lZ, l7, l8, l9, ma, d4, mb, mc, md, me, mf, mg, mh float64
	var mi, mj, d5, d6, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv float64
	var mw, mx, my, mz, mA, mB float64
	d7 = m.G0
	b = d7 - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2272) {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d8-(b+2272)) < 131073 {
		goto f
	}
	Fn8678(m, b+2272)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(cz+-1) {
		goto Q
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 266688)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	eb = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l2, 1)
	a = m.M
	d = c + j
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gZ
	Fn8752(m, l0, b+1696)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g1
	n = b + 1936
	B = b + 1680
	ed = m.G0
	f = ed - 48
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aW == 6 {
		goto R
	}
	if aW != 33 {
		goto S
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g3
	Fn8721(m, f+32, f+16)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = g5
	Fn8779(m, n, f)
	a = m.M
i:
	m.G0 = f + 48
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cA+-1) {
		goto T
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if cz == 0 {
		goto h
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gX
	ea = Fn10003(m, b+1712)
	a = m.M
	if ea == 0 {
		goto h
	}
	goto g
R:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	lo = *(*float64)(unsafe.Add(a, uint32(B)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+base.I32_trunc_sat_f64_u(lo))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(eg)>>4) & 1)
	goto i
S:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = -2251799813685248
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hd
	Fn9895(m, b+2256, b+1648, b+1632, b+1616, 0, b+1928)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ej != 0 {
		goto U
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = dU
	i = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	if uint32(i) < 3 {
		aq = i
		goto V
	}
	Fn10056(m, j)
	a = m.M
	if i < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(dU) == 0)&base.B2i32(i == 7) != 0 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dV = *(*float64)(unsafe.Add(a, uint32(l4)))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if cC != 1 {
		goto W
	}
	if cB != 1 {
		goto c
	}
	if base.F64_ne(dW, dV) != 0 {
		goto c
	}
b:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aq = es
V:
	lp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = lp
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aq) & 255
	if aq&255 == 0 {
		goto X
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cF
	hG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hG
	if base.I32_wrap_i64(cF) == 0 {
		goto Y
	}
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cG
	a0 = 0
	lq = *(*float64)(unsafe.Add(a, uint32(l0)))
	hH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if hH == 7 {
		goto Z
	}
	C = a0
aa:
	if C == 0 {
		D = a0
		goto ab
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = et
ab:
	if D == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[30])))
	if int32(uint32(ar)>>16) != D {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a1 = c + eu
	a2 = ar & 65535
	a3 = a2 << 3
	*(*int64)(unsafe.Add(a, uint32(a1+a3+ar&65528)+8)) = 0
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))) = uint8(ev)
ac:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aT
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	lr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = lr
	if cH == aT {
		goto ad
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hN
	E = 0
	a4 = Fn10106(m, E, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a4))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(a4)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if ex == E {
		goto ae
	}
	ls = *(*float64)(unsafe.Add(a, uint32(l0)))
	hO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if hO == 7 {
		goto af
	}
	o = 0
ag:
	if o == 0 {
		F = E
		goto ah
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	F = ey
ah:
	if F == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[31])))
	if int32(uint32(as)>>16) != F {
		goto m
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ez = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	a5 = c + ez
	a6 = as & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	lt = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(a5+a8+as&65528)+8)) = lt
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(cI)
	if uint32(base.I32_wrap_i64(cI)) < uint32(a7) {
		goto n
	}
	Fn10056(m, o)
	a = m.M
n:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hU
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lu = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = lu
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	if cJ == 0 {
		goto ai
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hW
	eB = 0
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	eC = Fn10113(m, G+1534, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 6
	dZ = base.F64_convert_i32_u(eC)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = dZ
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cK
	lv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lv
	if cK == 0 {
		goto aj
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cL
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hX
	lw = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if cL == 7 {
		goto ak
	}
	H = 0
al:
	if H == 0 {
		I = eB
		goto am
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eD
am:
	if I == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[32])))
	if int32(uint32(at)>>16) != I {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	a9 = c + eE
	ba = at & 65535
	bb = ba << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hY
	lx = *(*float64)(unsafe.Add(a, uint32(a9+bb+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lx
an:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cM
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = c + eG
	ly = *(*float64)(unsafe.Add(a, uint32(bc)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ly
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(bc)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cO
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h1
	Fn10157(m, b+2144, b+1312, 236608, 3006816)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h7
	Fn9870(m, b+2128, b+1296, b+1280, b+1264)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if au == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(au)
	d0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = d0
	bd = 0
	if au == 7 {
		goto ap
	}
	J = bd
aq:
	if J == 0 {
		K = bd
		goto ar
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eJ
ar:
	if K == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[35])))
	if int32(uint32(av)>>16) != K {
		goto p
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	be = c + eK
	bf = av & 65535
	bg = bf << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = h8
	lz = *(*float64)(unsafe.Add(a, uint32(be+bg+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lz
as:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cP
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = c + eM
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+144)))
	lA = *(*float64)(unsafe.Add(a, uint32(bh)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cR
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ib
	Fn10157(m, b+2048, b+1232, 237696, 3006960)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ii
	Fn9870(m, b+2032, b+1216, b+1200, b+1184)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bi = 3
	Fn9120(m, b+2016, bi)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	h = c + base.I32_trunc_sat_f64_u(lB)
	eP = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(eP)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dZ
	lC = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = lC
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ij)
	lD = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = lD
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ik)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if bj != 0 {
		goto at
	}
	eQ = Fn10115(m, 264192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(eQ)
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cS
	il = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = in
	Fn9394(m, b+4352, b+1168, 2210928, b+1152)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
au:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if eS == 0 {
		goto av
	}
	bk = 0
	lE = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	io = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if io == 7 {
		goto aw
	}
	p = bk
ax:
	if p == 0 {
		L = bk
		goto ay
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	L = eT
ay:
	if L == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[37])))
	if int32(uint32(aw)>>16) != L {
		goto q
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	eU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bl = c + eU
	bm = aw & 65535
	bn = 3
	bo = bm << (uint(bn) % 32)
	lF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(bl+bo+aw&65528)+8)) = lF
	*(*uint8)(unsafe.Add(a, uint32(bl+bm+bo&524224))) = uint8(cT)
	if uint32(base.I32_wrap_i64(cT)) < uint32(bn) {
		goto r
	}
	Fn10056(m, p)
	a = m.M
r:
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = lG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	it = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iu
	if cU == 0 {
		goto az
	}
	iv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iw
	Fn9120(m, b+4352, 2)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cV
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cX
	if cX == 0 {
		goto aA
	}
	bp = 0
	lI = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if ix == 7 {
		goto aB
	}
	N = bp
aC:
	if N == 0 {
		O = bp
		goto aD
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eW
aD:
	if O == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[38])))
	if int32(uint32(ax)>>16) != O {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bq = c + eX
	br = ax & 65535
	bs = br << 3
	iy = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = iy
	lJ = *(*float64)(unsafe.Add(a, uint32(bq+bs+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lJ
aE:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cZ
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ay == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(ay)
	d1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = d1
	bt = 0
	if ay == 7 {
		goto aG
	}
	P = bt
aH:
	if P == 0 {
		Q = bt
		goto aI
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = eZ
aI:
	if Q == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[39])))
	if int32(uint32(az)>>16) != Q {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bu = c + e0
	bv = az & 65535
	bw = bv << 3
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = iB
	lK = *(*float64)(unsafe.Add(a, uint32(bu+bw+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lK
aJ:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c0
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = c + e2
	lL = *(*float64)(unsafe.Add(a, uint32(bx)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = lL
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c2
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iE
	Fn10157(m, b+2096, b+1072, 235584, 3007248)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iK
	Fn9870(m, b+2080, b+1056, b+1040, b+1024)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aA == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(aA)
	d2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = d2
	by = 0
	if aA == 7 {
		goto aL
	}
	R = by
aM:
	if R == 0 {
		S = by
		goto aN
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = e5
aN:
	if S == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[40])))
	if int32(uint32(aB)>>16) != S {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bz = c + e6
	bA = aB & 65535
	bB = bA << 3
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = iL
	lM = *(*float64)(unsafe.Add(a, uint32(bz+bB+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lM
aO:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c4
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	bD = c + bC
	lN = *(*float64)(unsafe.Add(a, uint32(bD)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = lN
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(bD)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c5
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iO
	Fn10157(m, b+1984, b+992, 235456, 3007392)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iU
	Fn9870(m, b+4352, b+976, b+960, b+944)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	bE = 2
	Fn9120(m, b+1968, bE)
	a = m.M
	lP = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	k = c + base.I32_trunc_sat_f64_u(lP)
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = lQ
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(iV)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = lO
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if bF != 0 {
		goto aP
	}
	fa = Fn10115(m, 264264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1864)) = base.F64_convert_i32_u(fa)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c6
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iZ
	Fn9394(m, b+4352, b+928, 2211000, b+912)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
aQ:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	q = Fn10049(m, aC, 72)
	a = m.M
	T = c + q
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q + 16
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i1
	Fn10109(m, q, aD, b+896)
	a = m.M
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i3
	Fn10109(m, q, 1, b+880)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = base.F64_convert_i32_u(q)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c7
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i6
	Fn9309(m, b+1952, b+864, b+848)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if fd == 0 {
		goto aR
	}
	lR = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if i7 == 7 {
		goto aS
	}
	r = 0
aT:
	if r == 0 {
		U = aD
		goto aU
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	U = fe
aU:
	if U == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[43])))
	if int32(uint32(aE)>>16) != U {
		goto v
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	ff = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bG = c + ff
	bH = aE & 65535
	bI = 3
	bJ = bH << (uint(bI) % 32)
	lS = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(bG+bJ+aE&65528)+8)) = lS
	*(*uint8)(unsafe.Add(a, uint32(bG+bH+bJ&524224))) = uint8(c8)
	if uint32(base.I32_wrap_i64(c8)) < uint32(bI) {
		goto w
	}
	Fn10056(m, r)
	a = m.M
w:
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	lT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = lT
	if c9 == 0 {
		goto aV
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jd
	Fn9120(m, b+4352, 2)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = da
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dc
	if dc == 0 {
		goto aW
	}
	bK = 0
	lV = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	je = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if je == 7 {
		goto aX
	}
	V = bK
aY:
	if V == 0 {
		W = bK
		goto aZ
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fh
aZ:
	if W == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[44])))
	if int32(uint32(aF)>>16) != W {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bL = c + fi
	bM = aF & 65535
	bN = bM << 3
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jf
	lW = *(*float64)(unsafe.Add(a, uint32(bL+bN+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lW
a0:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dd
	fk = Fn10113(m, G+1535, j)
	a = m.M
	fl = Fn10113(m, G+1536, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	d3 = base.F64_convert_i32_u(fl)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = d3
	bO = 2
	Fn9120(m, b+4352, bO)
	a = m.M
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jj
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	s = c + base.I32_trunc_sat_f64_u(lX)
	fm = 1542
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(fm)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = d3
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = base.F64_convert_i32_u(fk)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if bP != 0 {
		goto a1
	}
	fn = Fn10115(m, 264376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1832)) = base.F64_convert_i32_u(fn)
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = df
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jm
	Fn9394(m, b+4352, b+784, 2211216, b+768)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
a2:
	t = Fn10049(m, aC, 72)
	a = m.M
	X = c + t
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t + 16
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jo
	Fn10109(m, t, aG, b+752)
	a = m.M
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jq
	Fn10109(m, t, 1, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(t)
	dg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dg
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jt
	Fn9309(m, b+4352, b+720, b+704)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jv
	fq = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if fq == 0 {
		goto a3
	}
	lY = *(*float64)(unsafe.Add(a, uint32(l0)))
	jw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if jw == 7 {
		goto a4
	}
	u = 0
a5:
	if u == 0 {
		Y = aG
		goto a6
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	Y = fr
a6:
	if Y == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[46])))
	if int32(uint32(aH)>>16) != Y {
		goto y
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	fs = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bQ = c + fs
	bR = aH & 65535
	bS = 3
	bT = bR << (uint(bS) % 32)
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(bQ+bT+aH&65528)+8)) = lZ
	*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bT&524224))) = uint8(dh)
	if uint32(base.I32_wrap_i64(dh)) < uint32(bS) {
		goto z
	}
	Fn10056(m, u)
	a = m.M
z:
	di = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	l7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = l7
	if di == 0 {
		goto a7
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jC
	Fn9120(m, b+4352, 2)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dj
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	l8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dl
	if dl == 0 {
		goto a8
	}
	bU = 0
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if jD == 7 {
		goto a9
	}
	Z = bU
ba:
	if Z == 0 {
		aa = bU
		goto bb
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = fu
bb:
	if aa == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[47])))
	if int32(uint32(aI)>>16) != aa {
		goto A
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	bV = c + fv
	bW = aI & 65535
	bX = bW << 3
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jE
	ma = *(*float64)(unsafe.Add(a, uint32(bV+bX+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ma
bc:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dn
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aJ == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(aJ)
	d4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = d4
	bY = 0
	if aJ == 7 {
		goto be
	}
	ab = bY
bf:
	if ab == 0 {
		ac = bY
		goto bg
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = fx
bg:
	if ac == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[48])))
	if int32(uint32(aK)>>16) != ac {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	bZ = c + fy
	b0 = aK & 65535
	b1 = b0 << 3
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jH
	mb = *(*float64)(unsafe.Add(a, uint32(bZ+b1+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mb
bh:
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = do
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = c + fA
	mc = *(*float64)(unsafe.Add(a, uint32(b2)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = mc
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dq
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jK
	Fn10157(m, b+4352, b+624, 240288, 3007968)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ds
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	Fn9870(m, b+4352, b+608, b+592, b+576)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jQ
	fD = Fn10113(m, G+1537, j)
	a = m.M
	b3 = 2
	Fn9120(m, b+2064, b3)
	a = m.M
	md = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	l = c + base.I32_trunc_sat_f64_u(md)
	me = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = me
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(jR)
	fE = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(fE)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(fD)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if b4 != 0 {
		goto bi
	}
	fF = Fn10115(m, 264456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = base.F64_convert_i32_u(fF)
	dt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dt
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jU
	Fn9394(m, b+4352, b+560, 2211360, b+544)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
bj:
	v = Fn10049(m, aC, 72)
	a = m.M
	ad = c + v
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = v + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jW
	Fn10109(m, v, aL, b+528)
	a = m.M
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jY
	Fn10109(m, v, 1, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(v)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = du
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j1
	Fn9309(m, b+4352, b+496, b+480)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = j3
	fI = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if fI == 0 {
		goto bk
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if j4 == 7 {
		goto bl
	}
	w = 0
bm:
	if w == 0 {
		ae = aL
		goto bn
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	ae = fJ
bn:
	if ae == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[50])))
	if int32(uint32(aM)>>16) != ae {
		goto C
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	fK = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	b5 = c + fK
	b6 = aM & 65535
	b7 = 3
	b8 = b6 << (uint(b7) % 32)
	mg = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(b5+b8+aM&65528)+8)) = mg
	*(*uint8)(unsafe.Add(a, uint32(b5+b6+b8&524224))) = uint8(dv)
	if uint32(base.I32_wrap_i64(dv)) < uint32(b7) {
		goto D
	}
	Fn10056(m, w)
	a = m.M
D:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ka
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	mh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mh
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	if dw == 0 {
		goto bo
	}
	kb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(b9)
	ca = c + b9
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(ca)+624)))
	mi = *(*float64)(unsafe.Add(a, uint32(ca)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dx
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kd
	x = b + 1768
	af = b + 432
	fM = m.G0
	g = fM - 48
	m.G0 = g
	cb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cb == 6 {
		goto bp
	}
	if cb != 33 {
		goto bq
	}
	ke = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = kf
	Fn8721(m, g+32, g+16)
	a = m.M
	kg = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = kh
	Fn8779(m, x, g)
	a = m.M
E:
	m.G0 = g + 48
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	if 1 < uint64(dy+-1) {
		goto br
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1768))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) == 1 {
		goto F
	}
G:
	Fn10017(m, 42, 243456)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if cA == 0 {
		goto k
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g7
	eh = Fn10003(m, b+1664)
	a = m.M
	if eh == 0 {
		goto k
	}
	goto j
bs:
	Fn10017(m, 43, 262008)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn10017(m, 43, 262008)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn10017(m, 42, 96824)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn10017(m, 43, 262008)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn10017(m, 42, 96824)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn10017(m, 43, 262008)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn10017(m, 43, 262008)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn10017(m, 43, 262008)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn10017(m, 42, 96824)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn10017(m, 43, 262008)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn10017(m, 42, 96824)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 43, 262008)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 43, 262008)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn10017(m, 43, 262008)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 43, 262008)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 43, 262008)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn10017(m, 43, 262008)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn10017(m, 43, 262008)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn10017(m, 43, 262008)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 43, 262008)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn10017(m, 42, 96824)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 43, 262008)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 43, 262008)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 43, 262008)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 43, 262008)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 43, 262008)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 43, 261960)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hn
	Fn10157(m, b+2240, b+1536, 376, 3006384)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aY = i + -6
	if 27 < uint32(aY) {
		goto d
	}
	if int32(1)<<(uint(aY)%32)&134217731 == 0 {
		goto d
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hp
	Fn8763(m, b+1912, b+1520)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	if cE != 1 {
		goto bB
	}
	if cD != 1 {
		goto e
	}
	if base.F64_eq(dX, dY) != 0 {
		goto d
	}
e:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l4))) = hF
	goto b
W:
	aX = base.I32_wrap_i64(cB)
	ao = base.I32_wrap_i64(cC)
	if ao&-129 != 67 {
		goto bC
	}
	if aX&-129 == 67 {
		goto bD
	}
bC:
	if ao != aX {
		goto c
	}
	if ao != 4 {
		goto bE
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hh
	ek = Fn10146(m, b+1600, b+1584)
	a = m.M
	if ek != 0 {
		goto c
	}
	goto b
bD:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hl
	el = Fn10130(m, b+1568, b+1552)
	a = m.M
	if el != 0 {
		goto b
	}
	goto c
bE:
	if base.I32_trunc_sat_f64_u(dW) != base.I32_trunc_sat_f64_u(dV) {
		goto c
	}
	goto b
d:
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hz
	Fn8763(m, b+1896, b+1440)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hD
	Fn9299(m, b+4352, b+1424, b+1408)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto e
bB:
	aZ = base.I32_wrap_i64(cD)
	ap = base.I32_wrap_i64(cE)
	if ap&-129 != 67 {
		goto bF
	}
	if aZ&-129 == 67 {
		goto bG
	}
bF:
	if ap != aZ {
		goto e
	}
	if ap != 4 {
		goto bH
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ht
	eo = Fn10146(m, b+1504, b+1488)
	a = m.M
	if eo == 0 {
		goto d
	}
	goto e
bG:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hx
	ep = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ep == 0 {
		goto e
	}
	goto d
bH:
	if base.I32_trunc_sat_f64_u(dX) == base.I32_trunc_sat_f64_u(dY) {
		goto d
	}
	goto e
Z:
	C = base.I32_trunc_sat_f64_u(lq)
	goto aa
l:
	hI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hL
	Fn9166(m, b+4352, b+1392, 264104, b+1376, 3006456, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto ac
af:
	o = base.I32_trunc_sat_f64_u(ls)
	goto ag
m:
	hP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hS
	Fn9166(m, b+4352, b+1360, 134096, b+1344, 3006528, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto n
ak:
	H = base.I32_trunc_sat_f64_u(lw)
	goto al
o:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h0
	Fn9162(m, b+4352, b+1328, 264176, 3006744)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto an
ap:
	J = base.I32_trunc_sat_f64_u(d0)
	goto aq
p:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ia
	Fn9162(m, b+4352, b+1248, 264176, 3006888)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bj)
	goto au
aw:
	p = base.I32_trunc_sat_f64_u(lE)
	goto ax
q:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = is
	Fn9166(m, b+4352, b+1136, 264120, b+1120, 3007032, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto r
aB:
	N = base.I32_trunc_sat_f64_u(lI)
	goto aC
s:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iA
	Fn9162(m, b+4352, b+1104, 264120, 3007104)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto aE
aG:
	P = base.I32_trunc_sat_f64_u(d1)
	goto aH
t:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iD
	Fn9162(m, b+4352, b+1088, 264176, 3007176)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto aJ
aL:
	R = base.I32_trunc_sat_f64_u(d2)
	goto aM
u:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iN
	Fn9162(m, b+4352, b+1008, 264176, 3007320)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto aO
aP:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bF)
	goto aQ
aS:
	r = base.I32_trunc_sat_f64_u(lR)
	goto aT
v:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jb
	Fn9166(m, b+4352, b+832, 264232, b+816, 3007464, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto w
aX:
	V = base.I32_trunc_sat_f64_u(lV)
	goto aY
x:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jh
	Fn9162(m, b+4352, b+800, 264232, 3007536)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto a0
a1:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bP)
	goto a2
a4:
	u = base.I32_trunc_sat_f64_u(lY)
	goto a5
y:
	jx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jA
	Fn9166(m, b+4352, b+688, 264296, b+672, 3007752, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto z
a9:
	Z = base.I32_trunc_sat_f64_u(l9)
	goto ba
A:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jG
	Fn9162(m, b+4352, b+656, 264232, 3007824)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto bc
be:
	ab = base.I32_trunc_sat_f64_u(d4)
	goto bf
B:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jJ
	Fn9162(m, b+4352, b+640, 264176, 3007896)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto bh
bi:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(b4)
	goto bj
bl:
	w = base.I32_trunc_sat_f64_u(mf)
	goto bm
C:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j8
	Fn9166(m, b+4352, b+464, 264408, b+448, 3008112, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto D
bp:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	mj = *(*float64)(unsafe.Add(a, uint32(af)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+base.I32_trunc_sat_f64_u(mj))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[27]))))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(int32(uint32(fP)>>4) & 1)
	goto E
bq:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto E
F:
	Fn9120(m, b+2208, 4)
	a = m.M
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kl
	Fn10157(m, b+2192, b+400, 376, 3008184)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kp
	Fn9306(m, b+4352, b+384, b+368)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = -2251799813685248
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dA
	cc = 0
	Fn9895(m, b+2176, b+352, b+336, b+320, cc, b+1760)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if fU == 0 {
		goto bA
	}
	mk = *(*float64)(unsafe.Add(a, uint32(l0)))
	ks = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ks == 7 {
		goto bI
	}
	y = 0
bJ:
	if y == 0 {
		ag = cc
		goto bK
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	ag = fV
bK:
	if ag == 0 {
		goto H
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[51])))
	if int32(uint32(aN)>>16) != ag {
		goto H
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	fW = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	cd = c + fW
	ce = aN & 65535
	cf = 3
	cg = ce << (uint(cf) % 32)
	ml = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(cd+cg+aN&65528)+8)) = ml
	*(*uint8)(unsafe.Add(a, uint32(cd+ce+cg&524224))) = uint8(dB)
	if uint32(base.I32_wrap_i64(dB)) < uint32(cf) {
		goto I
	}
	Fn10056(m, y)
	a = m.M
I:
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	mm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mm
	if dC == 0 {
		goto bz
	}
	ch = 0
	mn = *(*float64)(unsafe.Add(a, uint32(l0)))
	kx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if kx == 7 {
		goto bL
	}
	ah = ch
bM:
	if ah == 0 {
		ai = ch
		goto bN
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	ai = fY
bN:
	if ai == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[52])))
	if int32(uint32(aO)>>16) != ai {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	ci = c + fZ
	cj = aO & 65535
	ck = cj << 3
	ky = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ky
	mo = *(*float64)(unsafe.Add(a, uint32(ci+ck+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mo
bO:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn10157(m, b+2224, b+256, 127168, 3008400)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kE
	Fn9870(m, b+4352, b+240, b+224, b+208)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	mp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mp
	if dF == 0 {
		goto by
	}
	cl = 0
	mq = *(*float64)(unsafe.Add(a, uint32(l0)))
	kF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if kF == 7 {
		goto bP
	}
	z = cl
bQ:
	if z == 0 {
		aj = cl
		goto bR
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	aj = f3
bR:
	if aj == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[53])))
	if int32(uint32(aP)>>16) != aj {
		goto K
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	cm = c + f4
	cn = aP & 65535
	co = 3
	cp = cn << (uint(co) % 32)
	mr = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(cm+cp+aP&65528)+8)) = mr
	*(*uint8)(unsafe.Add(a, uint32(cm+cn+cp&524224))) = uint8(dG)
	if uint32(base.I32_wrap_i64(dG)) < uint32(co) {
		goto L
	}
	Fn10056(m, z)
	a = m.M
L:
	kK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kL
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ms = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ms
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	if dH == 0 {
		goto bx
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dI
	kM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kM
	if base.I32_wrap_i64(dI) != 72 {
		goto bS
	}
	mt = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	f6 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if f6 != 72 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	mu = *(*float64)(unsafe.Add(a, uint32(l6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mu))))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(f7)
bU:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mt))
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dJ
	dK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dK
	dL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kT
	Fn9083(m, b+4352, b+96, b+80, b+64)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aQ = b + 2224
bV:
	k6 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = k7
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	mw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	if dM == 0 {
		goto bv
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k9
	ak = 0
	cq = Fn10106(m, ak, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cq))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(cq)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if gf == ak {
		goto bu
	}
	mx = *(*float64)(unsafe.Add(a, uint32(l0)))
	la = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if la == 7 {
		goto bW
	}
	A = 0
bX:
	if A == 0 {
		al = ak
		goto bY
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	al = gg
bY:
	if al == 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[54])))
	if int32(uint32(aR)>>16) != al {
		goto M
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	gh = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	cr = c + gh
	cs = aR & 65535
	ct = 3
	cu = cs << (uint(ct) % 32)
	my = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(cr+cu+aR&65528)+8)) = my
	*(*uint8)(unsafe.Add(a, uint32(cr+cs+cu&524224))) = uint8(dN)
	if uint32(base.I32_wrap_i64(dN)) < uint32(ct) {
		goto N
	}
	Fn10056(m, A)
	a = m.M
N:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lg
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	mz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	if dO == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 0
	cv = 0
	mA = *(*float64)(unsafe.Add(a, uint32(l0)))
	lh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if lh == 7 {
		goto bZ
	}
	am = cv
b0:
	if am == 0 {
		an = cv
		goto b1
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = gj
b1:
	if an == 0 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[57])))
	if int32(uint32(aS)>>16) != an {
		goto O
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	cw = c + gk
	cx = aS & 65535
	cy = cx << 3
	*(*int64)(unsafe.Add(a, uint32(cw+cy+aS&65528)+8)) = 0
	gl = 2
	*(*uint8)(unsafe.Add(a, uint32(cw+cx+cy&524224))) = uint8(gl)
P:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ln
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	mB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = mB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	if dP == 0 {
		goto bs
	}
	m.G0 = b + 4368
	return
br:
	if dy == 0 {
		goto G
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kj
	fQ = Fn10003(m, b+416)
	a = m.M
	if fQ == 0 {
		goto G
	}
	goto F
bI:
	y = base.I32_trunc_sat_f64_u(mk)
	goto bJ
H:
	kt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kw
	Fn9166(m, b+4352, b+304, 245536, b+288, 3008256, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto I
bL:
	ah = base.I32_trunc_sat_f64_u(mn)
	goto bM
J:
	kz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kA
	Fn9162(m, b+4352, b+272, 245536, 3008328)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto bO
bP:
	z = base.I32_trunc_sat_f64_u(mq)
	goto bQ
K:
	kG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kJ
	Fn9166(m, b+4352, b+192, 45304, b+176, 3008472, 1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto L
bS:
	kU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kV
	ga = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ga != 72 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	mv = *(*float64)(unsafe.Add(a, uint32(l6)))
	gb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mv))))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(gb)
b3:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if gd == 0 {
		goto bw
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k3
	Fn9166(m, b+4352, b+144, 352, b+128, 3008544, 1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k5
	aQ = b + 2192
	goto bV
bT:
	kN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kO
	Fn9872(m, b+4352, b+112)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kQ
	goto bU
b2:
	kW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kX
	Fn9872(m, b+4352, b+160)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kZ
	goto b3
bW:
	A = base.I32_trunc_sat_f64_u(mx)
	goto bX
M:
	lb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = le
	Fn9166(m, b+4352, b+48, 134080, b+32, 3008616, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto N
bZ:
	am = base.I32_trunc_sat_f64_u(mA)
	goto b0
O:
	li = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ll
	Fn9166(m, b+4352, b+16, 264104, b, 3008688, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto P
	goto P
}
