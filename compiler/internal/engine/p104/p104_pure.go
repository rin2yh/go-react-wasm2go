package p104

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p103"
	"unsafe"
)

func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b9, b, ca, cb, cc, f, e, d, cd, ce, cf, T, cg, ch, ci, cj int32
	var U, ck, cl, cm, cn, V, co, cp, cq, cr, W, cs, ct, cu, cv, X int32
	var cw, cx, cy, cz, cA, cB, Y, Z, cC, cD, cE, cF, aa, cG, cH, cI int32
	var cJ, cK, ab, cL, cM, cN, ac, cO, cP, cQ, cR, cS, cT, cU, cV, ad int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, ae, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var af, ag, dr, ds, dt, ah, ai, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var c, d5, d6, aj, d7, d8, ak, d9, ea, eb, ec, ed, al, ee, ef, am int64
	var an, eg, eh, ao, ap, ei, ej, aq, ek, el, ar, as, em, en, at, eo int64
	var ep, C, eq, au, er, es, av, et, eu, aw, ax, ev, ew, ay, ex, ey int64
	var ez, az, eA, eB, aA, eC, eD, aB, eE, eF, eG, aC, eH, eI, aD, eJ int64
	var eK, aE, eL, aF, eM, eN, aG, eO, eP, g, eQ, p, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, q, e0, e1, e2, e3, e4, e5, e6, e7, e8, aH int64
	var aI, D, e9, fa, fb, fc, fd, fe, aJ, ff, fg, fh, aK, aL, fi, fj int64
	var r, fk, fl, fm, fn, fo, fp, fq, fr, fs, aM, ft, fu, fv, fw, fx int64
	var fy, fz, aN, aO, aP, fA, fB, aQ, aR, fC, fD, aS, fE, fF, fG, fH int64
	var fI, aT, aU, aV, fJ, fK, aW, aX, fL, fM, aY, fN, fO, fP, fQ, fR int64
	var aZ, a0, a1, fS, fT, a2, a3, fU, fV, a4, fW, fX, fY, fZ, f0, a5 int64
	var a6, a7, f1, f2, f3, f4, f5, f6, f7, E, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, a8, a9, ba, gh, gi, bb, bc, bd, gj, gk, gl, gm, be int64
	var gn, gp, gq, gr, gs, gt, gu, bf, bg, bh, bi, gv, gw, bj, gx, gy int64
	var h, gz, s, gA, gB, gC, gD, bk, bl, bm, bn, gE, bo, gF, gG, gH int64
	var t, bp, bq, gI, gJ, gK, gL, br, gM, gN, gO, gP, bs, bt, F, bu int64
	var gQ, gR, bv, gS, gT, gU, u, bw, bx, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, by, bz, bA, bB, g4, g5, g6, bC, bD, bE, g7, g8, g9, ha int64
	var i, hb, v, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, j, hH, hI, hJ, hK, bF, hL, hM, hN, hO, hP, k, hQ, w int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, bG, bH, x, id, ie, ig, ih, bI, bJ, ii int64
	var ij, ik, bK, bL, bM, il, im, in, io, l, ip, y, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, z, iQ, iR, iS, iT, bN, bO, n, iU, iV int64
	var iW, iX, bP, iY, iZ, i0, i1, o, i2, A, i3, i4, i5, i6, i7, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var bQ, bR, B, jp, jq, jr, js, bS int64
	var jt, bT, bU, bV, bW, ju, G, H, jv, jw, bX, bY, bZ, jx, jy, jz float64
	var b0, jA, I, J, b1, jB, jC, jD, b2, b3, b4, K, L, jE, N, O float64
	var b5, b6, b7, P, Q, b8, R, S float64
	b9 = m.G0
	b = b9 - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ca-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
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
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d6
	Fn10157(m, b+3552, b+1872, 125304, 5748936)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jt)
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cd + -7 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 10:
		goto O
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695278588952313856
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = b5
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bJ
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ik
	Fn10157(m, b+5616, b+704, 747848, 5749440)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	Fn732(m, b+3392, l1, b+688)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bM+-1) {
		goto P
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto i
	}
j:
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i1
	Fn10157(m, b+5616, b+528, 747848, 5749728)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = o
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = i2
	if o == 0 {
		goto Q
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if o != 7 {
		A = o
		S = R
		goto k
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		A = o
		S = R
		goto k
	}
Q:
	A = 195
	S = float64(818168)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = A
	if A&4294967167 != 67 {
		goto R
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i4
S:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if i9&4294967167 != 67 {
		goto T
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jb
U:
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jh
	Fn10157(m, b+3472, b+480, 724936, 5749800)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jj
	Fn9896(m, b+3456, b+464)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if jk&4294967167 != 67 {
		goto V
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jm
l:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bR
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695275496575860736
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695275359136907264
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = B
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bS
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	b5 = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = b2
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bB
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g6
	Fn10157(m, b+5616, b+1040, 747848, 5749944)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bC
	Fn732(m, b+3344, l1, b+1024)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bE+-1) {
		goto W
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto o
	}
p:
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hP
	Fn10157(m, b+5616, b+864, 747848, 5750232)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = k
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hQ
	if k == 0 {
		goto X
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if k != 7 {
		w = k
		O = N
		goto q
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		w = k
		O = N
		goto q
	}
X:
	w = 195
	O = float64(818168)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = w
	if w&4294967167 != 67 {
		goto Y
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hS
Z:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hX&4294967167 != 67 {
		goto aa
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hZ
ab:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h5
	Fn10157(m, b+3472, b+816, 725136, 5750304)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h7
	Fn9896(m, b+3456, b+800)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if h8&4294967167 != 67 {
		goto ac
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ia
ad:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bH
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695275771453767680
	id = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695275359136907264
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = x
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bI
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
r:
	b2 = float64(127448)
	goto n
d:
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	ah = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(ah)
	ai = e + ah
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))))
	jD = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gU
	Fn10157(m, b+3488, b+368, 473728, 5749296)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = u
	bw = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gY
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gZ&4294967167 != 67 {
		goto ae
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g1
af:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695274603222663168
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = b1
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bn
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gE
	bo = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	af = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(af)
	ag = e + af
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gF
	jB = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jB
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gH
	Fn10157(m, b+3424, b+1696, 212688, 5751240)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = t
	bp = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bp
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gL
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = br
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jC
	if br&4294967167 != 67 {
		goto ag
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gN
ah:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bt
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = F
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bu
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bu
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
t:
	b1 = float64(818496)
	goto s
ai:
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gy
	Fn10157(m, b+5616, b+1568, 747848, 5751384)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gz
	if h == 0 {
		goto aj
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		s = h
		J = I
		goto u
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		s = h
		J = I
		goto u
	}
aj:
	s = 195
	J = float64(818168)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto ak
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gB
al:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695278795110744064
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
am:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bi
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gw
	bj = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bi
	do = Fn10130(m, b+1600, b+1584)
	a = m.M
	if do != 0 {
		goto ai
	}
	goto b
v:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695278382793883648
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
an:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gu
	Fn9072(m, b+5616, b+1808)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = be
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if gn != be {
		goto ao
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jA, float64(1)) == 0 {
		goto x
	}
	goto t
ap:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gk
	Fn9872(m, b+5616, b+1744)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gm
	goto w
y:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695277626879639552
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
aq:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gi
	Fn9072(m, b+5616, b+1488)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto y
ar:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fB
	Fn10157(m, b+5616, b+1376, 444352, 5750520)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aQ
	c4 = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if c4 == 0 {
		goto as
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fD
	Fn10157(m, b+5616, b+1344, 722640, 5750592)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aS
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fE
	if aS&4294967167 != 67 {
		goto at
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fG
au:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695276389929058304
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
z:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695276046331674624
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
av:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fz
	Fn9072(m, b+5616, b+1392)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto z
e:
	b2 = float64(127432)
	goto n
aw:
	if C == 0 {
		goto e
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fx
	c1 = Fn10003(m, b+1056)
	a = m.M
	if c1 != 0 {
		goto r
	}
	goto e
f:
	b5 = float64(127440)
	goto h
ax:
	if ar == 0 {
		goto f
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fv
	c0 = Fn10003(m, b+720)
	a = m.M
	if c0 != 0 {
		goto m
	}
	goto f
ay:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fc
	Fn10157(m, b+3536, b+400, 473728, 5749152)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cS != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cT = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jw))))
	bX = base.F64_convert_i32_u(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bX
	bZ = bX
aA:
	if base.F64_eq(bZ, float64(1)) != 0 {
		goto A
	}
	goto d
B:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eW
	ac = e + l1
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eX
	jv = *(*float64)(unsafe.Add(a, uint32(ac)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jv
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	Fn10157(m, b+3472, b+64, 45304, 5749080)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e3
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if e4&4294967167 != 67 {
		goto aB
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e6
aC:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aI
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695274122186326016
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695274465783709696
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = D
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
aD:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eU
	Fn9072(m, b+5616, b+80)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto B
J:
	if f != 195 {
		goto aE
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ab = cJ
aF:
	if ab != 105 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aF
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eN
	aG = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	cL = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cL == 0 {
		goto b
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eP
	Fn10157(m, b+5616, b+1824, 747848, 5751312)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eQ
	if g == 0 {
		goto aG
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		p = g
		H = G
		goto C
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		p = g
		H = G
		goto C
	}
aG:
	p = 195
	H = float64(818168)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto an
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eS
	goto v
O:
	if f != 195 {
		goto aH
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aa = cE
aI:
	if aa != 117 {
		goto b
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aC
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eI
	aD = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aC
	cG = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cG == 0 {
		goto b
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eK
	Fn10157(m, b+5616, b+1760, 212688, 5751168)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eL
	if base.I32_wrap_i64(aE) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cI = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ju))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cI)
	goto w
N:
	if f != 195 {
		goto aJ
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Y = cA
aK:
	Z = Y & 65535
	if Z == 105 {
		goto am
	}
	if Z != 110 {
		goto b
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = az
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eB
	aA = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = az
	cC = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cC == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eD
	Fn10157(m, b+5616, b+1504, 748272, 5751096)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eE
	if aB&4294967167 != 67 {
		goto aq
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eG
	goto y
M:
	if f != 195 {
		goto aL
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	X = cu
aM:
	if X != 105 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = au
	er = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = es
	av = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	cw = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cw == 0 {
		goto b
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eu
	Fn10157(m, b+5616, b+1440, 444352, 5750376)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	cy = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cy == 0 {
		goto ar
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ew
	Fn10157(m, b+5616, b+1408, 142880, 5750448)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ay
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ex
	if ay&4294967167 != 67 {
		goto av
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ez
	goto z
I:
	if f != 195 {
		goto aN
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	W = cq
aO:
	if W != 116 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = as
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = en
	at = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = as
	cs = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cs == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ep
	Fn10157(m, b+5616, b+1072, 723208, 5749872)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = C
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eq
	if 1 < uint64(C+-1) {
		goto aw
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto e
	}
	goto r
H:
	if f != 195 {
		goto aP
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	V = cm
aQ:
	if V != 116 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ap
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ej
	aq = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	co = Fn10130(m, b+768, b+752)
	a = m.M
	if co == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = el
	Fn10157(m, b+3536, b+736, 723208, 5749368)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ar+-1) {
		goto ax
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) != 1 {
		goto f
	}
	goto m
L:
	if f != 195 {
		goto aR
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	U = ci
aS:
	if U != 105 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = al
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ef
	am = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	ck = Fn10130(m, b+432, b+416)
	a = m.M
	if ck != 0 {
		goto ay
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = an
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eh
	ao = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	cl = Fn10130(m, b+160, b+144)
	a = m.M
	if cl == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695278588952313856
	goto c
K:
	if f != 195 {
		goto aT
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	T = ce
aU:
	if T != 105 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aj
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	ak = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	cg = Fn10130(m, b+128, b+112)
	a = m.M
	if cg == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	Fn10157(m, b+3536, b+96, 232304, 5749008)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if eb&4294967167 != 67 {
		goto aD
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ed
	goto B
aT:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	T = cf
	goto aU
aR:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	U = cj
	goto aS
aP:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	V = cn
	goto aQ
aN:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	W = cr
	goto aO
aL:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	X = cv
	goto aM
aJ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Y = cB
	goto aK
aH:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aa = cF
	goto aI
aE:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = cK
	goto aF
aB:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8
	Fn9072(m, b+5616, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aC
A:
	cV = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	ad = e + cV
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ff
	jx = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jx
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fh
	Fn10157(m, b+3456, b+272, 473728, 5749224)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fn
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fo&4294967167 != 67 {
		goto aV
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fq
aW:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ft
	jy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695274122186326016
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aX:
	if base.I32_wrap_i64(aJ) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bY) != 1 {
		goto d
	}
	goto A
az:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fe
	Fn9872(m, b+3520, b+384)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if aJ != 1 {
		goto aX
	}
	bZ = bY
	goto aA
aV:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	Fn9072(m, b+5616, b+176)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aW
as:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fK
	Fn10157(m, b+5616, b+1312, 444352, 5750664)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	c8 = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if c8 == 0 {
		goto aY
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fM
	Fn10157(m, b+5616, b+1280, 206696, 5750736)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aY
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fN
	if aY&4294967167 != 67 {
		goto aZ
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fP
a0:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695276733526441984
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
at:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fI
	Fn9072(m, b+5616, b+1328)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto au
aY:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fT
	Fn10157(m, b+5616, b+1248, 444352, 5750808)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a2
	dc = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if dc == 0 {
		goto a1
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fV
	Fn10157(m, b+5616, b+1216, 137896, 5750880)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a4
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fW
	if a4&4294967167 != 67 {
		goto a2
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fY
a3:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695277077123825664
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aZ:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fR
	Fn9072(m, b+5616, b+1264)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	ae = e + l1
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = f1
	jz = *(*float64)(unsafe.Add(a, uint32(ae)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jz
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f3
	Fn10157(m, b+3504, b+1184, 444352, 5750952)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f7
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if E == 0 {
		goto D
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if E != 7 {
		goto a4
	}
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto D
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = b0
a5:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if gc&4294967167 != 67 {
		goto a6
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ge
a7:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695277489440686080
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
a2:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f0
	Fn9072(m, b+5616, b+1200)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto a3
D:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f9
	Fn10157(m, b+3472, b+1136, 444352, 5751024)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gb
	goto a5
a6:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gg
	Fn9072(m, b+5616, b+1120)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a7
x:
	b1 = float64(818520)
	goto s
ao:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gs
	dl = Fn10149(m, b+1728, b+1712)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 1 {
		goto t
	}
	goto x
ak:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gD
	Fn9072(m, b+5616, b+1552)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto al
ag:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gP
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ah
ae:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g3
	Fn9072(m, b+5616, b+288)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto af
o:
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ha
	Fn10157(m, b+5616, b+992, 747848, 5750016)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = i
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hb
	if i == 0 {
		goto a8
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if i != 7 {
		v = i
		L = K
		goto E
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		v = i
		L = K
		goto E
	}
a8:
	v = 195
	L = float64(818168)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = v
	if v&4294967167 != 67 {
		goto a9
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hd
ba:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hi&4294967167 != 67 {
		goto bb
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hk
bc:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hq
	Fn10157(m, b+3472, b+944, 725136, 5750088)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hs
	Fn9896(m, b+3456, b+928)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ht&4294967167 != 67 {
		goto bd
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hv
be:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hB
	Fn10157(m, b+3424, b+896, 760424, 5750160)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if hC&4294967167 != 67 {
		goto bf
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hE
bg:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695275771453767680
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695275359136907264
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = j
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bF
	jE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hL
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
W:
	if bE == 0 {
		goto p
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g8
	dz = Fn10003(m, b+1008)
	a = m.M
	if dz == 0 {
		goto p
	}
	goto o
a9:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hf
	Fn9072(m, b+5616, b+976)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ba
bb:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hm
	Fn9072(m, b+5616, b+960)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bc
bd:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hx
	Fn9072(m, b+5616, b+912)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto be
bf:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hG
	Fn9072(m, b+5616, b+880)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bg
Y:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hU
	Fn9072(m, b+5616, b+848)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Z
aa:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h1
	Fn9072(m, b+5616, b+832)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto ab
ac:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ic
	Fn9072(m, b+5616, b+784)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ad
i:
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = io
	Fn10157(m, b+5616, b+656, 747848, 5749512)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = l
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ip
	if l == 0 {
		goto bh
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if l != 7 {
		y = l
		Q = P
		goto F
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		y = l
		Q = P
		goto F
	}
bh:
	y = 195
	Q = float64(818168)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = y
	if y&4294967167 != 67 {
		goto bi
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ir
bj:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iw&4294967167 != 67 {
		goto bk
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iy
bl:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iE
	Fn10157(m, b+3472, b+608, 724936, 5749584)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iG
	Fn9896(m, b+3456, b+592)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iH&4294967167 != 67 {
		goto bm
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iJ
bn:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iP
	Fn10157(m, b+3424, b+560, 760424, 5749656)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if z == 0 {
		goto bo
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if z != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto G
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4693781741310050304
bp:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iR
bq:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bO
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695274946820046848
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695275359136907264
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = n
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bP
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bP
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
P:
	if bM == 0 {
		goto j
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = im
	dQ = Fn10003(m, b+672)
	a = m.M
	if dQ == 0 {
		goto j
	}
	goto i
bi:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = it
	Fn9072(m, b+5616, b+640)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bj
bk:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iA
	Fn9072(m, b+5616, b+624)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto bl
bm:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iL
	Fn9072(m, b+5616, b+576)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bn
br:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iT
	Fn9072(m, b+2912, b+544)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto bq
G:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = z
	if z&4294967167 != 67 {
		goto br
	}
	goto bp
R:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i6
	Fn9072(m, b+5616, b+512)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto S
T:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jd
	Fn9072(m, b+5616, b+496)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto U
V:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jo
	Fn9072(m, b+5616, b+448)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, b, bS, bT, bU, f, e, d, bV, bW, bX, C, bY, bZ, b0, b1 int32
	var D, b2, b3, b4, b5, E, b6, b7, b8, b9, F, ca, cb, cc, cd, G int32
	var ce, cf, cg, ch, ci, cj, H, I, ck, cl, cm, cn, J, co, cp, cq int32
	var cr, cs, K, ct, cu, cv, L, cw, cx, cy, cz, cA, cB, cC, N, O int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, P, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, Q, df, dg, dh, R, S, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS int32
	var c, dT, dU, T, dV, dW, U, dX, dY, dZ, d0, d1, V, d2, d3, W int64
	var X, d4, d5, Y, Z, d6, d7, aa, d8, d9, ab, ac, ea, eb, ad, ec int64
	var ed, v, ee, ae, ef, eg, af, eh, ei, ag, ah, ej, ek, el, em, en int64
	var ai, eo, ep, aj, eq, er, ak, es, et, eu, al, ev, ew, am, ex, ey int64
	var an, ez, ao, eA, eB, ap, eC, eD, aq, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, l, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ar, as, w int64
	var eX, eY, eZ, e0, e1, e2, at, e3, e4, e5, au, av, e6, e7, n, e8 int64
	var e9, fa, fb, aw, fc, fd, fe, ff, ax, fg, fh, fi, fj, fk, fl, fm int64
	var ay, az, aA, fn, fo, aB, aC, fp, fq, fr, fs, ft, fu, fv, aD, aE int64
	var aF, fw, fx, aG, aH, fy, fz, fA, fB, fC, fD, fE, aI, aJ, aK, fF int64
	var fG, aL, aM, fH, fI, fJ, fK, fL, fM, fN, aN, aO, aP, fO, fP, fQ int64
	var fR, fS, fT, fU, x, fV, fW, fX, fY, fZ, f0, f1, f2, f3, aQ, aR int64
	var aS, f4, f5, aT, aU, aV, f6, f7, aW, f8, f9, ga, gb, gc, gd, ge int64
	var aX, aY, aZ, a0, gf, gg, a1, gh, gi, a2, gj, gk, gl, gm, gn, a3 int64
	var a4, a5, a6, gp, gq, gr, gs, gt, a7, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, o, a8, a9, gD, gE, gF, gG, gH, gI, gJ, gK, gL, ba, bb int64
	var g, gM, gN, bc, gO, gP, gQ, p, bd, be, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, bf, bg, bh, bi, g0, g1, g2, bj, bk, bl, g3, g4, g5 int64
	var g6, bm, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, h, hD, hE, hF, hG, bn, hH, hI, hJ, hK, hL, bo, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, bp, bq, q, h9, ia, ib, ic, br, bs, id, ie int64
	var ig, bt, bu, bv, ih, ii, ij, ik, i, il, r, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, s, iM, iN, iO, iP, j, iQ, iR, iS, iT, bw int64
	var iU, iV, iW, iX, iY, k, iZ, t, i0, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, bx, by int64
	var u, jm, jn, jo, jp, bz int64
	var jq, bA, bB, bC, bD, jr, js, jt, bE, bF, bG, ju, jv, jw, jx, bH float64
	var jy, bI, jz, jA, bJ, jB, jC, jD, bK, bL, bM, jE, bN, bO, bP, y float64
	var z, bQ, jF, A, B float64
	bR = m.G0
	b = bR - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bS-(b+3696)) < 131073 {
		goto g
	}
	Fn8678(m, b+3696)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dU
	Fn10157(m, b+3680, b+1936, 125304, 5702928)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jq = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	d = e + base.I32_trunc_sat_f64_u(jq)
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bV + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695033466578796544
c:
	m.G0 = b + 5760
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bN
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bs
	id = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ig
	Fn10157(m, b+5744, b+704, 747848, 5703432)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn821(m, b+3536, l1, b+688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bv+-1) {
		goto M
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto i
	}
j:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iY
	Fn10157(m, b+5744, b+528, 747848, 5703720)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = k
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iZ
	if k == 0 {
		goto N
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if k != 7 {
		t = k
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		t = k
		B = A
		goto k
	}
N:
	t = 195
	B = float64(789624)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = t
	if t&4294967167 != 67 {
		goto O
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i1
P:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i6&4294967167 != 67 {
		goto Q
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i8
R:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = je
	Fn10157(m, b+3600, b+480, 724936, 5703792)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jg
	Fn9896(m, b+3584, b+464)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if jh&4294967167 != 67 {
		goto S
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jj
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = by
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695029824446529536
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4695030305482866688
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = u
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bz
	Fn10143(m, l0, 7, b+2752)
	a = m.M
	goto c
m:
	bN = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bK
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bi
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g2
	Fn10157(m, b+5744, b+1040, 747848, 5703936)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	Fn821(m, b+3504, l1, b+1024)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bl+-1) {
		goto T
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto o
	}
p:
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hL
	Fn10157(m, b+5744, b+864, 747848, 5704224)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bo
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hM
	if bo&4294967167 != 67 {
		goto U
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hO
V:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hT&4294967167 != 67 {
		goto W
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hV
X:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h1
	Fn10157(m, b+3616, b+816, 725136, 5704296)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h3
	Fn9896(m, b+3600, b+800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if h4&4294967167 != 67 {
		goto Y
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h6
Z:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bq
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695030511641296896
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4695030305482866688
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = br
	Fn10143(m, l0, 7, b+2496)
	a = m.M
	goto c
q:
	bK = float64(127448)
	goto n
d:
	bc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(R)
	S = e + R
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	jD = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gQ
	Fn10157(m, b+3616, b+368, 473728, 5703288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = p
	bd = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gU
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gV&4294967167 != 67 {
		goto aa
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gX
ab:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695029480849145856
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bI
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = a6
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gr
	Fn10157(m, b+3600, b+1760, 212688, 5705232)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if c9 != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
	jz = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	da = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jz))))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(da)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4607182418800017408
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a7
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gu != a7 {
		goto ae
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jA, float64(1)) == 0 {
		goto s
	}
af:
	bJ = float64(450568)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bJ
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gz
	jB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	de = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	Q = e + de
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gA
	jC = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jC
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gC
	Fn10157(m, b+3472, b+1696, 212688, 5705304)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gG
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gH&4294967167 != 67 {
		goto ah
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gJ
ai:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bb
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4695032848103505920
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4695032985542459392
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	bI = float64(315928)
	goto r
aj:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gi
	Fn10157(m, b+5744, b+1568, 747848, 5705448)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a2
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gj
	if a2&4294967167 != 67 {
		goto ak
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gl
al:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4695033672737226752
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	Fn10143(m, l0, 3, b+1952)
	a = m.M
	goto c
am:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a0
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gg
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c5 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c5 != 0 {
		goto aj
	}
	goto b
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4695033191700889600
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
an:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ge
	Fn9072(m, b+5744, b+1872)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aW
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if f8 != aW {
		goto ao
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(jy, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f7
	Fn9872(m, b+3648, b+1808)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto v
x:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695032367067168768
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aq:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f5
	Fn9072(m, b+5744, b+1488)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto x
ar:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fo
	Fn10157(m, b+5744, b+1376, 444352, 5704512)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cL = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cL == 0 {
		goto as
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	Fn10157(m, b+3648, b+1344, 722640, 5704584)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fr&4294967167 != 67 {
		goto at
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ft
au:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695031130116587520
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4695030717799727104
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2448)
	a = m.M
	goto c
av:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fm
	Fn9072(m, b+5744, b+1392)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto y
e:
	bK = float64(127432)
	goto n
aw:
	if v == 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fk
	cI = Fn10003(m, b+1056)
	a = m.M
	if cI != 0 {
		goto q
	}
	goto e
f:
	bN = float64(127440)
	goto h
ax:
	if ab == 0 {
		goto f
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fi
	cH = Fn10003(m, b+720)
	a = m.M
	if cH != 0 {
		goto m
	}
	goto f
ay:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	Fn10157(m, b+3664, b+400, 473728, 5703144)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if cA != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jt))))
	bE = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bE
	bG = bE
aA:
	if base.F64_eq(bG, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eK
	L = e + l1
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eL
	js = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = js
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eN
	Fn10157(m, b+3600, b+64, 45304, 5703072)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	Fn9870(m, b+3584, b+48, b+32, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if eS&4294967167 != 67 {
		goto aB
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eU
aC:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = as
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4695029068532285440
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4695029343410192384
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aD:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	Fn9072(m, b+5744, b+80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cr
aF:
	if K != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ao
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eB
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	ct = Fn10130(m, b+1920, b+1904)
	a = m.M
	if ct == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eD
	Fn10157(m, b+5744, b+1888, 747848, 5705376)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eE
	if aq&4294967167 != 67 {
		goto an
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eG
	goto u
L:
	if f != 195 {
		goto aG
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cm
aH:
	if J != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = al
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	co = Fn10130(m, b+1856, b+1840)
	a = m.M
	if co == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ey
	Fn10157(m, b+5744, b+1824, 212688, 5705160)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = an
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ez
	if base.I32_wrap_i64(an) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cq = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jr))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(cq)
	goto v
K:
	if f != 195 {
		goto aI
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ci
aJ:
	I = H & 65535
	if I == 105 {
		goto am
	}
	if I != 110 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ai
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ep
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	ck = Fn10130(m, b+1536, b+1520)
	a = m.M
	if ck == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = er
	Fn10157(m, b+5744, b+1504, 748272, 5705088)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ak
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = es
	if ak&4294967167 != 67 {
		goto aq
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eu
	goto x
J:
	if f != 195 {
		goto aK
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cc
aL:
	if G != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	ce = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ce == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ei
	Fn10157(m, b+5744, b+1440, 444352, 5704368)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	cg = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cg == 0 {
		goto ar
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ek
	Fn10157(m, b+3648, b+1408, 142880, 5704440)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if el&4294967167 != 67 {
		goto av
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = en
	goto y
F:
	if f != 195 {
		goto aM
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b8
aN:
	if F != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ac
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eb
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	ca = Fn10130(m, b+1104, b+1088)
	a = m.M
	if ca == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ed
	Fn10157(m, b+5744, b+1072, 723208, 5703864)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = v
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ee
	if 1 < uint64(v+-1) {
		goto aw
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b4
aP:
	if E != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Z
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d7
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b6 = Fn10130(m, b+768, b+752)
	a = m.M
	if b6 == 0 {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d9
	Fn10157(m, b+3664, b+736, 723208, 5703360)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(ab+-1) {
		goto ax
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b0
aR:
	if D != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = V
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d3
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	b2 = Fn10130(m, b+432, b+416)
	a = m.M
	if b2 != 0 {
		goto ay
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = X
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	b3 = Fn10130(m, b+160, b+144)
	a = m.M
	if b3 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695033466578796544
	goto c
H:
	if f != 195 {
		goto aS
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bW
aT:
	if C != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bY = Fn10130(m, b+128, b+112)
	a = m.M
	if bY == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	Fn10157(m, b+3664, b+96, 232304, 5703000)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if dZ&4294967167 != 67 {
		goto aD
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d1
	goto A
aS:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bX
	goto aT
aQ:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b1
	goto aR
aO:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b5
	goto aP
aM:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b9
	goto aN
aK:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cd
	goto aL
aI:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cj
	goto aJ
aG:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cn
	goto aH
aE:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cs
	goto aF
aB:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b))) = eW
	Fn9072(m, b+5744, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aC
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(N)
	O = e + N
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	ju = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e5
	Fn10157(m, b+3584, b+272, 473728, 5703216)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	Fn9878(m, b+3568, b+256, b+240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	Fn9870(m, b+5744, b+224, b+208, b+192)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jv
	if aw&4294967167 != 67 {
		goto aU
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fd
aV:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fg
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695029068532285440
	Fn10143(m, l0, 3, b+3088)
	a = m.M
	goto c
aW:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bF) != 1 {
		goto d
	}
	goto z
az:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e2
	Fn9872(m, b+3648, b+384)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if at != 1 {
		goto aW
	}
	bG = bF
	goto aA
aU:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	Fn9072(m, b+3136, b+176)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aV
as:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fx
	Fn10157(m, b+5744, b+1312, 444352, 5704656)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cP = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cP == 0 {
		goto aX
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fz
	Fn10157(m, b+3648, b+1280, 206696, 5704728)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fA&4294967167 != 67 {
		goto aY
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fC
aZ:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695031542433447936
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fv
	Fn9072(m, b+5744, b+1328)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto au
aX:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fG
	Fn10157(m, b+5744, b+1248, 444352, 5704800)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cT = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cT == 0 {
		goto a0
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fI
	Fn10157(m, b+3648, b+1216, 137896, 5704872)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fJ&4294967167 != 67 {
		goto a1
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fL
a2:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695031886030831616
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
aY:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fE
	Fn9072(m, b+5744, b+1264)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fO
	jx = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = jx
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fQ
	Fn10157(m, b+3632, b+1184, 444352, 5704944)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fU
	Fn9878(m, b+5744, b+1168, b+1152)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if x == 0 {
		goto B
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if x != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bH
a4:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if fZ&4294967167 != 67 {
		goto a5
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f1
a6:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694891698298290176
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
a1:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fN
	Fn9072(m, b+5744, b+1200)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a2
B:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fW
	Fn10157(m, b+3600, b+1136, 444352, 5705016)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fY
	goto a4
a5:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f3
	Fn9072(m, b+5744, b+1120)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto a6
w:
	bI = float64(450568)
	goto r
ao:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gc
	c2 = Fn10149(m, b+1792, b+1776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 1 {
		goto t
	}
	goto w
ak:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gn
	Fn9072(m, b+5744, b+1552)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto al
ac:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gt
	Fn9872(m, b+3584, b+1744)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ad
s:
	bJ = float64(468936)
	goto ag
ae:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gy
	dc = Fn10149(m, b+1728, b+1712)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 1 {
		goto af
	}
	goto s
ah:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gL
	Fn9072(m, b+5744, b+1616)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ai
aa:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	Fn9072(m, b+5744, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ab
o:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g6
	Fn10157(m, b+5744, b+992, 747848, 5704008)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g7
	if bm&4294967167 != 67 {
		goto a7
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g9
a8:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if he&4294967167 != 67 {
		goto a9
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hg
ba:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hm
	Fn10157(m, b+3616, b+944, 725136, 5704080)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ho
	Fn9896(m, b+3600, b+928)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hp&4294967167 != 67 {
		goto bb
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hr
bc:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hx
	Fn10157(m, b+3568, b+896, 760424, 5704152)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if hy&4294967167 != 67 {
		goto bd
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hA
be:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4695030511641296896
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695030168043913216
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bn
	jE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hH
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2608)
	a = m.M
	goto c
T:
	if bl == 0 {
		goto p
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g4
	dn = Fn10003(m, b+1008)
	a = m.M
	if dn == 0 {
		goto p
	}
	goto o
a7:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hb
	Fn9072(m, b+5744, b+976)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
a9:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hi
	Fn9072(m, b+5744, b+960)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ba
bb:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ht
	Fn9072(m, b+5744, b+912)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bc
bd:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hC
	Fn9072(m, b+5744, b+880)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto be
U:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hQ
	Fn9072(m, b+5744, b+848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto V
W:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hX
	Fn9072(m, b+5744, b+832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto X
Y:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h8
	Fn9072(m, b+5744, b+784)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto Z
i:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ik
	Fn10157(m, b+5744, b+656, 747848, 5703504)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = i
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = il
	if i == 0 {
		goto bf
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if i != 7 {
		r = i
		z = y
		goto C
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		r = i
		z = y
		goto C
	}
bf:
	r = 195
	z = float64(789624)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = r
	if r&4294967167 != 67 {
		goto bg
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = in
bh:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if is&4294967167 != 67 {
		goto bi
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iu
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iA
	Fn10157(m, b+3600, b+608, 724936, 5703576)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iC
	Fn9896(m, b+3584, b+592)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if iD&4294967167 != 67 {
		goto bk
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iF
bl:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iL
	Fn10157(m, b+5744, b+560, 760424, 5703648)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if s == 0 {
		goto bm
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if s != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4695023296096239616
bn:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iN
bo:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4695029824446529536
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695030168043913216
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = j
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bw
	jF = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iU
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2864)
	a = m.M
	goto c
M:
	if bv == 0 {
		goto j
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ii
	dE = Fn10003(m, b+672)
	a = m.M
	if dE == 0 {
		goto j
	}
	goto i
bg:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ip
	Fn9072(m, b+5744, b+640)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bh
bi:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iw
	Fn9072(m, b+5744, b+624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bj
bk:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iH
	Fn9072(m, b+5744, b+576)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bl
bp:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iP
	Fn9072(m, b+3136, b+544)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	if s&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	Fn9072(m, b+5744, b+512)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto P
Q:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ja
	Fn9072(m, b+5744, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto R
S:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jl
	Fn9072(m, b+5744, b+448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dq, b, dr, ds, c, e, f, dt, du, dv, dw, aw, ax, ay, dx, w int32
	var x, g, az, l, aA, y, dy, z, ac, dz, aB, aC, aD, dA, dB, aE int32
	var A, dC, B, ad, dD, aF, aG, aH, dE, dF, aI, aJ, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, aK, C, dO, D, ae, dP, aL, aM, aN, dQ, aO, dR int32
	var aP, dS, E, dT, aQ, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var aR, h, d5, d6, d7, d8, d9, ea, eb, F, ec, aS, G, ed, H, af int32
	var ee, aT, aU, aV, ef, aW, eg, aX, eh, I, ei, aY, ej, ek, el, em int32
	var aZ, J, en, eo, a0, K, a1, ag, ep, eq, n, a2, a3, er, es, et int32
	var a4, a5, a6, a7, a8, eu, a9, ba, ev, ew, o, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, bb, L, eH, N, ah, eI, bc, bd, be, eJ, eK int32
	var bf, bg, eL, O, eM, bh, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, bi, P, eY, eZ, bj, Q, bk, ai, e0, e1, p, bl, bm, e2, e3 int32
	var e4, bn, bo, bp, bq, br, e5, bs, bt, e6, e7, e8, e9, bu, R, fa int32
	var S, aj, fb, bv, bw, bx, fc, T, fd, by, fe, ff, fg, fh, fi int32
	var d, bz, bA, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, bB, bC, bD, bE, fx, fy, ak, al, U, fz, fA, fB, fC, am, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bF, bG, q, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, bH int64
	var f6, f7, f8, f9, bI, ga, gb, gc, gd, bJ, ge, gf, gg, gh, gi, gj int64
	var gk, gl, bK, bL, bM, gm, gn, gp, gq, gr, gs, bN, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, bO, bP, gG, gH, bQ, bR, bS int64
	var bT, gI, gJ, bU, bV, bW, bX, gK, gL, bY, bZ, gM, gN, gO, gP, gQ int64
	var gR, gS, gT, b0, gU, gV, an, i, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, b1, b2, he, b3, hf, hg int64
	var hh, hi, hj, b4, hk, hl, hm, hn, ho, hp, hq, hr, b5, b6, b7, hs int64
	var b8, b9, ht, hu, hv, hw, hx, ca, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, hI, hJ, hK, ao, ap, cb, cc, hL, hM, hN, hO, hP, hQ, cd int64
	var ce, hR, hS, hT, hU, cf, cg, hV, hW, hX, hY, hZ, h0, ch, ci, h1 int64
	var h2, h3, h4, cj, V, ck, h5, h6, h7, h8, h9, ia, cl, cm, cn, ib int64
	var ic, id, co, ie, ig, cp, cq, cr, cs, ih, ii, ij, ik, il, im, in int64
	var io, ct, cu, ip, iq, ir, is, it, iu, iv, iw, ix, iy, cv, cw, iz int64
	var iA, iB, iC, iD, iE, iF, iG, cx, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var cy, cz, cA, iP, cB, cC, iQ, iR, iS, cD, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, W, cE, cF, i6, i7, i8, i9, cG, X int64
	var cH, ja, jb, jc, jd, cI, Y, cJ, je, jf, jg, jh, cK, Z, cL, ji int64
	var jj, jk, jl, cM, aa, cN, jm, jn, jo, jp, cO, ab, cP, jq, jr, js int64
	var jt, aq, ar, cQ, cR, ju, jv, jw, jx, jy, jz, jA, jB, cS, cT, jC int64
	var jD, jE, jF, cU, cV, jG, jH, jI, jJ, jK, jL, jM, jN, cW, cX, jO int64
	var jP, jQ, jR, cY, cZ, jS, jT, jU, jV, c0, jW, jX, jY, jZ, j0, j1 int64
	var j2, j3, c1, c2, j4, j5, j6, j7, j8, c3, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, c4 int64
	var km, kn, as, ko, kp, at, c5, kq, kr, ks, kt, ku, kv, c6, c7, c8 float64
	var c9, da, db, kw, kx, ky, kz, kA, dc, dd, r, de, df, kB, kC, kD float64
	var kE, kF, s, j, t, kG, dg, au, dh, di, dj, dk, dl, kH, kI, kJ float64
	var kK, kL, u, k, v, kM, dm, av, dn, kN, do, dp, kO, kP, kQ, kR float64
	_ = dF
	dq = m.G0
	b = dq - 5344
	m.G0 = b
	if 33030144 <= uint32(b+3280) {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dr-(b+3280)) < 131073 {
		goto m
	}
	Fn8678(m, b+3280)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	f = c + e
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = km
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bz)
	if uint32(base.I32_wrap_i64(bz)) < 3 {
		goto S
	}
	Fn10056(m, e)
	a = m.M
S:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bA == 0 {
		goto n
	}
	if bA != 7 {
		goto T
	}
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(kn) == 0 {
		goto n
	}
T:
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fk
	Fn10157(m, b+3248, b+2416, 304016, 3488136)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fo
	Fn10157(m, b+3216, b+2400, 304040, 3488208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fs
	Fn10157(m, b+3184, b+2384, 305088, 3488280)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fw
	Fn10157(m, b+5328, b+2368, 304064, 3488352)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bB = 0
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if bC == bB {
		goto U
	}
	ak = bC
	at = as
o:
	c5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = c5
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(al)
	U = al & 4294967295
	w = base.I32_wrap_i64(al)
	if uint32(w) < 3 {
		goto V
	}
	Fn10056(m, e)
	a = m.M
V:
	x = base.I32_trunc_sat_f64_u(c5)
	g = c + x
	az = 72
	l = base.I32_wrap_i64(U)
b:
	aA = 0
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz == 7 {
		goto W
	}
	y = aA
X:
	if y == 0 {
		z = aA
		goto Y
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dy
Y:
	if z == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+3488496+z<<2&28)))
	if int32(uint32(ac)>>16) != z {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aB = c + dz
	aC = ac & 65535
	aD = aC << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fA
	kr = *(*float64)(unsafe.Add(a, uint32(aB+aD+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kr
Z:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = am
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fD
	if am == 0 {
		goto q
	}
	if am != 7 {
		goto aa
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(ks) == 0 {
		goto q
	}
aa:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fF
	Fn10157(m, b+3152, b+2320, 262944, 3488568)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fJ
	aE = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto ab
	}
	A = aE
ac:
	if A == 0 {
		B = aE
		goto ad
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dC
ad:
	if B == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+3488640+B<<2&28)))
	if int32(uint32(ad)>>16) != B {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aF = c + dD
	aG = ad & 65535
	aH = aG << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fL
	ku = *(*float64)(unsafe.Add(a, uint32(aF+aH+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ku
ae:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bF
	q = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	dF = base.B2i32(q == 0)
	if q == 0 {
		goto s
	}
	if q != 7 {
		goto af
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(kv) == 0 {
		goto s
	}
af:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fP
ag:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fT
	Fn9891(m, b+3072, b+2288, b+2272)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fV
	Fn10157(m, b+3056, b+2256, 124360, 3488712)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fY
	Fn9933(m, b+3088, b+2240, b+2224, b+2208, b+2192, b+2176)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bH+-1) {
		goto ah
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) == 1 {
		goto t
	}
u:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	m.G0 = b + 5344
	return
a:
	return
n:
	Fn10017(m, 42, 96968)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if base.I32_trunc_sat_f64_u(as) != 0 {
		ak = bB
		at = as
		goto o
	}
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bD
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(ax)
	ay = c + ax
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+1232)))
	ko = *(*float64)(unsafe.Add(a, uint32(ay)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bE
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fx
	Fn10157(m, b+3120, b+2352, 302120, 3488424)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	kp = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	ak = fy
	at = kp
	goto o
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	y = base.I32_trunc_sat_f64_u(kq)
	goto X
p:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fC
	Fn9162(m, b+5328, b+2336, 245536, 3488496)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto Z
c:
	if q == 0 {
		goto b
	}
	if q != 7 {
		goto aj
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(kN) == 0 {
		goto b
	}
aj:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jV
	Fn9889(m, b+2448, b+160, b+144)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(c0+-1) {
		goto ak
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		goto b
	}
al:
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jZ
	bu = 0
	kO = *(*float64)(unsafe.Add(a, uint32(l2)))
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j0 == 7 {
		goto am
	}
	R = bu
an:
	if R == 0 {
		S = bu
		goto ao
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fa
ao:
	if S == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+3489720+S<<2&28)))
	if int32(uint32(aj)>>16) != S {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bv = c + fb
	bw = aj & 65535
	bx = bw << 3
	j1 = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j1
	kP = *(*float64)(unsafe.Add(a, uint32(bv+bx+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kP
ap:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = at
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j5
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	Fn9120(m, b+5328, 2)
	a = m.M
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j8
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	T = c + base.I32_trunc_sat_f64_u(kR)
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(j6)
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = kQ
	fd = 1
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(fd)
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if by != 0 {
		goto aq
	}
	fe = Fn10115(m, 305248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(fe)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kb
	Fn9394(m, b+5328, b+96, 2223456, b+80)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
ar:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ke
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b))) = kl
	Fn9933(m, b+5328, b+64, b+48, b+32, b+16, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto b
e:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gT
	Fn4175(m, b+5328, b+1712)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if 1 < uint64(b0+-1) {
		goto as
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto w
	}
x:
	cl = 4681370866372575232
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	Fn9239(m, b+5328, b+1152, -498112278)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cn
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ib
	if base.I32_wrap_i64(cn) != 6 {
		goto at
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = id
	Fn8778(m, b+2736, b+1056)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(co+-1) {
		goto au
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto y
	}
z:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	iz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iA = *(*int64)(unsafe.Add(a, uint32(l4)))
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iz
	Fn9870(m, b+5328, b+944, b+928, b+912)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iE
av:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iG
aw:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(cx+-1) {
		goto ax
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto A
	}
B:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = W
	cE = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cE
	cF = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = W
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	Fn4177(m, b+5328, e, b+736, b+720, b+704, b+688)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cG = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cG
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = X
	cH = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cH
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jd
	Fn4177(m, b+5328, e, b+672, b+656, b+640, b+624)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cI = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cI
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Y
	cJ = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cJ
	je = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jh
	Fn4177(m, b+5328, e, b+608, b+592, b+576, b+560)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cK = 4684265330732695552
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cK
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Z
	cL = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jl
	Fn4177(m, b+5328, e, b+544, b+528, b+512, b+496)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cM = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cM
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aa
	cN = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jp
	Fn4178(m, b+5328, e, b+480, b+464, b+448, b+432)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cO = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cO
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ab
	cP = 4684265330732695552
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jt
	Fn4178(m, b+5328, e, b+416, b+400, b+384, b+368)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if eW != 1 {
		goto az
	}
	if w == az {
		goto aA
	}
	if w == 81 {
		goto aB
	}
	if w != 0 {
		goto aC
	}
	Fn10017(m, 42, 96824)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bO
	bP = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bP
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gH
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bO
	Fn4177(m, b+5328, e, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bS = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bT
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gJ
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bV
	Fn4177(m, b+5328, e, b+1872, b+1856, b+1840, b+1824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bW = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bX
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gL
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bZ
	Fn4177(m, b+5328, e, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if U == 0 {
		goto aD
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gP
	Fn9166(m, b+5328, b+1744, 149920, b+1728, 3489144, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gR
	goto c
q:
	Fn10017(m, 42, 96968)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	A = base.I32_trunc_sat_f64_u(kt)
	goto ac
r:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fN
	Fn9162(m, b+5328, b+2304, 304992, 3488640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto ae
s:
	aI = 0
	aJ = Fn10106(m, aI, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(aJ)
	goto ag
t:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f9
	Fn4174(m, b+5328, b+2144)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if 1 < uint64(bI+-1) {
		goto aE
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto C
	}
	goto e
ah:
	if bH == 0 {
		goto u
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f7
	dJ = Fn10003(m, b+2160)
	a = m.M
	if dJ == 0 {
		goto u
	}
	goto t
C:
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gd
	Fn10157(m, b+3168, b+2112, 149920, 3488784)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(bJ+-1) {
		goto aF
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto D
	}
	goto f
aE:
	if bI == 0 {
		goto e
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gb
	dL = Fn10003(m, b+2128)
	a = m.M
	if dL == 0 {
		goto e
	}
	goto C
D:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gh
	aK = 0
	kw = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto aG
	}
	C = aK
aH:
	if C == 0 {
		D = aK
		goto aI
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dO
aI:
	if D == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+3488856+D<<2&28)))
	if int32(uint32(ae)>>16) != D {
		goto E
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aL = c + dP
	aM = ae & 65535
	aN = aM << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gj
	kx = *(*float64)(unsafe.Add(a, uint32(aL+aN+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kx
aJ:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(aO)
	dR = *(*int32)(unsafe.Add(a, uint32(c+aO)))
	aP = c + dR
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+1232)))
	ky = *(*float64)(unsafe.Add(a, uint32(aP)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bM
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gm
	Fn10157(m, b+3040, b+2064, 301576, 3488928)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gr
	kz = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	Fn9120(m, b+2992, 2)
	a = m.M
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	E = c + base.I32_trunc_sat_f64_u(kA)
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(gs)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = kz
	dT = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(dT)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if aQ != 0 {
		goto aK
	}
	dU = Fn10115(m, 305128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(dU)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bN
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gv
	Fn9394(m, b+5328, b+2048, 2223096, b+2032)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aL:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gF
	Fn9933(m, b+5328, b+2016, b+2000, b+1984, b+1968, b+1952)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
aF:
	if bJ == 0 {
		goto f
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gf
	dN = Fn10003(m, b+2096)
	a = m.M
	if dN == 0 {
		goto f
	}
	goto D
aG:
	C = base.I32_trunc_sat_f64_u(kw)
	goto aH
E:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gl
	Fn9162(m, b+5328, b+2080, 245448, 3488856)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aQ)
	goto aL
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	an = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if l != az {
		goto aM
	}
	if an != 1 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto F
	}
	h = base.I32_trunc_sat_f64_u(r)
aN:
	if 2147483646 < uint32(h) {
		goto G
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto G
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d5) <= uint32(h) {
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(d6) <= uint32(h) {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+d7+h<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = b2
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = he
	if base.I32_wrap_i64(b2) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(x)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b3
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hf
	Fn9424(m, b+5328, b+1584, h)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hh
aP:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hj
	F = 1
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(b4+-1) {
		goto aQ
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto H
	}
k:
	if F == 0 {
		goto aR
	}
	if l == 72 {
		goto aS
	}
	if l == 81 {
		goto aT
	}
	if l != 0 {
		goto aU
	}
	Fn10017(m, 42, 96824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if b0 == 0 {
		goto x
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gV
	d4 = Fn10003(m, b+1696)
	a = m.M
	if d4 == 0 {
		goto x
	}
	goto w
h:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b1
	goto i
g:
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hb
	Fn9878(m, b+5328, b+1648, b+1632)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hd
	F = base.B2i32(base.I32_wrap_i64(an) == 1)
	goto j
aM:
	if l&-129 != 67 {
		goto g
	}
	if an != 1 {
		goto g
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g5
	Fn9060(m, b+5328, b+1680, b+1664)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g7
	F = 1
	goto j
F:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aV
	}
	aR = 0
aW:
	h = aR
	goto aN
aV:
	aR = -1
	goto aW
G:
	gW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gZ
	Fn9878(m, b+5328, b+1616, b+1600)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g1
	F = 1
	goto j
aO:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
H:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hn
	aS = 0
	kB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ho == 7 {
		goto aX
	}
	G = aS
aY:
	if G == 0 {
		H = aS
		goto aZ
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = ed
aZ:
	if H == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3489216+H<<2&28)))
	if int32(uint32(af)>>16) != H {
		goto I
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	aT = c + ee
	aU = af & 65535
	aV = aU << 3
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hp
	kC = *(*float64)(unsafe.Add(a, uint32(aT+aV+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kC
a0:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(aW)
	eg = *(*int32)(unsafe.Add(a, uint32(c+aW)))
	aX = c + eg
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+1232)))
	kD = *(*float64)(unsafe.Add(a, uint32(aX)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b7
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hs
	Fn10157(m, b+5328, b+1536, 301616, 3489288)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b8
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hu
	kE = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	Fn9120(m, b+5328, 2)
	a = m.M
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = hx
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	I = c + base.I32_trunc_sat_f64_u(kF)
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(hv)
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = kE
	ei = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ei)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if aY != 0 {
		goto a1
	}
	ej = Fn10115(m, 305176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(ej)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ca
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hA
	Fn9394(m, b+5328, b+1520, 2223240, b+1504)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
a2:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hD
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hK
	Fn9933(m, b+5328, b+1488, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto k
aQ:
	if b4 == 0 {
		goto k
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hl
	ec = Fn10003(m, b+1568)
	a = m.M
	if ec == 0 {
		goto k
	}
	goto H
aX:
	G = base.I32_trunc_sat_f64_u(kB)
	goto aY
I:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hr
	Fn9162(m, b+5328, b+1552, 245448, 3489216)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto a0
a1:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(aY)
	goto a2
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = 4683250481500258304
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cj
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = V
	ck = 4685336804813963264
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = V
	h5 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ck
	Fn4177(m, b+5328, e, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
aR:
	if U == 0 {
		goto a3
	}
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ch
	ci = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ci
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ch
	Fn9292(m, b+3024, b+1408, b+1392, b+1376)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	o = b + 3024
	goto d
aU:
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cf
	cg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cg
	hV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(l4)))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hV
	Fn9292(m, b+5328, b+1264, b+1248, b+1232)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = h0
	o = b + 3152
	goto d
aT:
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cd
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cd
	Fn9062(m, b+2832, b+1360)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	t = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto J
	}
	K = base.I32_trunc_sat_f64_u(t)
a4:
	if base.F64_ne(t, base.F64_convert_i32_u(K)) != 0 {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 != -1 {
		a8 = a1
		goto a5
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hS
	ag = b + 1344
	ep = 0
	eq = m.G0
	n = eq - 16
	m.G0 = n
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	kG = *(*float64)(unsafe.Add(a, uint32(ag)))
	a3 = a2 + base.I32_trunc_sat_f64_u(kG)
	er = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	es = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	et = *(*int32)(unsafe.Add(a, uint32(er-es+a2)))
	if et&2147483647 == 2147483646 {
		a7 = ep
		goto a6
	}
	hT = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hU
	a4 = Fn9061(m, n)
	a = m.M
	a5 = 0
	if a5 < a4 {
		goto a7
	}
	a6 = a5
a8:
	a7 = a6
a6:
	m.G0 = n + 16
	a8 = a7
a5:
	if uint32(a8) <= uint32(K) {
		goto K
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ba:
	*(*uint8)(unsafe.Add(a, uint32(c+eu+K)+4)) = uint8(ba)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4607182418800017408
	o = b + 3152
	goto d
aS:
	s = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto L
	}
	J = base.I32_trunc_sat_f64_u(s)
bb:
	if 2147483646 < uint32(J) {
		goto M
	}
	if base.F64_ne(s, base.F64_convert_i32_u(J)) != 0 {
		goto M
	}
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ao
	Fn10112(m, x, J, b+1280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ap
bc:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hQ
	o = b + 3152
	goto d
L:
	if base.F64_gt(s, float64(0)) != 0 {
		goto bd
	}
	aZ = 0
be:
	J = aZ
	goto bb
bd:
	aZ = -1
	goto be
M:
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cb
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cc
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cb
	Fn9292(m, b+3136, b+1328, b+1312, b+1296)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto bc
J:
	if base.F64_gt(t, float64(0)) != 0 {
		goto bf
	}
	a0 = 0
bg:
	K = a0
	goto a4
bf:
	a0 = -1
	goto bg
a7:
	a6 = a4
	goto a8
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		a9 = 0
		goto bh
	}
	dg = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dg)), j)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bi
	}
	dh = au
bj:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dh))
bh:
	ba = a9
	goto ba
bi:
	dh = base.F64_add(au, dg)
	goto bj
at:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ct
	Fn10157(m, b+3008, b+1136, 96720, 6207432)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = it
	Fn9876(m, b+5328, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iy
	goto aw
y:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cp
	Fn10157(m, b+5328, b+1024, 96720, 3489360)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cr
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = im
	Fn9876(m, b+5328, b+1008, b+992, b+976, b+960)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = io
	goto av
au:
	if co == 0 {
		goto z
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ig
	eA = Fn10003(m, b+1040)
	a = m.M
	if eA == 0 {
		goto z
	}
	goto y
A:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iK
	bb = 0
	kH = *(*float64)(unsafe.Add(a, uint32(l2)))
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iL == 7 {
		goto bk
	}
	L = bb
bl:
	if L == 0 {
		N = bb
		goto bm
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eH
bm:
	if N == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3489432+N<<2&28)))
	if int32(uint32(ah)>>16) != N {
		goto N
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bc = c + eI
	bd = ah & 65535
	be = bd << 3
	iM = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iM
	kI = *(*float64)(unsafe.Add(a, uint32(bc+be+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kI
bn:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+eK)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(bf)
	bg = c + bf
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+1232)))
	kJ = *(*float64)(unsafe.Add(a, uint32(bg)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iP
	Fn10157(m, b+5328, b+864, 301616, 3489504)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cB
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iR
	Fn9120(m, b+2976, 2)
	a = m.M
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	O = c + base.I32_trunc_sat_f64_u(kK)
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = kL
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(iS)
	eM = 1
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(eM)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if bh != 0 {
		goto bo
	}
	eN = Fn10115(m, 305200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(eN)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iV
	Fn9394(m, b+5328, b+848, 2223312, b+832)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
bp:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iY
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i5
	Fn9933(m, b+5328, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto ay
ax:
	if cx == 0 {
		goto B
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iI
	eG = Fn10003(m, b+896)
	a = m.M
	if eG == 0 {
		goto B
	}
	goto A
bk:
	L = base.I32_trunc_sat_f64_u(kH)
	goto bl
N:
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iO
	Fn9162(m, b+5328, b+880, 245448, 3489432)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bn
bo:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(bh)
	goto bp
az:
	if U == 0 {
		goto ai
	}
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cW
	cX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cX
	jO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jP = *(*int64)(unsafe.Add(a, uint32(l4)))
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jO
	Fn9292(m, b+5328, b+352, b+336, b+320)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cY
	goto c
l:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jN
	goto c
aC:
	cU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cU
	cV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cV
	jG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jH = *(*int64)(unsafe.Add(a, uint32(l4)))
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jG
	Fn9292(m, b+5328, b+208, b+192, b+176)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jL
	goto l
aB:
	cS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cS
	cT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cS
	Fn9062(m, b+2832, b+304)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	v = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto O
	}
	Q = base.I32_trunc_sat_f64_u(v)
bq:
	if base.F64_ne(v, base.F64_convert_i32_u(Q)) != 0 {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if bk != -1 {
		br = bk
		goto br
	}
	jC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jD
	ai = b + 288
	e0 = 0
	e1 = m.G0
	p = e1 - 16
	m.G0 = p
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	kM = *(*float64)(unsafe.Add(a, uint32(ai)))
	bm = bl + base.I32_trunc_sat_f64_u(kM)
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(e2-e3+bl)))
	if e4&2147483647 == 2147483646 {
		bq = e0
		goto bs
	}
	jE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(p))) = jF
	bn = Fn9061(m, p)
	a = m.M
	bo = 0
	if bo < bn {
		goto bt
	}
	bp = bo
bu:
	bq = bp
bs:
	m.G0 = p + 16
	br = bq
br:
	if uint32(br) <= uint32(Q) {
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bw:
	*(*uint8)(unsafe.Add(a, uint32(c+e5+Q)+4)) = uint8(bt)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4607182418800017408
	goto l
aA:
	u = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	P = base.I32_trunc_sat_f64_u(u)
bx:
	if 2147483646 < uint32(P) {
		goto R
	}
	if base.F64_ne(u, base.F64_convert_i32_u(P)) != 0 {
		goto R
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn10112(m, x, P, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ar
by:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jB
	goto l
Q:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bz
	}
	bi = 0
bA:
	P = bi
	goto bx
bz:
	bi = -1
	goto bA
R:
	cQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cQ
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cR
	ju = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jv = *(*int64)(unsafe.Add(a, uint32(l4)))
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ju
	Fn9292(m, b+5328, b+272, b+256, b+240)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jz
	goto by
O:
	if base.F64_gt(v, float64(0)) != 0 {
		goto bB
	}
	bj = 0
bC:
	Q = bj
	goto bq
bB:
	bj = -1
	goto bC
bt:
	bp = bn
	goto bu
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bs = 0
		goto bD
	}
	dm = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), dm)), k)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bE
	}
	dn = av
bF:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
bD:
	bt = bs
	goto bw
bE:
	dn = base.F64_add(av, dm)
	goto bF
ak:
	if c0 == 0 {
		goto b
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jX
	e9 = Fn10003(m, b+128)
	a = m.M
	if e9 == 0 {
		goto b
	}
	goto al
am:
	R = base.I32_trunc_sat_f64_u(kO)
	goto an
v:
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j3
	Fn9162(m, b+5328, b+112, 245448, 3489720)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(by)
	goto ar
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, b, bS, bT, bU, f, e, d, bV, bW, bX, D, bY, bZ, b0, b1 int32
	var E, b2, b3, b4, b5, F, b6, b7, b8, b9, G, ca, cb, cc, cd, H int32
	var ce, cf, cg, ch, ci, cj, I, J, ck, cl, cm, cn, K, co, cp, cq int32
	var cr, cs, L, ct, cu, cv, N, cw, cx, cy, cz, cA, cB, cC, O, P int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, Q, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, R, df, dg, dh, S, T, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS int32
	var c, dT, dU, U, dV, dW, V, dX, dY, dZ, d0, d1, W, d2, d3, X int64
	var Y, d4, d5, Z, aa, d6, d7, ab, d8, d9, ac, ad, ea, eb, ae, ec int64
	var ed, u, ee, af, ef, eg, ag, eh, ei, ah, ai, ej, ek, el, em, en int64
	var aj, eo, ep, ak, eq, er, al, es, et, eu, am, ev, ew, an, ex, ey int64
	var ao, ez, ap, eA, eB, aq, eC, eD, ar, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, k, eO, eP, eQ, eR, eS, eT, eU, eV, eW, as, at, v int64
	var eX, eY, eZ, e0, e1, e2, au, e3, e4, e5, av, aw, e6, e7, l, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, ax, fh, fi, fj, fk, fl, fm, fn int64
	var ay, az, aA, fo, fp, aB, aC, fq, fr, fs, ft, fu, fv, fw, aD, aE int64
	var aF, fx, fy, aG, aH, fz, fA, fB, fC, fD, fE, fF, aI, aJ, aK, fG int64
	var fH, aL, aM, fI, fJ, fK, fL, fM, fN, fO, aN, aO, aP, fP, fQ, fR int64
	var fS, fT, fU, fV, w, fW, fX, fY, fZ, f0, f1, f2, f3, f4, aQ, aR int64
	var aS, f5, f6, aT, aU, aV, f7, f8, aW, f9, ga, gb, gc, gd, ge, gf int64
	var aX, aY, aZ, a0, gg, gh, a1, gi, gj, a2, gk, gl, gm, gn, gp, a3 int64
	var a4, a5, a6, gq, gr, gs, gt, gu, a7, gv, gw, gx, gy, gz, a8, gA int64
	var gB, gC, gD, n, a9, ba, gE, gF, gG, gH, gI, gJ, gK, gL, gM, bb int64
	var bc, o, gN, gO, gP, gQ, bd, gR, gS, gT, p, be, bf, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, bg, bh, bi, x, g3, g4, g5, bj, bk, bl int64
	var g6, g7, g8, g9, bm, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, bn, bo, g, hG, hH, hI, hJ, bp, hK, hL, hM int64
	var hN, bq, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, br, bs, q, ib, ic, id, ie int64
	var bt, y, ig, ih, ii, bu, bv, bw, ij, ik, il, im, h, in, r, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, i, iT int64
	var iU, iV, iW, bx, iX, iY, iZ, i0, i1, j, i2, s, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, by, bz, t, jp, jq, jr, js, bA int64
	var jt, bB, bC, bD, bE, ju, jv, jw, bF, bG, bH, jx, jy, jz, bI, jA float64
	var bJ, jB, jC, bK, jD, jE, bL, bM, bN, bO, bP, bQ, z, A, jF, B float64
	var C float64
	bR = m.G0
	b = bR - 5776
	m.G0 = b
	if 33030144 <= uint32(b+3712) {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bS-(b+3712)) < 131073 {
		goto g
	}
	Fn8678(m, b+3712)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dU
	Fn10157(m, b+3696, b+1936, 125304, 5689104)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	d = e + base.I32_trunc_sat_f64_u(jt)
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bV + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694965228138397696
c:
	m.G0 = b + 5776
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = y
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ii
	Fn10157(m, b+5760, b+704, 747848, 5689608)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	Fn5351(m, b+3536, l1, b+688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bw+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i1
	Fn10157(m, b+5760, b+528, 747848, 5689896)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = j
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = i2
	if j == 0 {
		goto M
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3680))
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
M:
	s = 195
	C = float64(782744)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = s
	if s&4294967167 != 67 {
		goto N
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = i4
O:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i9&4294967167 != 67 {
		goto P
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jb
Q:
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jh
	Fn10157(m, b+3616, b+480, 724936, 5689968)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jj
	Fn9896(m, b+3600, b+464)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if jk&4294967167 != 67 {
		goto R
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jm
l:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bz
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694970656977059840
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4694971206732873728
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = t
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bA
	Fn10143(m, l0, 7, b+2768)
	a = m.M
	goto c
m:
	y = 67
	bO = float64(287552)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = x
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g5
	Fn10157(m, b+5760, b+1040, 747848, 5690112)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	Fn5351(m, b+3504, l1, b+1024)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bl+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hN
	Fn10157(m, b+5760, b+864, 747848, 5690400)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bq
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hO
	if bq&4294967167 != 67 {
		goto T
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hQ
U:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hV&4294967167 != 67 {
		goto V
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hX
W:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h3
	Fn10157(m, b+3632, b+816, 725136, 5690472)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h5
	Fn9896(m, b+3616, b+800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if h6&4294967167 != 67 {
		goto X
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h8
Y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bs
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694971344171827200
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4694971206732873728
	id = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = q
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bt
	Fn10143(m, l0, 7, b+2512)
	a = m.M
	goto c
q:
	x = 67
	bL = float64(287568)
	goto n
d:
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(S)
	T = e + S
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	jE = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gT
	Fn10157(m, b+3632, b+368, 473728, 5689464)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = p
	be = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gX
	Fn9876(m, b+3616, b+352, b+336, b+320, b+304)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if gY&4294967167 != 67 {
		goto Z
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = g0
aa:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 4694970107221245952
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	Fn10143(m, l0, 3, b+3024)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bJ
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gs
	Fn10157(m, b+3616, b+1760, 212688, 5691408)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	if c9 != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	jB = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	da = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jB))))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(da)
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4607182418800017408
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a7
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gv != a7 {
		goto ad
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.F64_gt(jC, float64(1)) == 0 {
		goto s
	}
ae:
	bK = float64(474904)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = bK
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = a8
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = gA
	de = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	R = e + de
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gB
	jD = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jD
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gD
	Fn10157(m, b+3472, b+1696, 212688, 5691480)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = n
	a9 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a9
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gH
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gI&4294967167 != 67 {
		goto ag
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gK
ah:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bc
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4694964747102060544
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4694964815821537280
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4693622587001929728
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	bJ = float64(474904)
	goto r
ai:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gj
	Fn10157(m, b+5760, b+1568, 747848, 5691624)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = a2
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = gk
	if a2&4294967167 != 67 {
		goto aj
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gm
ak:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4694965434296827904
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	Fn10143(m, l0, 3, b+1952)
	a = m.M
	goto c
al:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a0
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gh
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c5 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c5 != 0 {
		goto ai
	}
	goto b
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4694965021979967488
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
am:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gf
	Fn9072(m, b+5760, b+1872)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aW
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if f9 != aW {
		goto an
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.F64_gt(jA, float64(1)) == 0 {
		goto w
	}
	goto t
ao:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f8
	Fn9872(m, b+3664, b+1808)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto v
x:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4694964334785200128
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	Fn10143(m, l0, 3, b+2224)
	a = m.M
	goto c
ap:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f6
	Fn9072(m, b+5760, b+1488)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto x
aq:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fp
	Fn10157(m, b+5760, b+1376, 444352, 5690688)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cL = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cL == 0 {
		goto ar
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fr
	Fn10157(m, b+3664, b+1344, 722640, 5690760)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if fs&4294967167 != 67 {
		goto as
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fu
at:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 4694962960395665408
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2416)
	a = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4694962548078804992
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2464)
	a = m.M
	goto c
au:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fn
	Fn9072(m, b+5760, b+1392)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto y
e:
	x = 195
	bL = float64(127432)
	goto n
av:
	if u == 0 {
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fl
	cI = Fn10003(m, b+1056)
	a = m.M
	if cI != 0 {
		goto q
	}
	goto e
f:
	y = 195
	bO = float64(127440)
	goto h
aw:
	if ac == 0 {
		goto f
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fj
	cH = Fn10003(m, b+720)
	a = m.M
	if cH != 0 {
		goto m
	}
	goto f
ax:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	Fn10157(m, b+3680, b+400, 473728, 5689320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if cA != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	cB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jw))))
	bF = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = bF
	bH = bF
az:
	if base.F64_eq(bH, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eK
	N = e + l1
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(N)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eL
	jv = *(*float64)(unsafe.Add(a, uint32(N)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jv
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eN
	Fn10157(m, b+3616, b+64, 45304, 5689248)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	Fn9870(m, b+3600, b+48, b+32, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if eS&4294967167 != 67 {
		goto aA
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eU
aB:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4694969694904385536
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4694969969782292480
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = v
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aC:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	Fn9072(m, b+5760, b+80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto A
F:
	if f != 195 {
		goto aD
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = cr
aE:
	if L != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ap
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eB
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ap
	ct = Fn10130(m, b+1920, b+1904)
	a = m.M
	if ct == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eD
	Fn10157(m, b+5760, b+1888, 747848, 5691552)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ar
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eE
	if ar&4294967167 != 67 {
		goto am
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eG
	goto u
K:
	if f != 195 {
		goto aF
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cm
aG:
	if K != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = am
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = am
	co = Fn10130(m, b+1856, b+1840)
	a = m.M
	if co == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ey
	Fn10157(m, b+5760, b+1824, 212688, 5691336)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ao
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ez
	if base.I32_wrap_i64(ao) != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	cq = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ju))))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(cq)
	goto v
J:
	if f != 195 {
		goto aH
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = ci
aI:
	J = I & 65535
	if J == 105 {
		goto al
	}
	if J != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aj
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ep
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	ck = Fn10130(m, b+1536, b+1520)
	a = m.M
	if ck == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = er
	Fn10157(m, b+5760, b+1504, 748272, 5691264)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = al
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = es
	if al&4294967167 != 67 {
		goto ap
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eu
	goto x
I:
	if f != 195 {
		goto aJ
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cc
aK:
	if H != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = af
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	ce = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ce == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ei
	Fn10157(m, b+5760, b+1440, 444352, 5690544)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	cg = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cg == 0 {
		goto aq
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ek
	Fn10157(m, b+3664, b+1408, 142880, 5690616)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if el&4294967167 != 67 {
		goto au
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = en
	goto y
E:
	if f != 195 {
		goto aL
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = b8
aM:
	if G != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ad
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eb
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	ca = Fn10130(m, b+1104, b+1088)
	a = m.M
	if ca == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ed
	Fn10157(m, b+5760, b+1072, 723208, 5690040)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = u
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ee
	if 1 < uint64(u+-1) {
		goto av
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aN
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b4
aO:
	if F != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aa
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d7
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b6 = Fn10130(m, b+768, b+752)
	a = m.M
	if b6 == 0 {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d9
	Fn10157(m, b+3680, b+736, 723208, 5689536)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(ac+-1) {
		goto aw
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aP
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b0
aQ:
	if E != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = W
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d3
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b2 = Fn10130(m, b+432, b+416)
	a = m.M
	if b2 != 0 {
		goto ax
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Y
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b3 = Fn10130(m, b+160, b+144)
	a = m.M
	if b3 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694965228138397696
	goto c
G:
	if f != 195 {
		goto aR
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bW
aS:
	if D != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = U
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	bY = Fn10130(m, b+128, b+112)
	a = m.M
	if bY == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	Fn10157(m, b+3680, b+96, 232304, 5689176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if dZ&4294967167 != 67 {
		goto aC
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d1
	goto A
aR:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bX
	goto aS
aP:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b1
	goto aQ
aN:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b5
	goto aO
aL:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = b9
	goto aM
aJ:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cd
	goto aK
aH:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cj
	goto aI
aF:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cn
	goto aG
aD:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = cs
	goto aE
aA:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b))) = eW
	Fn9072(m, b+5760, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aB
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(O)
	P = e + O
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))))
	jx = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e5
	Fn10157(m, b+3600, b+272, 473728, 5689392)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	Fn9878(m, b+3584, b+256, b+240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	Fn9870(m, b+3568, b+224, b+208, b+192)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if fc&4294967167 != 67 {
		goto aT
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fe
aU:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fh
	jy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4694969694904385536
	Fn10143(m, l0, 3, b+3104)
	a = m.M
	goto c
aV:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bG) != 1 {
		goto d
	}
	goto z
ay:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e2
	Fn9872(m, b+3664, b+384)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if au != 1 {
		goto aV
	}
	bH = bG
	goto az
aT:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fg
	Fn9072(m, b+5760, b+176)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aU
ar:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fy
	Fn10157(m, b+5760, b+1312, 444352, 5690832)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cP = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cP == 0 {
		goto aW
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fA
	Fn10157(m, b+3664, b+1280, 206696, 5690904)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if fB&4294967167 != 67 {
		goto aX
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fD
aY:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4694963372712525824
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2368)
	a = m.M
	goto c
as:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fw
	Fn9072(m, b+5760, b+1328)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto at
aW:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fH
	Fn10157(m, b+5760, b+1248, 444352, 5690976)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cT = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cT == 0 {
		goto aZ
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fJ
	Fn10157(m, b+3664, b+1216, 137896, 5691048)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if fK&4294967167 != 67 {
		goto a0
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fM
a1:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4694971619049734144
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	Fn10143(m, l0, 3, b+2320)
	a = m.M
	goto c
aX:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fF
	Fn9072(m, b+5760, b+1264)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(l1)
	Q = e + l1
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = fP
	jz = *(*float64)(unsafe.Add(a, uint32(Q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = jz
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fR
	Fn10157(m, b+3648, b+1184, 444352, 5691120)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fV
	Fn9878(m, b+5760, b+1168, b+1152)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if w == 0 {
		goto B
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if w != 7 {
		goto a2
	}
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto B
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bI
a3:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if f0&4294967167 != 67 {
		goto a4
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = f2
a5:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694964197346246656
	Fn10143(m, l0, 3, b+2272)
	a = m.M
	goto c
a0:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fO
	Fn9072(m, b+5760, b+1200)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a1
B:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fX
	Fn10157(m, b+3616, b+1136, 444352, 5691192)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fZ
	goto a3
a4:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f4
	Fn9072(m, b+5760, b+1120)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto a5
w:
	bJ = float64(0)
	goto r
an:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gd
	c2 = Fn10149(m, b+1792, b+1776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 1 {
		goto t
	}
	goto w
aj:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gp
	Fn9072(m, b+5760, b+1552)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ak
ab:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gu
	Fn9872(m, b+3600, b+1744)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
s:
	bK = float64(0)
	goto af
ad:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gz
	dc = Fn10149(m, b+1728, b+1712)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 1 {
		goto ae
	}
	goto s
ag:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gM
	Fn9072(m, b+5760, b+1616)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ah
Z:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g2
	Fn9072(m, b+5760, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aa
o:
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g9
	Fn10157(m, b+5760, b+992, 747848, 5690184)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bm
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ha
	if bm&4294967167 != 67 {
		goto a6
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hc
a7:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hh&4294967167 != 67 {
		goto a8
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hj
a9:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hp
	Fn10157(m, b+3632, b+944, 725136, 5690256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hr
	Fn9896(m, b+3616, b+928)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if hs&4294967167 != 67 {
		goto ba
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hu
bb:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hA
	Fn10157(m, b+3584, b+896, 760424, 5690328)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if hB&4294967167 != 67 {
		goto bc
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hD
bd:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bo
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4694971344171827200
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694971069293920256
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bp
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bp
	Fn10143(m, l0, 9, b+2624)
	a = m.M
	goto c
S:
	if bl == 0 {
		goto p
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g7
	dn = Fn10003(m, b+1008)
	a = m.M
	if dn == 0 {
		goto p
	}
	goto o
a6:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = he
	Fn9072(m, b+5760, b+976)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a7
a8:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hl
	Fn9072(m, b+5760, b+960)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a9
ba:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hw
	Fn9072(m, b+5760, b+912)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bb
bc:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hF
	Fn9072(m, b+5760, b+880)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bd
T:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hS
	Fn9072(m, b+5760, b+848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto U
V:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hZ
	Fn9072(m, b+5760, b+832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto W
X:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ia
	Fn9072(m, b+5760, b+784)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto Y
i:
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = im
	Fn10157(m, b+5760, b+656, 747848, 5689680)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = in
	if h == 0 {
		goto be
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if h != 7 {
		r = h
		A = z
		goto C
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		r = h
		A = z
		goto C
	}
be:
	r = 195
	A = float64(782744)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = r
	if r&4294967167 != 67 {
		goto bf
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ip
bg:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if iu&4294967167 != 67 {
		goto bh
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iw
bi:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iC
	Fn10157(m, b+3616, b+608, 724936, 5689752)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iE
	Fn9896(m, b+3600, b+592)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if iF&4294967167 != 67 {
		goto bj
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iH
bk:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iN
	Fn10157(m, b+3568, b+560, 760424, 5689824)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if iO&4294967167 != 67 {
		goto bl
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iQ
bm:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4694970656977059840
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4694971069293920256
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bx
	jF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iX
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2880)
	a = m.M
	goto c
L:
	if bw == 0 {
		goto j
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ik
	dE = Fn10003(m, b+672)
	a = m.M
	if dE == 0 {
		goto j
	}
	goto i
bf:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ir
	Fn9072(m, b+5760, b+640)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bg
bh:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iy
	Fn9072(m, b+5760, b+624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bi
bj:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iJ
	Fn9072(m, b+5760, b+576)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bk
bl:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iS
	Fn9072(m, b+5760, b+544)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bm
N:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i6
	Fn9072(m, b+5760, b+512)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto O
P:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jd
	Fn9072(m, b+5760, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto Q
R:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jo
	Fn9072(m, b+5760, b+448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eb, b, ec, ed, a0, c, f, ee, g, ac, ef, a1, a2, a3, eg, eh int32
	var a4, h, ei, i, ad, ej, a5, a6, a7, ek, el, em, a8, j, en, k int32
	var ae, eo, a9, ba, bb, ep, eq, er, es, bc, l, et, n, af, eu, bd int32
	var be, bf, ev, ew, ex, bg, o, ey, p, ag, ez, bh, bi, bj, eA, eB int32
	var eC, bk, q, eD, r, ah, eE, bl, bm, bn, eF, eG, bo, s, eH, t int32
	var ai, eI, bp, bq, br, eJ, eK, eL, eM, bs, u, eN, v, aj, eO, bt int32
	var bu, bv, eP, eQ, eR, eS, eT, eU, eV, eW, bw, w, eX, x, ak, eY int32
	var bx, by, bz, eZ, e0, e1, e2, bA, y, e3, z, al, e4, bB, bC, bD int32
	var e5, e6, e7, e8, bE, A, e9, B, am, fa, bF, bG, bH, fb, fc, bI int32
	var C, fd, D, an, fe, bJ, bK, bL, ff, fg, fh, fi, e, fj, fk, fl int32
	var fm, bM, E, fn, F, ao, fo, bN, bO, bP, fp, fq, fr, bQ, G, fs int32
	var H, ap, ft, bR, bS, bT, fu, fv, fw, bU, I, fx, J, aq, fy, bV int32
	var bW, bX, fz, fA, fB, fC, fD, bY, K, fE, L, ar, fF, bZ, b0, b1 int32
	var fG, fH, b2, N, fI, O, as, fJ, b3, b4, b5, fK, fL, fM, fN, fO int32
	var b6, P, fP, Q, at, fQ, b7, b8, b9, fR, fS, fT, ca, R, fU, S int32
	var au, fV, cb, cc, cd, fW, fX, ce, T, fY, U, av, fZ, cf, cg, ch int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, aw, f9, ci, V, ga, W, ax int32
	var gb, cj, ck, cl, gc, gd, ge, cm, X, gf, Y, ay, gg, cn, co, cp int32
	var gh, cq, gi, gj, cr, Z, gk, aa, az, gl, cs, ct, cu, gm, gn int32
	var d, gp, gq, gr, gs, cv, cw, gt, gu, gv, gw, gx, gy, gz, gA, aA int64
	var aB, cx, cy, gB, gC, cz, gD, gE, gF, gG, gH, gI, cA, cB, gJ, gK int64
	var cC, gL, gM, gN, gO, gP, gQ, gR, gS, aC, aD, gT, gU, gV, gW, cD int64
	var gX, gY, gZ, g0, g1, g2, aE, aF, g3, g4, g5, g6, g7, g8, cE, cF int64
	var g9, ha, hb, hc, hd, he, cG, cH, hf, hg, hh, hi, hj, hk, cI, cJ int64
	var cK, cL, cM, hl, hm, hn, ho, hp, hq, hr, hs, cN, cO, ht, hu, hv int64
	var hw, cP, hx, hy, cQ, cR, cS, hz, hA, cT, hB, hC, hD, hE, hF, hG int64
	var hH, hI, aG, aH, cU, cV, hJ, hK, cW, cX, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, aI, aJ, cY, cZ, c0, c1, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, aK, aL, c2, c3, h9, ia, ib, ic int64
	var id, ie, ig, ih, c4, c5, c6, ii, ij, c7, ik, il, im, in, io, c8 int64
	var c9, ab, ip, iq, ir, is, da, db, it, iu, iv, iw, ix, iy, dc, dd int64
	var de, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, aM, aN int64
	var iM, iN, iO, iP, df, iQ, iR, iS, iT, iU, iV, dg, dh, di, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, dj, i5, i6, dk, i7, i8, i9, ja, jb int64
	var jc, jd, je, aO, aP, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, aQ int64
	var aR, dl, dm, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, aS, aT, jz int64
	var jA, jB, jC, jD, jE, jF, jG, dn, jH, jI, jJ, jK, jL, jM, aU, jN int64
	var jO, jP, do, dp, jQ, jR, jS, jT, jU, jV, aV, aW, dq, dr, jW, jX int64
	var ds, jY, jZ, j0, j1, j2, j3, j4, j5, aX, j6, j7, j8, dt, du, j9 int64
	var ka, dv, kb, kc, kd, ke, dw, kf, kg, kh, ki, kj, kk, dx, dy, kl int64
	var km, dz, kn, ko, kp, kq, kr, ks, dA, dB, dC, kt, dD, dE, ku, kv int64
	var kw, kx, ky, kz, kA, kB, kC, kD, aY, aZ, kE, kF, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, dF, dG, kO, kP, dH, dI, kQ, kR, dJ, dK, kS, kT float64
	var kU, kV, kW, kX, dL, dM, kY, kZ, dN, dO, k0, k1, k2, k3, k4, k5 float64
	var k6, k7, dP, dQ, dR, dS, k8, k9, la, lb, lc, ld, dT, dU, le, lf float64
	var lg, dV, dW, dX, dY, lh, li, lj, lk, ll, lm, dZ, d0, ln, lo, lp float64
	var lq, lr, d1, d2, d3, d4, d5, d6, d7, d8, ls, lt, d9, ea, lu, lv float64
	var lw, lx, ly float64
	eb = m.G0
	b = eb - 4816
	m.G0 = b
	if 33030144 <= uint32(b+2768) {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ec-(b+2768)) < 131073 {
		goto k
	}
	Fn8678(m, b+2768)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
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
	a0 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	kK = *(*float64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gp == 7 {
		goto Z
	}
	f = a0
aa:
	if f == 0 {
		g = a0
		goto ab
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ee
ab:
	if g == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(ac)>>16) != g {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	a1 = c + ef
	a2 = ac & 65535
	a3 = a2 << 3
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gq
	kL = *(*float64)(unsafe.Add(a, uint32(a1+a3+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kL
ac:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cv
	Fn10157(m, b+2720, b+2064, 262944, 3293880)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gw
	a4 = 0
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gx == 7 {
		goto ad
	}
	h = a4
ae:
	if h == 0 {
		i = a4
		goto af
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ei
af:
	if i == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(ad)>>16) != i {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	a5 = c + ej
	a6 = ad & 65535
	a7 = a6 << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gy
	kN = *(*float64)(unsafe.Add(a, uint32(a5+a7+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kN
ag:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aA
	cx = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gB
	Fn9870(m, b+2704, b+2032, b+2016, b+2000)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(cz+-1) {
		goto ah
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto n
	}
d:
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cE
	cF = 4629981891913580544
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cF
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cE
	Fn9906(m, b+2656, b+1744, b+1728)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bk = 0
	kU = *(*float64)(unsafe.Add(a, uint32(l2)))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hb == 7 {
		goto ai
	}
	q = bk
aj:
	if q == 0 {
		r = bk
		goto ak
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = eD
ak:
	if r == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(ah)>>16) != r {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bl = c + eE
	bm = ah & 65535
	bn = bm << 3
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hc
	kV = *(*float64)(unsafe.Add(a, uint32(bl+bn+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kV
al:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hg
	Fn9881(m, b+2640, b+1696, b+1680)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bo = 0
	kW = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto am
	}
	s = bo
an:
	if s == 0 {
		t = bo
		goto ao
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eH
ao:
	if t == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(ai)>>16) != t {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bp = c + eI
	bq = ai & 65535
	br = bq << 3
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hi
	kX = *(*float64)(unsafe.Add(a, uint32(bp+br+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kX
ap:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cI
	Fn10157(m, b+2416, b+1648, 97528, 3294384)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cK
	Fn5579(m, b+2352, l1, b+1632)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(cM+-1) {
		goto aq
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto q
	}
e:
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ju
	b6 = 0
	ll = *(*float64)(unsafe.Add(a, uint32(l2)))
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jv == 7 {
		goto ar
	}
	P = b6
as:
	if P == 0 {
		Q = b6
		goto at
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fP
at:
	if Q == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[22])))
	if int32(uint32(at)>>16) != Q {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	b7 = c + fQ
	b8 = at & 65535
	b9 = b8 << 3
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jw
	lm = *(*float64)(unsafe.Add(a, uint32(b7+b9+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lm
au:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	jz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jG
	Fn9933(m, b+2448, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(dn+-1) {
		goto av
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) == 1 {
		goto s
	}
c:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
f:
	m.G0 = b + 4816
	return
a:
	return
Z:
	f = base.I32_trunc_sat_f64_u(kK)
	goto aa
l:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gs
	Fn9162(m, b+2416, b+2080, 245536, 3293808)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto ac
ad:
	h = base.I32_trunc_sat_f64_u(kM)
	goto ae
m:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gA
	Fn9162(m, b+2416, b+2048, 267832, 3293952)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto ag
n:
	a8 = 0
	kO = *(*float64)(unsafe.Add(a, uint32(l2)))
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gF == 7 {
		goto aw
	}
	j = a8
ax:
	if j == 0 {
		k = a8
		goto ay
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = en
ay:
	if k == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[23])))
	if int32(uint32(ae)>>16) != k {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	a9 = c + eo
	ba = ae & 65535
	bb = ba << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gG
	kP = *(*float64)(unsafe.Add(a, uint32(a9+bb+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kP
az:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cA
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gK
	Fn9881(m, b+2384, b+1952, b+1936)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(cC+-1) {
		goto aA
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) != 1 {
		goto d
	}
aB:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gO
	Fn9907(m, b+2416, b+1904)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bc = 0
	kQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gP == 7 {
		goto aC
	}
	l = bc
aD:
	if l == 0 {
		n = bc
		goto aE
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = et
aE:
	if n == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[24])))
	if int32(uint32(af)>>16) != n {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bd = c + eu
	be = af & 65535
	bf = be << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gQ
	kR = *(*float64)(unsafe.Add(a, uint32(bd+bf+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kR
aF:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aC
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gW
	Fn9870(m, b+2672, b+1872, b+1856, b+1840)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cD+-1) {
		goto aG
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) != 1 {
		goto g
	}
v:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto f
ah:
	if cz == 0 {
		goto d
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gE
	em = Fn10003(m, b+1984)
	a = m.M
	if em == 0 {
		goto d
	}
	goto n
aw:
	j = base.I32_trunc_sat_f64_u(kO)
	goto ax
t:
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gI
	Fn9162(m, b+2416, b+1968, 290616, 3294024)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto az
aA:
	if cC == 0 {
		goto d
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gM
	er = Fn10003(m, b+1920)
	a = m.M
	if er == 0 {
		goto d
	}
	goto aB
aC:
	l = base.I32_trunc_sat_f64_u(kQ)
	goto aD
u:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gS
	Fn9162(m, b+2416, b+1888, 290640, 3294096)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aF
g:
	bg = 0
	kS = *(*float64)(unsafe.Add(a, uint32(l2)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gZ == 7 {
		goto aH
	}
	o = bg
aI:
	if o == 0 {
		p = bg
		goto aJ
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ey
aJ:
	if p == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[25])))
	if int32(uint32(ag)>>16) != p {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bh = c + ez
	bi = ag & 65535
	bj = bi << 3
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g0
	kT = *(*float64)(unsafe.Add(a, uint32(bh+bj+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kT
aK:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aE
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g6
	Fn9870(m, b+2416, b+1792, b+1776, b+1760)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto v
aG:
	if cD == 0 {
		goto g
	}
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gY
	ex = Fn10003(m, b+1824)
	a = m.M
	if ex != 0 {
		goto v
	}
	goto g
aH:
	o = base.I32_trunc_sat_f64_u(kS)
	goto aI
w:
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g2
	Fn9162(m, b+2416, b+1808, 290584, 3294168)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto aK
ai:
	q = base.I32_trunc_sat_f64_u(kU)
	goto aj
o:
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = he
	Fn9162(m, b+2416, b+1712, 244960, 3294240)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto al
am:
	s = base.I32_trunc_sat_f64_u(kW)
	goto an
p:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hk
	Fn9162(m, b+2416, b+1664, 245536, 3294312)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto ap
q:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ho
	bs = 0
	kY = *(*float64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hp == 7 {
		goto aL
	}
	u = bs
aM:
	if u == 0 {
		v = bs
		goto aN
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = eN
aN:
	if v == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[26])))
	if int32(uint32(aj)>>16) != v {
		goto x
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bt = c + eO
	bu = aj & 65535
	bv = bu << 3
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hq
	kZ = *(*float64)(unsafe.Add(a, uint32(bt+bv+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = kZ
aO:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cN
	Fn10157(m, b+2608, b+1584, 3152, 3294528)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+2696))
	if eR == 0 {
		goto aP
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hw
	Fn9166(m, b+2592, b+1568, 131160, b+1552, 3294600, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if eT == 0 {
		goto aQ
	}
	cP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cP
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hy
	cQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cP
	Fn9166(m, b+2688, b+1536, 142880, b+1520, 3294672, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cR
	cS = 4634766966517661696
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cS
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cR
	Fn9906(m, b+2320, b+1504, b+1488)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(cT+-1) {
		goto aR
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) == 1 {
		goto y
	}
h:
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cW
	cX = 4635963235168681984
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cX
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cW
	Fn9906(m, b+2576, b+1392, b+1376)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hO
	Fn9907(m, b+2416, b+1360)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hS
	bA = 0
	k2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hT == 7 {
		goto aS
	}
	y = bA
aT:
	if y == 0 {
		z = bA
		goto aU
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = e3
aU:
	if z == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[27])))
	if int32(uint32(al)>>16) != z {
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bB = c + e4
	bC = al & 65535
	bD = bC << 3
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hU
	k3 = *(*float64)(unsafe.Add(a, uint32(bB+bD+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = k3
aV:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aI
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cY
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cZ
	c0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c0
	c1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aJ
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hX
	Fn9876(m, b+2560, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+2696))
	if e7 == 0 {
		goto aW
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h2
	Fn9166(m, b+2544, b+1264, 141216, b+1248, 3294888, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h4
	bE = 0
	k4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 7 {
		goto aX
	}
	A = bE
aY:
	if A == 0 {
		B = bE
		goto aZ
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = e9
aZ:
	if B == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[28])))
	if int32(uint32(am)>>16) != B {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bF = c + fa
	bG = am & 65535
	bH = bG << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h6
	k5 = *(*float64)(unsafe.Add(a, uint32(bF+bH+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = k5
a0:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aK
	c2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c2
	c3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aL
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c3
	Fn9876(m, b+2416, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bI = 0
	k6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if id == 7 {
		goto a1
	}
	C = bI
a2:
	if C == 0 {
		D = bI
		goto a3
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = fd
a3:
	if D == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[29])))
	if int32(uint32(an)>>16) != D {
		goto B
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bJ = c + fe
	bK = an & 65535
	bL = bK << 3
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ie
	k7 = *(*float64)(unsafe.Add(a, uint32(bJ+bL+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = k7
a4:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c4
	Fn10157(m, b+2624, b+1136, 124552, 3295104)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(c6+-1) {
		goto a5
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto C
	}
b:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(dj+-1) {
		goto a6
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) == 1 {
		goto e
	}
D:
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dk+-1) {
		goto a7
	}
	dX = *(*float64)(unsafe.Add(a, uint32(l4)))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) != 1 {
		goto i
	}
E:
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jk
	b2 = 0
	lj = *(*float64)(unsafe.Add(a, uint32(l2)))
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jl == 7 {
		goto a8
	}
	N = b2
a9:
	if N == 0 {
		O = b2
		goto ba
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fI
ba:
	if O == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[30])))
	if int32(uint32(as)>>16) != O {
		goto F
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	b3 = c + fJ
	b4 = as & 65535
	b5 = b4 << 3
	jm = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jm
	lk = *(*float64)(unsafe.Add(a, uint32(b3+b5+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lk
bb:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aR
	dl = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aQ
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dm
	Fn9876(m, l0, b+608, b+592, b+576, b+560)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto f
aq:
	if cM == 0 {
		goto e
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hm
	eM = Fn10003(m, b+1616)
	a = m.M
	if eM == 0 {
		goto e
	}
	goto q
aL:
	u = base.I32_trunc_sat_f64_u(kY)
	goto aM
x:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hs
	Fn9162(m, b+2416, b+1600, 245536, 3294456)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aO
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hE
	bw = 0
	k0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hF == 7 {
		goto bc
	}
	w = bw
bd:
	if w == 0 {
		x = bw
		goto be
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = eX
be:
	if x == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[31])))
	if int32(uint32(ak)>>16) != x {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bx = c + eY
	by = ak & 65535
	bz = by << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hG
	k1 = *(*float64)(unsafe.Add(a, uint32(bx+bz+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = k1
bf:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aG
	cU = 4688737044522860544
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cU
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aH
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cU
	Fn9870(m, b+2416, b+1440, b+1424, b+1408)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto h
aR:
	if cT == 0 {
		goto h
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hC
	eW = Fn10003(m, b+1472)
	a = m.M
	if eW == 0 {
		goto h
	}
	goto y
bc:
	w = base.I32_trunc_sat_f64_u(k0)
	goto bd
G:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hI
	Fn9162(m, b+2416, b+1456, 265360, 3294744)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto bf
aS:
	y = base.I32_trunc_sat_f64_u(k2)
	goto aT
z:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hW
	Fn9162(m, b+2416, b+1344, 290040, 3294816)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto aV
aX:
	A = base.I32_trunc_sat_f64_u(k4)
	goto aY
A:
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h8
	Fn9162(m, b+2416, b+1232, 268664, 3294960)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto a0
a1:
	C = base.I32_trunc_sat_f64_u(k6)
	goto a2
B:
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ih
	Fn9162(m, b+2416, b+1152, 245536, 3295032)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto a4
C:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(c7+-1) {
		goto bg
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) == 1 {
		goto H
	}
	goto b
a5:
	if c6 == 0 {
		goto b
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ij
	fh = Fn10003(m, b+1120)
	a = m.M
	if fh == 0 {
		goto b
	}
	goto C
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(l1)
	e = c + l1
	im = int64(*(*uint8)(unsafe.Add(a, uint32(e)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = im
	k8 = *(*float64)(unsafe.Add(a, uint32(e)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = k8
	in = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = io
	Fn10157(m, b+2416, b+1088, 141216, 3295176)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c9
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	Fn9870(m, b+2528, b+1072, b+1056, b+1040)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = is
	Fn10157(m, b+2416, b+1024, 97528, 3295248)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = da
	fm = Fn10129(m, b+1008, 102208, 10)
	a = m.M
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iu
	if fm == 0 {
		goto bh
	}
	bM = 0
	k9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto bi
	}
	E = bM
bj:
	if E == 0 {
		F = bM
		goto bk
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = fn
bk:
	if F == 0 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[32])))
	if int32(uint32(ao)>>16) != F {
		goto I
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bN = c + fo
	bO = ao & 65535
	bP = bO << 3
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iw
	la = *(*float64)(unsafe.Add(a, uint32(bN+bP+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = la
bl:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dc
	lb = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = lb
	de = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = de
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iz
	Fn10157(m, b+2496, b+976, 240192, 3295392)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iC
	Fn9876(m, b+2416, b+960, b+944, b+928, b+912)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
bg:
	if c7 == 0 {
		goto b
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = il
	fi = Fn10003(m, b+1104)
	a = m.M
	if fi == 0 {
		goto b
	}
	goto H
bh:
	bQ = 0
	lc = *(*float64)(unsafe.Add(a, uint32(l2)))
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iI == 7 {
		goto bm
	}
	G = bQ
bn:
	if G == 0 {
		H = bQ
		goto bo
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = fs
bo:
	if H == 0 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[33])))
	if int32(uint32(ap)>>16) != H {
		goto J
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bR = c + ft
	bS = ap & 65535
	bT = bS << 3
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iJ
	ld = *(*float64)(unsafe.Add(a, uint32(bR+bT+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ld
bp:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iP
	Fn9870(m, b+2192, b+880, b+864, b+848)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(df+-1) {
		goto bq
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto K
	}
	goto b
bi:
	E = base.I32_trunc_sat_f64_u(k9)
	goto bj
I:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iy
	Fn9162(m, b+2416, b+992, 245448, 3295320)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bl
bm:
	G = base.I32_trunc_sat_f64_u(lc)
	goto bn
J:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iL
	Fn9162(m, b+2416, b+896, 245664, 3295464)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto bp
K:
	bU = 0
	le = *(*float64)(unsafe.Add(a, uint32(l2)))
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iS == 7 {
		goto br
	}
	I = bU
bs:
	if I == 0 {
		J = bU
		goto bt
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fx
bt:
	if J == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[34])))
	if int32(uint32(aq)>>16) != J {
		goto L
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bV = c + fy
	bW = aq & 65535
	bX = bW << 3
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iT
	lf = *(*float64)(unsafe.Add(a, uint32(bV+bX+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lf
bu:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dg
	lg = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = lg
	di = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = di
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iW
	Fn10157(m, b+2464, b+800, 234640, 3295608)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iZ
	Fn9876(m, b+2416, b+784, b+768, b+752, b+736)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto b
bq:
	if df == 0 {
		goto b
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iR
	fw = Fn10003(m, b+832)
	a = m.M
	if fw == 0 {
		goto b
	}
	goto K
br:
	I = base.I32_trunc_sat_f64_u(le)
	goto bs
L:
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iV
	Fn9162(m, b+2416, b+816, 245448, 3295536)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto bu
a6:
	if dj == 0 {
		goto D
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i6
	fC = Fn10003(m, b+720)
	a = m.M
	if fC != 0 {
		goto e
	}
	goto D
i:
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ja
	bY = 0
	lh = *(*float64)(unsafe.Add(a, uint32(l2)))
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jb == 7 {
		goto bv
	}
	K = bY
bw:
	if K == 0 {
		L = bY
		goto bx
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fE
bx:
	if L == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[35])))
	if int32(uint32(ar)>>16) != L {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bZ = c + fF
	b0 = ar & 65535
	b1 = b0 << 3
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jc
	li = *(*float64)(unsafe.Add(a, uint32(bZ+b1+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = li
by:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ji
	Fn9870(m, b+2416, b+672, b+656, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto E
a7:
	if dk == 0 {
		goto i
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i8
	fD = Fn10003(m, b+704)
	a = m.M
	if fD != 0 {
		goto E
	}
	goto i
bv:
	K = base.I32_trunc_sat_f64_u(lh)
	goto bw
M:
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = je
	Fn9162(m, b+2416, b+688, 290584, 3295680)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto by
a8:
	N = base.I32_trunc_sat_f64_u(lj)
	goto a9
F:
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jo
	Fn9162(m, b+2416, b+624, 245008, 3295752)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto bb
ar:
	P = base.I32_trunc_sat_f64_u(ll)
	goto as
r:
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jy
	Fn9162(m, b+2416, b+544, 290680, 3295824)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto au
s:
	ca = 0
	ln = *(*float64)(unsafe.Add(a, uint32(l2)))
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jJ == 7 {
		goto bz
	}
	R = ca
bA:
	if R == 0 {
		S = ca
		goto bB
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fU
bB:
	if S == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[36])))
	if int32(uint32(au)>>16) != S {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	cb = c + fV
	cc = au & 65535
	cd = cc << 3
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jK
	lo = *(*float64)(unsafe.Add(a, uint32(cb+cd+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lo
bC:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aU
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jN
	if aU == 0 {
		goto O
	}
	if aU != 7 {
		goto bD
	}
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(lp) == 0 {
		goto O
	}
bD:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jP
	Fn10157(m, b+2416, b+416, 97528, 3295968)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = do
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jR
	ce = 0
	lq = *(*float64)(unsafe.Add(a, uint32(l2)))
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jS == 7 {
		goto bE
	}
	T = ce
bF:
	if T == 0 {
		U = ce
		goto bG
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = fY
bG:
	if U == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[37])))
	if int32(uint32(av)>>16) != U {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	cf = c + fZ
	cg = av & 65535
	ch = cg << 3
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jT
	lr = *(*float64)(unsafe.Add(a, uint32(cf+ch+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lr
bH:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	dq = 4688724675017048064
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jW
	Fn9870(m, b+2160, b+384, b+368, b+352)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(ds+-1) {
		goto bI
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) == 1 {
		goto Q
	}
R:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j5
	Fn5577(m, b+2416, l1, b+304)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aX
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = j6
	if 1 < uint64(aX+-1) {
		goto bJ
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto S
	}
j:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ke
bK:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(dw+-1) {
		goto bL
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) != 1 {
		goto c
	}
bM:
	ci = 0
	ls = *(*float64)(unsafe.Add(a, uint32(l2)))
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kh == 7 {
		goto bN
	}
	V = ci
bO:
	if V == 0 {
		W = ci
		goto bP
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = ga
bP:
	if W == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[38])))
	if int32(uint32(ax)>>16) != W {
		goto T
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	cj = c + gb
	ck = ax & 65535
	cl = ck << 3
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ki
	lt = *(*float64)(unsafe.Add(a, uint32(cj+cl+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lt
bQ:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dx
	kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = km
	Fn9881(m, b+2096, b+192, b+176)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(dz+-1) {
		goto bR
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto c
	}
U:
	cm = 0
	lu = *(*float64)(unsafe.Add(a, uint32(l2)))
	kp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kp == 7 {
		goto bS
	}
	X = cm
bT:
	if X == 0 {
		Y = cm
		goto bU
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = gf
bU:
	if Y == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[39])))
	if int32(uint32(ay)>>16) != Y {
		goto V
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	cn = c + gg
	co = ay & 65535
	cp = co << 3
	kq = int64(*(*uint8)(unsafe.Add(a, uint32(cn+co+cp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kq
	lv = *(*float64)(unsafe.Add(a, uint32(cn+cp+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lv
bV:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(l1)
	cq = c + l1
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+144)))
	lw = *(*float64)(unsafe.Add(a, uint32(cq)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kt
	Fn10157(m, b+2416, b+128, 234104, 3296256)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dE
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kw
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kz
	Fn9876(m, b+2416, b+112, b+96, b+80, b+64)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cr = 0
	lx = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto bW
	}
	Z = cr
bX:
	if Z == 0 {
		aa = cr
		goto bY
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = gk
bY:
	if aa == 0 {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[40])))
	if int32(uint32(az)>>16) != aa {
		goto W
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	cs = c + gl
	ct = az & 65535
	cu = ct << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kB
	ly = *(*float64)(unsafe.Add(a, uint32(cs+cu+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ly
X:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kH
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto f
av:
	if dn == 0 {
		goto c
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jI
	fT = Fn10003(m, b+448)
	a = m.M
	if fT == 0 {
		goto c
	}
	goto s
bz:
	R = base.I32_trunc_sat_f64_u(ln)
	goto bA
N:
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jM
	Fn9162(m, b+2416, b+432, 245536, 3295896)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto bC
O:
	Fn10017(m, 42, 96968)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	T = base.I32_trunc_sat_f64_u(lq)
	goto bF
P:
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jV
	Fn9162(m, b+2416, b+400, 245184, 3296040)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto bH
Q:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j1
	Fn5577(m, b+2416, l1, b+320)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = j3
	goto bK
bI:
	if ds == 0 {
		goto R
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jZ
	f2 = Fn10003(m, b+336)
	a = m.M
	if f2 == 0 {
		goto R
	}
	goto Q
S:
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dt
	du = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = du
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dt
	Fn9906(m, b+2128, b+272, b+256)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(dv+-1) {
		goto bZ
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	d6 = float64(0)
	aw = base.F64_gt(d5, d6) | base.F64_lt(d5, d6) ^ 1
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aw)
	goto j
bJ:
	if aX == 0 {
		goto j
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j8
	f6 = Fn10003(m, b+288)
	a = m.M
	if f6 == 0 {
		goto j
	}
	goto S
bZ:
	if base.B2i32(dv == 0) != 0 {
		aw = 1
		goto Y
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kc
	f8 = Fn10003(m, b+240)
	a = m.M
	aw = base.B2i32(f8 == 0)
	goto Y
bL:
	if dw == 0 {
		goto c
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kg
	f9 = Fn10003(m, b+224)
	a = m.M
	if f9 == 0 {
		goto c
	}
	goto bM
bN:
	V = base.I32_trunc_sat_f64_u(ls)
	goto bO
T:
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kk
	Fn9162(m, b+2416, b+208, 289952, 3296112)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto bQ
bR:
	if dz == 0 {
		goto U
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ko
	ge = Fn10003(m, b+160)
	a = m.M
	if ge != 0 {
		goto c
	}
	goto U
bS:
	X = base.I32_trunc_sat_f64_u(lu)
	goto bT
V:
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ks
	Fn9162(m, b+2416, b+144, 266560, 3296184)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto bV
bW:
	Z = base.I32_trunc_sat_f64_u(lx)
	goto bX
W:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kD
	Fn9162(m, b+2416, b+48, 290640, 3296328)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto X
	goto X
}
func Fn5596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bT, b, bU, bV, X, c, j, bW, k, H, bX, Y, Z, aa, bY, bZ int32
	var b0, ab, l, b1, n, I, b2, ac, ad, ae, b3, b4, b5, b6, b7, af int32
	var o, b8, p, J, b9, ag, ah, ai, ca, cb, cc, aj, q, cd, r, K int32
	var ce, ak, al, am, cf, an, cg, ao, s, ch, t, L, ci, ap, aq, ar int32
	var cj, ck, cl, as, u, cm, v, N, cn, at, au, av, co, cp, aw, w int32
	var cq, x, O, cr, ax, ay, az, cs, ct, cu, cv, cw, cx, cy, aA, y int32
	var cz, z, P, cA, aB, aC, aD, cB, cC, cD, aE, A, cE, B, Q, cF int32
	var aF, aG, aH, cG, cH, cI, cJ, cK, cL, cM, aI, C, cN, D, R, cO int32
	var aJ, aK, aL, cP, cQ, cR, cS int32
	var d, cT, cU, cV, cW, S, cX, cY, cZ, E, aM, c0, c1, c2, c3, c4 int64
	var c5, aN, aO, c6, c7, c8, c9, da, db, dc, dd, de, df, aP, dg, dh int64
	var di, dj, dk, dl, aQ, aR, dm, dn, do, dp, dq, dr, ds, dt, aS, aT int64
	var du, dv, dw, dx, dy, dz, dA, dB, aU, aV, aW, dC, dD, dE, dF, dG int64
	var aX, aY, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aZ, a0 int64
	var dT, dU, a1, dV, dW, dX, dY, dZ, d0, a2, a3, d1, d2, d3, d4, d5 int64
	var d6, a4, d7, d8, d9, ea, eb, ec, ed, ee, ef, F, a5, eg, eh, a6 int64
	var a7, ei, ej, a8, ek, el, em, en, eo, ep, a9, ba, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bb, bc, bd, be, eE, eF int64
	var f, eG, eH, bf, eI, eJ, eK, eL, bg, bh, bi, bj, eM, eN, bk, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, bl, bm, bn, bo, bp, eW, T, bq, br int64
	var bs, bt, eX, U, bu, bv, bw, bx, eY, V, by, bz, bA, eZ, W, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, bB, bC, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, G, bD, bE, fh, fi, bF, bG, fj, fk, bH, bI, fl, fm float64
	var fn, fo, fp, fq, fr, bJ, fs, ft, bK, bL, bM, bN, fu, fv, fw, fx float64
	var e, bO, bP, bQ, bR, bS, fy, fz, g, h, i float64
	bT = m.G0
	b = bT - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bU-(b+1376)) < 131073 {
		goto q
	}
	Fn8678(m, b+1376)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fe = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto K
	}
	j = X
L:
	if j == 0 {
		k = X
		goto M
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bW
M:
	if k == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[41])))
	if int32(uint32(H)>>16) != k {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Y = c + bX
	Z = H & 65535
	aa = Z << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cU
	ff = *(*float64)(unsafe.Add(a, uint32(Y+aa+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = ff
N:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cX
	if S == 0 {
		goto s
	}
	if S != 7 {
		goto O
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(fg) == 0 {
		goto s
	}
O:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cZ
	Fn10157(m, b+1344, b+1064, 97528, 3298416)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	G = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aM+-1) {
		goto P
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l5)))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto g
	}
e:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = df
	Fn5580(m, b+3424, b+1032)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(aP+-1) {
		goto Q
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 0
	if E != 1 {
		goto R
	}
	if base.F64_eq(G, float64(18)) != 0 {
		goto v
	}
	F = -2234207627640832
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(a5+-1) {
		goto S
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l5)))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto i
	}
f:
	aE = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto T
	}
	A = aE
U:
	if A == 0 {
		B = aE
		goto V
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cE
V:
	if B == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[42])))
	if int32(uint32(Q)>>16) != B {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aF = c + cF
	aG = Q & 65535
	aH = aG << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eB
	fx = *(*float64)(unsafe.Add(a, uint32(aF+aH+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fx
W:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bc
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bd
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eE
	Fn9870(m, b+3424, b+392, b+376, b+360)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	f = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = e
	if 1 < uint64(f+-1) {
		goto X
	}
	bO = float64(0)
	if base.F64_gt(e, bO)|base.F64_lt(e, bO) != 1 {
		goto j
	}
b:
	aI = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto Y
	}
	C = aI
Z:
	if C == 0 {
		D = aI
		goto aa
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cN
aa:
	if D == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[43])))
	if int32(uint32(R)>>16) != D {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aJ = c + cO
	aK = R & 65535
	aL = aK << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eR
	fz = *(*float64)(unsafe.Add(a, uint32(aJ+aL+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fz
ab:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eV
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bl
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto k
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ac
	}
	bo = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bo) {
		goto ad
	}
	bp = bo
ae:
	T = bp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = bq + -1
	if 3 < uint64(br) {
		goto l
	}
	switch base.I32_wrap_i64(br) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto af
	}
	bs = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bs) {
		goto ag
	}
	bt = bs
ah:
	U = bt
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = U
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto m
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ai
	}
	bw = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bw) {
		goto aj
	}
	bx = bw
ak:
	V = bx
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	by = f + -1
	if 3 < uint64(by) {
		goto n
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto al
	}
	bz = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bz) {
		goto am
	}
	bA = bz
an:
	W = bA
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e2
	Fn9895(m, l0, b+216, b+200, b+184, 5, b+1096)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
c:
	m.G0 = b + 3440
	return
a:
	return
K:
	j = base.I32_trunc_sat_f64_u(fe)
	goto L
r:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	Fn9162(m, b+3424, b+1080, 245536, 3298344)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto N
s:
	Fn10017(m, 42, 96968)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if E != 1 {
		goto ao
	}
	if base.F64_ne(G, float64(15)) != 0 {
		goto e
	}
ap:
	ab = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto aq
	}
	l = ab
ar:
	if l == 0 {
		n = ab
		goto as
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = b1
as:
	if n == 0 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(I)>>16) != n {
		goto C
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ac = c + b2
	ad = I & 65535
	ae = ad << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c3
	fi = *(*float64)(unsafe.Add(a, uint32(ac+ae+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fi
at:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	Fn9933(m, l0, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto c
P:
	if aM == 0 {
		goto g
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c1
	b0 = Fn10003(m, b+1048)
	a = m.M
	if b0 != 0 {
		goto e
	}
	goto g
ao:
	if base.I32_wrap_i64(E) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(G) != 15 {
		goto e
	}
	goto ap
aq:
	l = base.I32_trunc_sat_f64_u(fh)
	goto ar
C:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	Fn9162(m, b+3424, b+88, 290784, 3298488)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto at
t:
	af = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto au
	}
	o = af
av:
	if o == 0 {
		p = af
		goto aw
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b8
aw:
	if p == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[45])))
	if int32(uint32(J)>>16) != p {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ag = c + b9
	ah = J & 65535
	ai = ah << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dj
	fk = *(*float64)(unsafe.Add(a, uint32(ag+ai+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fk
ax:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aR
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dt
	Fn9933(m, l0, b+984, b+968, b+952, b+936, b+920)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
Q:
	if aP == 0 {
		goto u
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dh
	b7 = Fn10003(m, b+1016)
	a = m.M
	if b7 == 0 {
		goto u
	}
	goto t
au:
	o = base.I32_trunc_sat_f64_u(fj)
	goto av
D:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dl
	Fn9162(m, b+3424, b+1000, 290800, 3298560)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ax
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aT+-1) {
		goto az
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l5)))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto E
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4607182418800017408
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a4
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d7
	if base.I32_wrap_i64(a4) == 0 {
		goto ay
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eb
	Fn9166(m, b+3424, b+632, 245624, b+616, 3299064, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ef
	Fn9907(m, b+3424, b+600)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	F = -2234207627640831
	goto h
R:
	aS = -2234207627640832
	if base.I32_wrap_i64(E) != 1 {
		F = aS
		goto h
	}
	if base.I32_trunc_sat_f64_u(G) != 18 {
		F = aS
		goto h
	}
	goto v
E:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dx
	aj = 0
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto aA
	}
	q = aj
aB:
	if q == 0 {
		r = aj
		goto aC
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cd
aC:
	if r == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[46])))
	if int32(uint32(K)>>16) != r {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ak = c + ce
	al = K & 65535
	am = al << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dz
	fm = *(*float64)(unsafe.Add(a, uint32(ak+am+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fm
aD:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	an = c + l1
	fn = *(*float64)(unsafe.Add(a, uint32(an)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aU
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(an)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dC
	Fn10157(m, b+1280, b+872, 236672, 3298704)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ao = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dD == 7 {
		goto aE
	}
	s = ao
aF:
	if s == 0 {
		t = ao
		goto aG
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ch
aG:
	if t == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[47])))
	if int32(uint32(L)>>16) != t {
		goto G
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ap = c + ci
	aq = L & 65535
	ar = aq << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dE
	fp = *(*float64)(unsafe.Add(a, uint32(ap+ar+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fp
aH:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	Fn10157(m, b+1248, b+840, 262944, 3298848)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dJ
	Fn9876(m, b+3424, b+824, b+808, b+792, b+776)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	as = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto aI
	}
	u = as
aJ:
	if u == 0 {
		v = as
		goto aK
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cm
aK:
	if v == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[48])))
	if int32(uint32(N)>>16) != v {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	at = c + cn
	au = N & 65535
	av = au << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dQ
	fr = *(*float64)(unsafe.Add(a, uint32(at+av+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fr
aL:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dU
	Fn9881(m, b+1232, b+744, b+728)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if a1 != 1 {
		goto aM
	}
	if base.F64_ne(bJ, float64(40)) != 0 {
		goto d
	}
aN:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dW
	aw = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto aO
	}
	w = aw
aP:
	if w == 0 {
		x = aw
		goto aQ
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cq
aQ:
	if x == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[49])))
	if int32(uint32(O)>>16) != x {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ax = c + cr
	ay = O & 65535
	az = ay << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dY
	ft = *(*float64)(unsafe.Add(a, uint32(ax+az+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = ft
aR:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d6
	Fn9876(m, l0, b+696, b+680, b+664, b+648)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
az:
	if aT == 0 {
		goto d
	}
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dv
	cc = Fn10003(m, b+904)
	a = m.M
	if cc == 0 {
		goto d
	}
	goto E
aA:
	q = base.I32_trunc_sat_f64_u(fl)
	goto aB
F:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dB
	Fn9162(m, b+3424, b+888, 245448, 3298632)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto aD
aE:
	s = base.I32_trunc_sat_f64_u(fo)
	goto aF
G:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dG
	Fn9162(m, b+3424, b+856, 245536, 3298776)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aH
aI:
	u = base.I32_trunc_sat_f64_u(fq)
	goto aJ
H:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dS
	Fn9162(m, b+3424, b+760, 264792, 3298920)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aL
aM:
	if base.I32_wrap_i64(a1) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bJ) != 40 {
		goto d
	}
	goto aN
aO:
	w = base.I32_trunc_sat_f64_u(fs)
	goto aP
I:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d0
	Fn9162(m, b+3424, b+712, 245600, 3298992)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aR
i:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a6
	a7 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a7
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	Fn9906(m, b+1216, b+568, b+552)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a8+-1) {
		goto aS
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto f
	}
aT:
	aA = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto aU
	}
	y = aA
aV:
	if y == 0 {
		z = aA
		goto aW
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cz
aW:
	if z == 0 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[50])))
	if int32(uint32(P)>>16) != z {
		goto J
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aB = c + cA
	aC = P & 65535
	aD = aC << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = en
	fv = *(*float64)(unsafe.Add(a, uint32(aB+aD+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fv
aX:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ez
	Fn9924(m, l0, b+504, b+488, b+472, b+456, b+440, b+424)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
S:
	if a5 == 0 {
		goto i
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eh
	cw = Fn10003(m, b+584)
	a = m.M
	if cw != 0 {
		goto f
	}
	goto i
aS:
	if a8 == 0 {
		goto f
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = el
	cy = Fn10003(m, b+536)
	a = m.M
	if cy == 0 {
		goto f
	}
	goto aT
aU:
	y = base.I32_trunc_sat_f64_u(fu)
	goto aV
J:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ep
	Fn9162(m, b+3424, b+520, 290840, 3299136)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aX
T:
	A = base.I32_trunc_sat_f64_u(fw)
	goto U
w:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eD
	Fn9162(m, b+3424, b+408, 264544, 3299208)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto W
o:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e7
	Fn10155(m, b+3424, b+168, 245600, 3299424, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fd
	Fn9876(m, l0, b+152, b+136, b+120, b+104)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
j:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bf+-1) {
		goto aY
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto p
	}
	goto b
X:
	if f == 0 {
		goto j
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eH
	cI = Fn10003(m, b+344)
	a = m.M
	if cI != 0 {
		goto b
	}
	goto j
p:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eL
	Fn10155(m, b+3424, b+312, 264544, 3299280, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	bj = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eM
	Fn9870(m, b+1168, b+296, b+280, b+264)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bk+-1) {
		goto aZ
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto b
	}
	goto o
aY:
	if bf == 0 {
		goto p
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eJ
	cJ = Fn10003(m, b+328)
	a = m.M
	if cJ != 0 {
		goto b
	}
	goto p
aZ:
	if bk == 0 {
		goto o
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eP
	cM = Fn10003(m, b+248)
	a = m.M
	if cM == 0 {
		goto o
	}
	goto b
Y:
	C = base.I32_trunc_sat_f64_u(fy)
	goto Z
x:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	Fn9162(m, b+3424, b+232, 245648, 3299352)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ab
k:
	T = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
ac:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
a0:
	eW = Fn9997(m, g)
	a = m.M
	T = eW
	goto y
ad:
	bp = 9221120237041090560
	goto ae
l:
	U = bq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
af:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
a1:
	eX = Fn9997(m, h)
	a = m.M
	U = eX
	goto z
ag:
	bt = 9221120237041090560
	goto ah
m:
	V = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto A
ai:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
a2:
	eY = Fn9997(m, i)
	a = m.M
	V = eY
	goto A
aj:
	bx = 9221120237041090560
	goto ak
n:
	W = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto B
al:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto n
	}
a3:
	eZ = Fn9997(m, e)
	a = m.M
	W = eZ
	goto B
am:
	bA = 9221120237041090560
	goto an
}
