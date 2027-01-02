package p103

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p102"
	"unsafe"
)

func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10157(m, b+3680, b+1936, 125304, 5739720)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695233371536621568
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
	Fn10157(m, b+5744, b+704, 747848, 5740224)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn784(m, b+3536, l1, b+688)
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
	Fn10157(m, b+5744, b+528, 747848, 5740512)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = k
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	B = float64(776640)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = t
	if t&4294967167 != 67 {
		goto O
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i1
P:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i6&4294967167 != 67 {
		goto Q
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i8
R:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = je
	Fn10157(m, b+3600, b+480, 724936, 5740584)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jj
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = by
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695229798123831296
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4695230210440691712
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
	Fn10157(m, b+5744, b+1040, 747848, 5740728)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	Fn784(m, b+3504, l1, b+1024)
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
	Fn10157(m, b+5744, b+864, 747848, 5741016)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bo
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hM
	if bo&4294967167 != 67 {
		goto U
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hO
V:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hT&4294967167 != 67 {
		goto W
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hV
X:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h1
	Fn10157(m, b+3616, b+816, 725136, 5741088)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h6
Z:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bq
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695230347879645184
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4695230210440691712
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
	Fn10157(m, b+3616, b+368, 473728, 5740080)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gX
ab:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695229454526447616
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
	Fn10157(m, b+3600, b+1760, 212688, 5742024)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a7
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gu != a7 {
		goto ae
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jA, float64(1)) == 0 {
		goto s
	}
af:
	bJ = float64(474904)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bJ
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gz
	jB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3472, b+1696, 212688, 5742096)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gJ
ai:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bb
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4695232615622377472
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4695232753061330944
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	bI = float64(474904)
	goto r
aj:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gi
	Fn10157(m, b+5744, b+1568, 747848, 5742240)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a2
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gj
	if a2&4294967167 != 67 {
		goto ak
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gl
al:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4695233165378191360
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
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4695232959219761152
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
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
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695232203305517056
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
	Fn10157(m, b+5744, b+1376, 444352, 5741304)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3648, b+1344, 722640, 5741376)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ft
au:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695230966354935808
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4695230622757552128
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
	Fn10157(m, b+3664, b+400, 473728, 5739936)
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
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3600, b+64, 45304, 5739864)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eU
aC:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = as
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4695228767331680256
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4695229042209587200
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
	Fn10157(m, b+5744, b+1888, 747848, 5742168)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eE
	if aq&4294967167 != 67 {
		goto an
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eG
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
	Fn10157(m, b+5744, b+1824, 212688, 5741952)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = an
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+5744, b+1504, 748272, 5741880)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ak
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = es
	if ak&4294967167 != 67 {
		goto aq
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eu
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
	Fn10157(m, b+5744, b+1440, 444352, 5741160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3648, b+1408, 142880, 5741232)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = en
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
	Fn10157(m, b+5744, b+1072, 723208, 5740656)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = v
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3664, b+736, 723208, 5740152)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694921797429100544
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
	Fn10157(m, b+3664, b+96, 232304, 5739792)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d1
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
	Fn10157(m, b+3584, b+272, 473728, 5740008)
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
	jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jv
	if aw&4294967167 != 67 {
		goto aU
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695229179648540672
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
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+5744, b+1312, 444352, 5741448)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3648, b+1280, 206696, 5741520)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fC
aZ:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695231309952319488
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
	Fn10157(m, b+5744, b+1248, 444352, 5741592)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	Fn10157(m, b+3648, b+1216, 137896, 5741664)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fL
a2:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695231653549703168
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
	Fn10157(m, b+3632, b+1184, 444352, 5741736)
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
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if x == 0 {
		goto B
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f1
a6:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695232065866563584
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
	Fn10157(m, b+3600, b+1136, 444352, 5741808)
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
	bI = float64(0)
	goto r
ao:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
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
	bJ = float64(0)
	goto ag
ae:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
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
	Fn10157(m, b+5744, b+992, 747848, 5740800)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g7
	if bm&4294967167 != 67 {
		goto a7
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g9
a8:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if he&4294967167 != 67 {
		goto a9
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hg
ba:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hm
	Fn10157(m, b+3616, b+944, 725136, 5740872)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hr
bc:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hx
	Fn10157(m, b+3568, b+896, 760424, 5740944)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hA
be:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4695230347879645184
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695230073001738240
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bn
	jE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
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
	Fn10157(m, b+5744, b+656, 747848, 5740296)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = i
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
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
	z = float64(776640)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = r
	if r&4294967167 != 67 {
		goto bg
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = in
bh:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if is&4294967167 != 67 {
		goto bi
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iu
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iA
	Fn10157(m, b+3600, b+608, 724936, 5740368)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iF
bl:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iL
	Fn10157(m, b+5744, b+560, 760424, 5740440)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto bm
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4694907503777939456
bn:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iN
bo:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4695229798123831296
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695230073001738240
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
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iP
	Fn9072(m, b+3136, b+544)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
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
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bL, b, bM, bN, bO, f, e, d, bP, bQ, bR, B, bS, bT, bU, bV int32
	var C, bW, bX, bY, bZ, D, b0, b1, b2, b3, E, b4, b5, b6, b7, F int32
	var b8, b9, ca, cb, cc, cd, G, H, ce, cf, cg, ch, I, ci, cj, ck int32
	var cl, cm, J, cn, co, cp, K, L, cq, cr, cs, ct, cu, cv, cw, N int32
	var O, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, P, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, Q, c9, da, db, R, S, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM int32
	var c, dN, dO, T, dP, dQ, U, dR, dS, dT, dU, dV, V, dW, dX, W int64
	var X, dY, dZ, Y, Z, d0, d1, aa, d2, d3, ab, ac, d4, d5, ad, d6 int64
	var d7, t, d8, ae, d9, ea, af, eb, ec, ag, ah, ed, ee, ef, eg, eh int64
	var ai, ei, ej, aj, ek, el, ak, em, en, eo, al, ep, eq, am, er, es int64
	var an, et, ao, eu, ev, ap, ew, ex, aq, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, i, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ar, eR, eS int64
	var eT, eU, eV, eW, eX, as, eY, eZ, e0, at, au, e1, e2, j, e3, e4 int64
	var e5, e6, av, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aw, ax int64
	var fi, fj, ay, az, fk, fl, fm, fn, fo, fp, fq, aA, aB, fr, fs, aC int64
	var aD, ft, fu, fv, fw, fx, fy, fz, aE, aF, aG, fA, fB, aH, aI, fC int64
	var fD, fE, fF, fG, fH, fI, aJ, aK, aL, fJ, fK, fL, fM, fN, fO, fP int64
	var u, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aM, aN, aO, fZ, f0, aP int64
	var aQ, aR, f1, f2, aS, f3, f4, f5, f6, f7, f8, f9, aT, aU, aV, ga int64
	var gb, aW, gc, gd, aX, ge, gf, gg, gh, gi, aY, aZ, a0, a1, gj, gk int64
	var gl, gm, gn, a2, gp, gq, gr, gs, gt, gu, gv, gw, gx, k, a3, a4 int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, a5, a6, l, gH, gI, a7, gJ int64
	var gK, gL, n, a8, a9, gM, gN, gO, gP, gQ, gR, gS, gT, gU, ba, bb int64
	var bc, gV, gW, gX, bd, be, bf, gY, gZ, g0, g1, bg, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, o, hA int64
	var hB, bh, hC, hD, hE, hF, hG, bi, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bj int64
	var bk, h4, h5, v, h6, h7, bl, bm, h8, h9, ia, bn, bo, bp, ib, ic int64
	var id, ie, g, ig, p, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, q int64
	var iH, iI, iJ, iK, iL, iM, r, iN, iO, bq, iP, iQ, iR, iS, iT, h int64
	var iU, s, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, br, bs, jh, ji, w, jj, jk, bt int64
	var jl, bu, bv, bw, bx, jm, jn, jo, jp, by, bz, bA, jq, jr, js, jt float64
	var bB, ju, bC, jv, jw, bD, jx, jy, jz, bE, bF, bG, jA, bH, bI, bJ float64
	var x, y, bK, jB, z, A float64
	bL = m.G0
	b = bL - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bM-(b+3696)) < 131073 {
		goto g
	}
	Fn8678(m, b+3696)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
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
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dO
	Fn10157(m, b+3680, b+1936, 125304, 5675568)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jl = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	d = e + base.I32_trunc_sat_f64_u(jl)
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bP + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694906266827358208
c:
	m.G0 = b + 5760
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bH
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bm
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ia
	Fn10157(m, b+5744, b+704, 747848, 5676072)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	Fn874(m, b+3536, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bp+-1) {
		goto M
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto i
	}
j:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iT
	Fn10157(m, b+5744, b+528, 747848, 5676360)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iU
	if h == 0 {
		goto N
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if h != 7 {
		s = h
		A = z
		goto k
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		s = h
		A = z
		goto k
	}
N:
	s = 195
	A = float64(774672)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = s
	if s&4294967167 != 67 {
		goto O
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iW
P:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i1&4294967167 != 67 {
		goto Q
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i3
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i9
	Fn10157(m, b+3600, b+480, 724936, 5676432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jb
	Fn9896(m, b+3584, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if jc&4294967167 != 67 {
		goto S
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = je
l:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694901112866603008
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ji
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4694901731341893632
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = w
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bt
	Fn10143(m, l0, 7, b+2752)
	a = m.M
	goto c
m:
	bH = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bE
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bc
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gX
	Fn10157(m, b+5744, b+1040, 747848, 5676576)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	Fn874(m, b+3504, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bf+-1) {
		goto T
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto o
	}
p:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hG
	Fn10157(m, b+5744, b+864, 747848, 5676864)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bi
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hH
	if bi&4294967167 != 67 {
		goto U
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hJ
V:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hO&4294967167 != 67 {
		goto W
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hQ
X:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hW
	Fn10157(m, b+3616, b+816, 725136, 5676936)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hY
	Fn9896(m, b+3600, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hZ&4294967167 != 67 {
		goto Y
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h1
Z:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694901868780847104
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h5
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4694902418536660992
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = v
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bl
	Fn10143(m, l0, 7, b+2496)
	a = m.M
	goto c
q:
	bE = float64(127448)
	goto n
d:
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(R)
	S = e + R
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	jz = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gL
	Fn10157(m, b+3616, b+368, 473728, 5675928)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = n
	a8 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gP
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gQ&4294967167 != 67 {
		goto aa
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gS
ab:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694900494391312384
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bC
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = a1
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gl
	Fn10157(m, b+3600, b+1760, 212688, 5677872)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if c3 != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
	jv = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jv))))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(c4)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a2
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gp != a2 {
		goto ae
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jw, float64(1)) == 0 {
		goto s
	}
af:
	bD = float64(775136)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bD
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gu
	jx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	Q = e + c8
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gv
	jy = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jy
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gx
	Fn10157(m, b+3472, b+1696, 212688, 5677944)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	a3 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gB
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gC&4294967167 != 67 {
		goto ah
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gE
ai:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = a6
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4694905442193637376
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4694905648352067584
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	bC = float64(775136)
	goto r
aj:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5744, b+1568, 747848, 5678088)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aX
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ge
	if aX&4294967167 != 67 {
		goto ak
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gg
al:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4694906472985788416
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	Fn10143(m, l0, 3, b+1952)
	a = m.M
	goto c
am:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aV
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aW = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aV
	cZ = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cZ != 0 {
		goto aj
	}
	goto b
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4694905854510497792
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
an:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f9
	Fn9072(m, b+5744, b+1872)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aS
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if f3 != aS {
		goto ao
	}
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(ju, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f2
	Fn9872(m, b+3648, b+1808)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto v
x:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694905098596253696
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aq:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5744, b+1488)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto x
ar:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5744, b+1376, 444352, 5677152)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	cF = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cF == 0 {
		goto as
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3648, b+1344, 722640, 5677224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fm&4294967167 != 67 {
		goto at
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fo
au:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694903311889858560
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4694902555975614464
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2448)
	a = m.M
	goto c
av:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5744, b+1392)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto y
e:
	bE = float64(127432)
	goto n
aw:
	if t == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cC = Fn10003(m, b+1056)
	a = m.M
	if cC != 0 {
		goto q
	}
	goto e
f:
	bH = float64(127440)
	goto h
ax:
	if ab == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cB = Fn10003(m, b+720)
	a = m.M
	if cB != 0 {
		goto m
	}
	goto f
ay:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn10157(m, b+3664, b+400, 473728, 5675784)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if cu != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jp = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jp))))
	by = base.F64_convert_i32_u(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = by
	bA = by
aA:
	if base.F64_eq(bA, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(K)
	L = e + K
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[8]))))
	jn = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3584, b+64, 45304, 5675712)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3568, b+48, b+32, b+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if eM&4294967167 != 67 {
		goto aB
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eO
aC:
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4694899738477068288
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eT
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4694900219513405440
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aD:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5744, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cl
aF:
	if J != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ao
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ev
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	cn = Fn10130(m, b+1920, b+1904)
	a = m.M
	if cn == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ex
	Fn10157(m, b+5744, b+1888, 747848, 5678016)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ey
	if aq&4294967167 != 67 {
		goto an
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eA
	goto u
L:
	if f != 195 {
		goto aG
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cg
aH:
	if I != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = al
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eq
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	ci = Fn10130(m, b+1856, b+1840)
	a = m.M
	if ci == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = es
	Fn10157(m, b+5744, b+1824, 212688, 5677800)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = an
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = et
	if base.I32_wrap_i64(an) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	ck = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jm))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(ck)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cc
aJ:
	H = G & 65535
	if H == 105 {
		goto am
	}
	if H != 110 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ai
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	ce = Fn10130(m, b+1536, b+1520)
	a = m.M
	if ce == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5744, b+1504, 748272, 5677728)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ak
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = em
	if ak&4294967167 != 67 {
		goto aq
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eo
	goto x
J:
	if f != 195 {
		goto aK
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b6
aL:
	if F != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	b8 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b8 == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5744, b+1440, 444352, 5677008)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ca = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ca == 0 {
		goto ar
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3648, b+1408, 142880, 5677080)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if ef&4294967167 != 67 {
		goto av
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eh
	goto y
F:
	if f != 195 {
		goto aM
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b2
aN:
	if E != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ac
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	b4 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b4 == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5744, b+1072, 723208, 5676504)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = t
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d8
	if 1 < uint64(t+-1) {
		goto aw
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bY
aP:
	if D != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Z
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b0 = Fn10130(m, b+768, b+752)
	a = m.M
	if b0 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3664, b+736, 723208, 5676000)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(ab+-1) {
		goto ax
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bU
aR:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = V
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	bW = Fn10130(m, b+432, b+416)
	a = m.M
	if bW != 0 {
		goto ay
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = X
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	bX = Fn10130(m, b+160, b+144)
	a = m.M
	if bX == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694906266827358208
	goto c
H:
	if f != 195 {
		goto aS
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bQ
aT:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bS = Fn10130(m, b+128, b+112)
	a = m.M
	if bS == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3664, b+96, 232304, 5675640)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if dT&4294967167 != 67 {
		goto aD
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dV
	goto A
aS:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bR
	goto aT
aQ:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bV
	goto aR
aO:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bZ
	goto aP
aM:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b3
	goto aN
aK:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b7
	goto aL
aI:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cd
	goto aJ
aG:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = ch
	goto aH
aE:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cm
	goto aF
aB:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5744, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aC
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(N)
	O = e + N
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	jq = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	Fn10157(m, b+3584, b+272, 473728, 5675856)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	Fn9878(m, b+3568, b+256, b+240)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9870(m, b+5744, b+224, b+208, b+192)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jr
	if av&4294967167 != 67 {
		goto aU
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e8
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fb
	js = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694899738477068288
	Fn10143(m, l0, 3, b+3088)
	a = m.M
	goto c
aW:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bz) != 1 {
		goto d
	}
	goto z
az:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9872(m, b+3648, b+384)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if as != 1 {
		goto aW
	}
	bA = bz
	goto aA
aU:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+3136, b+176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aV
as:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5744, b+1312, 444352, 5677296)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	cJ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cJ == 0 {
		goto aX
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3648, b+1280, 206696, 5677368)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fv&4294967167 != 67 {
		goto aY
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fx
aZ:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694904067804102656
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5744, b+1328)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto au
aX:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5744, b+1248, 444352, 5677440)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aH
	cN = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cN == 0 {
		goto a0
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3648, b+1216, 137896, 5677512)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fE&4294967167 != 67 {
		goto a1
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fG
a2:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694904480120963072
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
aY:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5744, b+1264)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(P)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fJ
	jt = *(*float64)(unsafe.Add(a, uint32(P)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = jt
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3632, b+1184, 444352, 5677584)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5744, b+1168, b+1152)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if u == 0 {
		goto B
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if u != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bB
a4:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if fU&4294967167 != 67 {
		goto a5
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fW
a6:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694904961157300224
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
a1:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5744, b+1200)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto a2
B:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3600, b+1136, 444352, 5677656)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fT
	goto a4
a5:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5744, b+1120)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto a6
w:
	bC = float64(0)
	goto r
ao:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f7
	cW = Fn10149(m, b+1792, b+1776)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 1 {
		goto t
	}
	goto w
ak:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5744, b+1552)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto al
ac:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gn
	Fn9872(m, b+3584, b+1744)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ad
s:
	bD = float64(0)
	goto ag
ae:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gt
	c6 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 1 {
		goto af
	}
	goto s
ah:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gG
	Fn9072(m, b+5744, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ai
aa:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gU
	Fn9072(m, b+5744, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto ab
o:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g1
	Fn10157(m, b+5744, b+992, 747848, 5676648)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bg
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g2
	if bg&4294967167 != 67 {
		goto a7
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g4
a8:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if g9&4294967167 != 67 {
		goto a9
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hb
ba:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hh
	Fn10157(m, b+3616, b+944, 725136, 5676720)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hj
	Fn9896(m, b+3600, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hk&4294967167 != 67 {
		goto bb
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hm
bc:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hs
	Fn10157(m, b+3568, b+896, 760424, 5676792)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if ht&4294967167 != 67 {
		goto bd
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hv
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4694901868780847104
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hz
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694901731341893632
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bh
	jA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hC
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2608)
	a = m.M
	goto c
T:
	if bf == 0 {
		goto p
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gZ
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a7:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g6
	Fn9072(m, b+5744, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a8
a9:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hd
	Fn9072(m, b+5744, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ba
bb:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ho
	Fn9072(m, b+5744, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto bc
bd:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hx
	Fn9072(m, b+5744, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto be
U:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hL
	Fn9072(m, b+5744, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto V
W:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hS
	Fn9072(m, b+5744, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto X
Y:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h3
	Fn9072(m, b+5744, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Z
i:
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ie
	Fn10157(m, b+5744, b+656, 747848, 5676144)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = g
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ig
	if g == 0 {
		goto bf
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if g != 7 {
		p = g
		y = x
		goto C
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = g
		y = x
		goto C
	}
bf:
	p = 195
	y = float64(774672)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = p
	if p&4294967167 != 67 {
		goto bg
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ii
bh:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if in&4294967167 != 67 {
		goto bi
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ip
bj:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iv
	Fn10157(m, b+3600, b+608, 724936, 5676216)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ix
	Fn9896(m, b+3584, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if iy&4294967167 != 67 {
		goto bk
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iA
bl:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iG
	Fn10157(m, b+5744, b+560, 760424, 5676288)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if q == 0 {
		goto bm
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if q != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bK) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4694894172199452672
bn:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iI
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4694901112866603008
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iM
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4694901731341893632
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = r
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bq
	jB = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iP
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2864)
	a = m.M
	goto c
M:
	if bp == 0 {
		goto j
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ic
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
bg:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ik
	Fn9072(m, b+5744, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bh
bi:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ir
	Fn9072(m, b+5744, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bj
bk:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iC
	Fn9072(m, b+5744, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bl
bp:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iK
	Fn9072(m, b+3136, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	if q&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iY
	Fn9072(m, b+5744, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto P
Q:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	Fn9072(m, b+5744, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto R
S:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jg
	Fn9072(m, b+5744, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, b, a1, a2, h, c, a3, a4, a5, a6, a7, C, a8, a9, D, ba int32
	var bb, bc, bd, w, be, bf, bg, bh, bi, bj, x, bk, y, z, j, bl int32
	var bm, E, bn, bo, F, i, bp, bq, G, br, bs, bt, bu, bv, bw, bx int32
	var by, A, bz, bA, bB, bC, bD, H, e, I, bE, J, bF, bG, bH, K int32
	var f, L, bI, N, bJ, bK, bL, n, o, O, P, bM, bN, Q, g, R int32
	var bO, S, bP, bQ, bR, bS int32
	var d, T, U, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, V int64
	var W, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, X, Y, p int64
	var ch, ci, cj, ck, Z, aa, cl, cm, ab, cn, co, ac, ad, q, cp, cq int64
	var cr, cs, ae, af, ct, cu, ag, cv, ah, cw, ai, aj, r, cx, cy, cz int64
	var cA, ak, al, cB, cC, am, cD, cE, cF, cG, cH, cI, cJ, an, B, cK int64
	var ao, cL, cM, cN, cO, cP, cQ, ap, aq, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, ar, as, s, c2, c3, c4, c5, at, au, c6, c7, av int64
	var aw, ax, t, c8, c9, da, db, ay, az, dc, dd, aA, de, df, aB, aC int64
	var u, dg, dh, di, dj, aD, aE, dk, dl, aF, aG, v, dm, dn, do, dp int64
	var aH, dq, dr, ds, aI, aJ, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var aK, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, aM, dW, dX, dY, dZ, d0, aN, d1, d2, d3, aO int64
	var aP, d4, d5, d6, d7, d8, d9, ea, eb, ec, aQ, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el int64
	var em, en, eo, ep, aR, eq, er, aS, aT, es, et, eu, ev, ew, ex, aU float64
	var aV, ey, ez, aW, eA, eB, eC, eD, aX, eE, eF, aY, aZ, eG, eH, k float64
	var l, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW float64
	var eX, eY float64
	a0 = m.G0
	b = a0 - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+1904)) < 131073 {
		goto b
	}
	Fn8678(m, b+1904)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	em = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	en = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bU
	Fn9876(m, b+1888, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bY
	Fn10157(m, b+1824, b+1232, 210600, 5998488)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b0
	Fn9067(m, b+1840, b+1216)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b4
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if a6 != 4 {
		goto h
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = V
	W = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	Fn9085(m, b+1776, b+1200)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	C = base.B2i32(b5 == 1)
i:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if b6 != 1 {
		goto c
	}
	if C == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_add(eo, ep)
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if a9 == 0 {
		goto k
	}
	aR = base.F64_convert_i32_u(l1)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ce
	D = 1
	Fn9166(m, b+1616, b+1152, 210600, b+1136, 5998560, D)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	eq = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eq
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = X
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Y
	er = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ck
	Fn9876(m, b+1616, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	Fn9886(m, b+1584, b+1056, b+1040)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(ab+-1) {
		goto l
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aT = float64(0)
	w = base.F64_gt(aS, aT) | base.F64_lt(aS, aT) ^ 1
d:
	es = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = es
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ac
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ad
	et = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = et
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
	Fn9876(m, b+1616, b+1008, b+992, b+976, b+960)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	Fn9887(m, b+1616, b+944, b+928)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eu
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cv
	Fn10157(m, b+1616, b+912, 487464, 5998632)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = aR
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	ew = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ev
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	ex = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ex
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	Fn9876(m, b+1616, b+896, b+880, b+864, b+848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cC
	Fn9886(m, b+1536, b+832, b+816)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(am+-1) {
		goto m
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aV = float64(0)
	x = base.F64_gt(aU, aV) | base.F64_lt(aU, aV) ^ 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(x)
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cF&4294967167 != 67 {
		goto n
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cH
o:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = an
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = B
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cK
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4695825527267655680
	y = 3
	Fn10143(m, b+1744, y, b+1488)
	a = m.M
	z = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+1728, y)
	a = m.M
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	j = h + base.I32_trunc_sat_f64_u(ez)
	bl = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bl)
	bm = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = B
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(y)
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if E != 0 {
		goto p
	}
	bn = Fn10115(m, 882280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bn)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cN
	Fn9394(m, b+1616, b+768, 2596560, b+752)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
q:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cP
	Fn10112(m, z, 0, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+z))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 72
	aW = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aW
	F = 4
	Fn9120(m, b+1696, F)
	a = m.M
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	i = h + base.I32_trunc_sat_f64_u(eA)
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = eB
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cQ)
	bp = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bp)
	bq = 1864
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(bq)
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ap
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ap
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if G != 0 {
		goto r
	}
	br = Fn10115(m, 882320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(br)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cT
	Fn9394(m, b+1616, b+720, 2596632, b+704)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
s:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c1
	Fn9876(m, b+1616, b+688, b+672, b+656, b+640)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eC
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ar
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = as
	eD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eD
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	Fn9876(m, b+1616, b+624, b+608, b+592, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	Fn9887(m, b+1616, b+560, b+544)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l5)))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if av != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		k = float64(0)
		goto u
	}
t:
	eE = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eE
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aw
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ax
	eF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eF
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	db = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	Fn9876(m, b+1616, b+528, b+512, b+496, b+480)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dd
	Fn9886(m, b+1408, b+464, b+448)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(aA+-1) {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aZ = float64(0)
	A = base.F64_gt(aY, aZ) | base.F64_lt(aY, aZ) ^ 1
f:
	eG = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eG
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aC
	eH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eH
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dj
	Fn9876(m, b+1616, b+416, b+400, b+384, b+368)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	Fn9887(m, b+1616, b+352, b+336)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = base.F64_convert_i32_u(A)
u:
	l = base.F64_convert_i32_u(w)
	eI = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eI
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aF
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aG
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eJ
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	Fn9876(m, b+1616, b+320, b+304, b+288, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aH
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dq
	if base.I32_wrap_i64(aH) != 72 {
		goto w
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bC = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(eK))+12))
	if bC == 0 {
		goto x
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	Fn10157(m, b+1616, b+160, 111680, 5998704)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aI
	dt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dw
	eL = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dz
	H = 7
	Fn9120(m, b+1680, H)
	a = m.M
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	e = h + base.I32_trunc_sat_f64_u(eM)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eL
	I = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(I)
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = eN
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4693531946012114944
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(dA)
	bE = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bE)
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eO
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(dB)
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = eP
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(dC)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = k
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if J != 0 {
		goto y
	}
	bF = Fn10115(m, 882416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bF)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	Fn9394(m, b+1616, b+144, 2596704, b+128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
z:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	Fn9870(m, b+1808, b+112, b+96, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
g:
	m.G0 = b + 3952
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = 4607182418800017408
	C = 1
	goto i
c:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ca
	Fn9558(m, b+1760, b+1184, b+1168)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
k:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ab == 0 {
		w = D
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = co
	bd = Fn10003(m, b+1024)
	a = m.M
	w = base.B2i32(bd == 0)
	goto d
m:
	if base.B2i32(am == 0) != 0 {
		x = 1
		goto e
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	bj = Fn10003(m, b+800)
	a = m.M
	x = base.B2i32(bj == 0)
	goto e
n:
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cJ
	Fn9072(m, b+1616, b+784)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(E)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto s
v:
	if base.B2i32(aA == 0) != 0 {
		A = 1
		goto f
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	by = Fn10003(m, b+432)
	a = m.M
	A = base.B2i32(by == 0)
	goto f
w:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn10157(m, b+1616, b+256, 111680, 6320688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d9
	eV = *(*float64)(unsafe.Add(a, uint32(l4)))
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = 7
	Fn9120(m, b+1664, Q)
	a = m.M
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	g = h + base.I32_trunc_sat_f64_u(eW)
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = eX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = l
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(eb)
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(R)
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eY
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ec)
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693531946012114944
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eV
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = aX
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = k
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if S != 0 {
		goto A
	}
	bP = Fn10115(m, 910784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(bP)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ef
	Fn9394(m, b+1616, b+240, 5998776, b+224)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
B:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = el
	Fn9870(m, b+1616, b+208, b+192, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto g
x:
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = k
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 7
	Fn9120(m, b+1712, K)
	a = m.M
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	f = h + base.I32_trunc_sat_f64_u(eR)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = l
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dT)
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eS
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(L)
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693531946012114944
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = eQ
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dS)
	bI = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bI)
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = eU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(L)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = k
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if N != 0 {
		goto C
	}
	bJ = Fn10115(m, 882488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bJ)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	Fn9394(m, b+1616, b+64, 2596776, b+48)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
D:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	n = Fn10049(m, bL, 72)
	a = m.M
	o = h + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	O = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	Fn10109(m, n, P, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(n)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	Fn9301(m, b+1808, b+O, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto g
y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(J)
	goto z
C:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(N)
	goto D
A:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(S)
	goto B
}
func Fn5105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, b, bL, bM, bN, f, e, d, bO, bP, bQ, C, bR, bS, bT, bU int32
	var D, bV, bW, bX, bY, E, bZ, b0, b1, b2, F, b3, b4, b5, b6, G int32
	var b7, b8, b9, ca, cb, cc, H, I, cd, ce, cf, cg, J, ch, ci, cj int32
	var ck, cl, K, cm, cn, co, L, cp, cq, cr, cs, ct, cu, cv, N, O int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, P, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, Q, c8, c9, da, R, S, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL int32
	var c, dM, dN, T, dO, dP, U, dQ, dR, dS, dT, dU, V, dV, dW, W int64
	var X, dX, dY, Y, Z, dZ, d0, aa, d1, d2, ab, ac, d3, d4, ad, d5 int64
	var d6, r, d7, ae, d8, d9, af, ea, eb, ag, ah, ec, ed, ee, ef, eg int64
	var ai, eh, ei, aj, ej, ek, ak, el, em, en, al, eo, ep, am, eq, er int64
	var an, es, ao, et, eu, ap, ev, ew, aq, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, i, eH, eI, eJ, eK, eL, eM, eN, eO, eP, ar, as, at int64
	var eQ, eR, eS, eT, eU, eV, au, eW, eX, eY, av, aw, eZ, e0, j, e1 int64
	var e2, e3, e4, ax, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ay int64
	var az, fg, fh, aA, aB, fi, fj, fk, fl, fm, fn, fo, aC, aD, fp, fq int64
	var aE, aF, fr, fs, ft, fu, fv, fw, fx, aG, aH, fy, fz, aI, aJ, fA int64
	var fB, fC, fD, fE, fF, fG, aK, aL, fH, fI, fJ, fK, fL, fM, fN, s int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, aM, aN, fX, fY, aO, aP, fZ int64
	var f0, aQ, f1, f2, f3, f4, f5, f6, f7, aR, aS, aT, f8, f9, aU, ga int64
	var gb, aV, gc, gd, ge, gf, gg, aW, aX, t, gh, gi, gj, gk, gl, aY int64
	var gm, gn, gp, gq, gr, u, gs, gt, gu, gv, k, aZ, a0, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, a1, a2, a3, gF, gG, a4, a5, gH, gI, gJ int64
	var l, a6, a7, gK, gL, gM, gN, gO, gP, gQ, gR, gS, a8, a9, ba, gT int64
	var gU, gV, bb, bc, bd, gW, gX, gY, gZ, be, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, bf, hw, hx, hy, hz, v int64
	var bg, hA, hB, hC, hD, hE, bh, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, bi, bj int64
	var bk, h2, h3, h4, h5, bl, bm, h6, h7, h8, bn, bo, bp, h9, ia, ib int64
	var ic, g, id, n, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, o, iF int64
	var iG, iH, iI, iJ, iK, p, w, iL, iM, iN, iO, iP, iQ, iR, h, iS int64
	var q, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, bq, br, jf, jg, x, bs, jh, ji int64
	var jj, bt, bu, bv, bw, jk, jl, jm, bx, by, bz, jn, jo, jp, jq, bA float64
	var jr, bB, js, jt, bC, ju, jv, jw, bD, bE, bF, jx, bG, bH, bI, y float64
	var z, bJ, jy, A, B float64
	bK = m.G0
	b = bK - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bL-(b+3696)) < 131073 {
		goto g
	}
	Fn8678(m, b+3696)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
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
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dN
	Fn10157(m, b+3680, b+1936, 125304, 5652600)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	d = e + base.I32_trunc_sat_f64_u(jj)
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bO + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694797071578824704
c:
	m.G0 = b + 5760
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bG
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bm
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h8
	Fn10157(m, b+5744, b+704, 747848, 5653104)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	Fn5104(m, b+3536, l1, b+688)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bp+-1) {
		goto M
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto i
	}
j:
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iR
	Fn10157(m, b+5744, b+528, 747848, 5653392)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iS
	if h == 0 {
		goto N
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if h != 7 {
		q = h
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		q = h
		B = A
		goto k
	}
N:
	q = 67
	B = float64(761856)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = q
	if q&4294967167 != 67 {
		goto O
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iU
P:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if iZ&4294967167 != 67 {
		goto Q
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i1
R:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i7
	Fn10157(m, b+3600, b+480, 724936, 5653464)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i9
	Fn9896(m, b+3584, b+464)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if ja&4294967167 != 67 {
		goto S
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jc
l:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694791642740162560
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jg
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = x
	bs = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bs
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	Fn10143(m, l0, 7, b+2752)
	a = m.M
	goto c
m:
	bG = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bD
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ba
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gV
	Fn10157(m, b+5744, b+1040, 747848, 5653608)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	Fn5104(m, b+3504, l1, b+1024)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bd+-1) {
		goto T
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto o
	}
p:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hE
	Fn10157(m, b+5744, b+864, 747848, 5653896)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bh
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hF
	if bh&4294967167 != 67 {
		goto U
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hH
V:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hM&4294967167 != 67 {
		goto W
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hO
X:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hU
	Fn10157(m, b+3616, b+816, 725136, 5653968)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hW
	Fn9896(m, b+3600, b+800)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hX&4294967167 != 67 {
		goto Y
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hZ
Z:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bj
	bk = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694792192495976448
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4694792673532313600
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h5
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	Fn10143(m, l0, 7, b+2496)
	a = m.M
	goto c
q:
	bD = float64(127448)
	goto n
d:
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(R)
	S = e + R
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	jw = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gJ
	Fn10157(m, b+3616, b+368, 473728, 5652960)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = l
	a6 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gN
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gO&4294967167 != 67 {
		goto aa
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gQ
ab:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694789993472720896
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = t
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gj
	Fn10157(m, b+3600, b+1760, 212688, 5654904)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if c2 != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
	js = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	c3 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(js))))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(c3)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gm != aY {
		goto ae
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jt, float64(1)) == 0 {
		goto s
	}
af:
	u = 67
	bC = float64(762448)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bC
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gs
	ju = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	c7 = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	Q = e + c7
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gt
	jv = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jv
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gv
	Fn10157(m, b+3472, b+1696, 212688, 5654976)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	aZ = 4694796659261964288
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aZ
	a0 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aZ
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gz
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gA&4294967167 != 67 {
		goto ah
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gC
ai:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = a2
	a3 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4694796246945103872
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gG
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4694796453103534080
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	t = 67
	bB = float64(762424)
	goto r
aj:
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gb
	Fn10157(m, b+5744, b+1568, 747848, 5655120)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aV
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gc
	if aV&4294967167 != 67 {
		goto ak
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ge
al:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4694797346456731648
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	Fn10143(m, l0, 3, b+1952)
	a = m.M
	goto c
am:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aT
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f9
	aU = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aT
	cY = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cY != 0 {
		goto aj
	}
	goto b
u:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4694796727981441024
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
an:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f7
	Fn9072(m, b+5744, b+1872)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aQ
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if f1 != aQ {
		goto ao
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(jr, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f0
	Fn9872(m, b+3648, b+1808)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto v
x:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694795559750336512
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aq:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fY
	Fn9072(m, b+5744, b+1488)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto x
ar:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fh
	Fn10157(m, b+5744, b+1376, 444352, 5654184)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	cE = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cE == 0 {
		goto as
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fj
	Fn10157(m, b+3648, b+1344, 722640, 5654256)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fk&4294967167 != 67 {
		goto at
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fm
au:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694793498166034432
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4694792879690743808
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2448)
	a = m.M
	goto c
av:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ff
	Fn9072(m, b+5744, b+1392)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto y
e:
	bD = float64(127432)
	goto n
aw:
	if r == 0 {
		goto e
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fd
	cB = Fn10003(m, b+1056)
	a = m.M
	if cB != 0 {
		goto q
	}
	goto e
f:
	bG = float64(127440)
	goto h
ax:
	if ab == 0 {
		goto f
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	cA = Fn10003(m, b+720)
	a = m.M
	if cA != 0 {
		goto m
	}
	goto f
ay:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eT
	Fn10157(m, b+3664, b+400, 473728, 5652816)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if ct != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cu = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jm))))
	bx = base.F64_convert_i32_u(cu)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bx
	bz = bx
aA:
	if base.F64_eq(bz, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eD
	L = e + l1
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eE
	jl = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = jl
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eG
	Fn10157(m, b+3600, b+64, 45304, 5652744)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	Fn9870(m, b+3584, b+48, b+32, b+16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if eL&4294967167 != 67 {
		goto aB
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eN
aC:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = as
	at = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4694789031400046592
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4694789649875337216
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 195
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aD:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	Fn9072(m, b+5744, b+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = ck
aF:
	if K != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ao
	et = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eu
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	cm = Fn10130(m, b+1920, b+1904)
	a = m.M
	if cm == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ew
	Fn10157(m, b+5744, b+1888, 747848, 5655048)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ex
	if aq&4294967167 != 67 {
		goto an
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ez
	goto u
L:
	if f != 195 {
		goto aG
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cf
aH:
	if J != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = al
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ep
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	ch = Fn10130(m, b+1856, b+1840)
	a = m.M
	if ch == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = er
	Fn10157(m, b+5744, b+1824, 212688, 5654832)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = an
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = es
	if base.I32_wrap_i64(an) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jk = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cj = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jk))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(cj)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cb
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
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ei
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	cd = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cd == 0 {
		goto b
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ek
	Fn10157(m, b+5744, b+1504, 748272, 5654760)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ak
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = el
	if ak&4294967167 != 67 {
		goto aq
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = en
	goto x
J:
	if f != 195 {
		goto aK
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = b5
aL:
	if G != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d9
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	b7 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b7 == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eb
	Fn10157(m, b+5744, b+1440, 444352, 5654040)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	b9 = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if b9 == 0 {
		goto ar
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ed
	Fn10157(m, b+3648, b+1408, 142880, 5654112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if ee&4294967167 != 67 {
		goto av
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eg
	goto y
F:
	if f != 195 {
		goto aM
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b1
aN:
	if F != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ac
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d4
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	b3 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b3 == 0 {
		goto b
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d6
	Fn10157(m, b+5744, b+1072, 723208, 5653536)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = r
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d7
	if 1 < uint64(r+-1) {
		goto aw
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = bX
aP:
	if E != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Z
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d0
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	bZ = Fn10130(m, b+768, b+752)
	a = m.M
	if bZ == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d2
	Fn10157(m, b+3664, b+736, 723208, 5653032)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(ab+-1) {
		goto ax
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bT
aR:
	if D != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = V
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	bV = Fn10130(m, b+432, b+416)
	a = m.M
	if bV != 0 {
		goto ay
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = X
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	bW = Fn10130(m, b+160, b+144)
	a = m.M
	if bW == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694797071578824704
	goto c
H:
	if f != 195 {
		goto aS
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bP
aT:
	if C != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dP
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bR = Fn10130(m, b+128, b+112)
	a = m.M
	if bR == 0 {
		goto b
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	Fn10157(m, b+3664, b+96, 232304, 5652672)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if dS&4294967167 != 67 {
		goto aD
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dU
	goto A
aS:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bQ
	goto aT
aQ:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bU
	goto aR
aO:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = bY
	goto aP
aM:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b2
	goto aN
aK:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = b6
	goto aL
aI:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cc
	goto aJ
aG:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cg
	goto aH
aE:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cl
	goto aF
aB:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	Fn9072(m, b+5744, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aC
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(N)
	O = e + N
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	jn = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	Fn10157(m, b+3584, b+272, 473728, 5652888)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e0
	Fn9878(m, b+3568, b+256, b+240)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e4
	Fn9870(m, b+5744, b+224, b+208, b+192)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jo
	if ax&4294967167 != 67 {
		goto aU
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e6
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e9
	jp = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694789031400046592
	Fn10143(m, l0, 3, b+3088)
	a = m.M
	goto c
aW:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(by) != 1 {
		goto d
	}
	goto z
az:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eV
	Fn9872(m, b+3648, b+384)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if au != 1 {
		goto aW
	}
	bz = by
	goto aA
aU:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	Fn9072(m, b+3136, b+176)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aV
as:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	Fn10157(m, b+5744, b+1312, 444352, 5654328)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	cI = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cI == 0 {
		goto aX
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fs
	Fn10157(m, b+3648, b+1280, 206696, 5654400)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if ft&4294967167 != 67 {
		goto aY
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fv
aZ:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694794116641325056
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fo
	Fn9072(m, b+5744, b+1328)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto au
aX:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
	Fn10157(m, b+5744, b+1248, 444352, 5654472)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	cM = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cM == 0 {
		goto a0
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fB
	Fn10157(m, b+3648, b+1216, 137896, 5654544)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fC&4294967167 != 67 {
		goto a1
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fE
a2:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694794735116615680
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
aY:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fx
	Fn9072(m, b+5744, b+1264)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fH
	jq = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = jq
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fJ
	Fn10157(m, b+3632, b+1184, 444352, 5654616)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fN
	Fn9878(m, b+5744, b+1168, b+1152)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bA
a4:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if fS&4294967167 != 67 {
		goto a5
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fU
a6:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694795353591906304
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
a1:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fG
	Fn9072(m, b+5744, b+1200)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto a2
B:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fP
	Fn10157(m, b+3600, b+1136, 444352, 5654688)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fR
	goto a4
a5:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fW
	Fn9072(m, b+5744, b+1120)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto a6
w:
	t = 195
	bB = float64(0)
	goto r
ao:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f5
	cV = Fn10149(m, b+1792, b+1776)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 1 {
		goto t
	}
	goto w
ak:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gg
	Fn9072(m, b+5744, b+1552)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto al
ac:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gl
	Fn9872(m, b+3584, b+1744)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ad
s:
	u = 195
	bC = float64(0)
	goto ag
ae:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gr
	c5 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 1 {
		goto af
	}
	goto s
ah:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gE
	Fn9072(m, b+5744, b+1616)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ai
aa:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gS
	Fn9072(m, b+5744, b+288)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ab
o:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gZ
	Fn10157(m, b+5744, b+992, 747848, 5653680)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = be
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g0
	if be&4294967167 != 67 {
		goto a7
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g2
a8:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if g7&4294967167 != 67 {
		goto a9
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g9
ba:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hf
	Fn10157(m, b+3616, b+944, 725136, 5653752)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hh
	Fn9896(m, b+3600, b+928)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hi&4294967167 != 67 {
		goto bb
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hk
bc:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hq
	Fn10157(m, b+3568, b+896, 760424, 5653824)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if hr&4294967167 != 67 {
		goto bd
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ht
be:
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4694792192495976448
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694792673532313600
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hz
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = v
	bg = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bg
	jx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hA
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bg
	Fn10143(m, l0, 9, b+2608)
	a = m.M
	goto c
T:
	if bd == 0 {
		goto p
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gX
	dg = Fn10003(m, b+1008)
	a = m.M
	if dg == 0 {
		goto p
	}
	goto o
a7:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g4
	Fn9072(m, b+5744, b+976)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a8
a9:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hb
	Fn9072(m, b+5744, b+960)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ba
bb:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hm
	Fn9072(m, b+5744, b+912)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bc
bd:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hv
	Fn9072(m, b+5744, b+880)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto be
U:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hJ
	Fn9072(m, b+5744, b+848)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto V
W:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hQ
	Fn9072(m, b+5744, b+832)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto X
Y:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h1
	Fn9072(m, b+5744, b+784)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto Z
i:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ic
	Fn10157(m, b+5744, b+656, 747848, 5653176)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = g
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = id
	if g == 0 {
		goto bf
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if g != 7 {
		n = g
		z = y
		goto C
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		n = g
		z = y
		goto C
	}
bf:
	n = 67
	z = float64(761856)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	if n&4294967167 != 67 {
		goto bg
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ig
bh:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if il&4294967167 != 67 {
		goto bi
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = in
bj:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = it
	Fn10157(m, b+3600, b+608, 724936, 5653248)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iv
	Fn9896(m, b+3584, b+592)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if iw&4294967167 != 67 {
		goto bk
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iy
bl:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iE
	Fn10157(m, b+5744, b+560, 760424, 5653320)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if o == 0 {
		goto bm
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if o != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bJ) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4694780029148594176
bn:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iG
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4694790886825918464
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iK
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = p
	w = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = w
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = w
	jy = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iN
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = w
	Fn10143(m, l0, 9, b+2864)
	a = m.M
	goto c
M:
	if bp == 0 {
		goto j
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ia
	dx = Fn10003(m, b+672)
	a = m.M
	if dx == 0 {
		goto j
	}
	goto i
bg:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ii
	Fn9072(m, b+5744, b+640)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bh
bi:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ip
	Fn9072(m, b+5744, b+624)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bj
bk:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iA
	Fn9072(m, b+5744, b+576)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto bl
bp:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iI
	Fn9072(m, b+3136, b+544)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iW
	Fn9072(m, b+5744, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto P
Q:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i3
	Fn9072(m, b+5744, b+496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto R
S:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = je
	Fn9072(m, b+5744, b+448)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, b, bQ, bR, bS, f, e, d, bT, bU, bV, C, bW, bX, bY, bZ int32
	var D, b0, b1, b2, b3, E, b4, b5, b6, b7, F, b8, b9, ca, cb, G int32
	var cc, cd, ce, cf, cg, ch, H, I, ci, cj, ck, cl, J, cm, cn, co int32
	var cp, cq, K, cr, cs, ct, L, cu, cv, cw, cx, cy, cz, cA, N, O int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, P, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, Q, dd, de, df, R, S, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ int32
	var c, dR, dS, T, dT, dU, U, dV, dW, dX, dY, dZ, V, d0, d1, W int64
	var X, d2, d3, Y, Z, d4, d5, aa, d6, d7, ab, ac, d8, d9, ad, ea int64
	var eb, v, ec, ae, ed, ee, af, ef, eg, ag, ah, eh, ei, ej, ek, el int64
	var ai, em, en, aj, eo, ep, ak, eq, er, es, al, et, eu, am, ev, ew int64
	var an, ex, ao, ey, ez, ap, eA, eB, aq, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, l, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ar, as, w int64
	var eV, eW, eX, eY, eZ, e0, at, e1, e2, e3, au, av, e4, e5, n, e6 int64
	var e7, e8, e9, aw, fa, fb, fc, fd, ax, fe, ff, fg, fh, fi, fj, fk int64
	var ay, az, aA, fl, fm, aB, aC, fn, fo, fp, fq, fr, fs, ft, aD, aE int64
	var aF, fu, fv, aG, aH, fw, fx, fy, fz, fA, fB, fC, aI, aJ, aK, fD int64
	var fE, aL, aM, fF, fG, fH, fI, fJ, fK, fL, aN, aO, aP, fM, fN, fO int64
	var fP, fQ, fR, fS, x, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aQ, aR int64
	var aS, f2, f3, aT, aU, aV, f4, f5, aW, f6, f7, f8, f9, ga, gb, gc int64
	var aX, aY, aZ, a0, gd, ge, a1, gf, gg, a2, gh, gi, gj, gk, gl, a3 int64
	var a4, a5, a6, gm, gn, gp, gq, gr, a7, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, o, a8, a9, gB, gC, gD, gE, gF, gG, gH, gI, gJ, ba, bb int64
	var g, gK, gL, bc, gM, gN, gO, p, bd, be, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, bf, bg, bh, bi, gY, gZ, g0, bj, bk, bl, g1, g2, g3 int64
	var g4, bm, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, h, hB, hC, hD, hE, bn, hF, hG, hH, hI, hJ, bo, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, bp, bq, q, h7, h8, h9, ia, br, ib, ic, id int64
	var bs, bt, bu, ie, ig, ih, ii, i, ij, r, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, s, iK, iL, iM, iN, j, iO, iP, iQ, iR, bv, iS int64
	var iT, iU, iV, iW, k, iX, t, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, bw, bx, u int64
	var jk, jl, jm, jn int64
	var jo, by, bz, bA, bB, jp, jq, jr, bC, bD, bE, js, jt, ju, jv, bF float64
	var jw, bG, jx, jy, bH, jz, jA, jB, bI, bJ, bK, jC, bL, bM, bN, y float64
	var z, bO, jD, A, B float64
	bP = m.G0
	b = bP - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bQ-(b+3696)) < 131073 {
		goto g
	}
	Fn8678(m, b+3696)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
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
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dS
	Fn10157(m, b+3680, b+1936, 125304, 5661888)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	d = e + base.I32_trunc_sat_f64_u(jo)
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bT + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694843388506144768
c:
	m.G0 = b + 5760
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bL
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = br
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = id
	Fn10157(m, b+5744, b+704, 747848, 5662392)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn5190(m, b+3536, l1, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bu+-1) {
		goto M
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto i
	}
j:
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iW
	Fn10157(m, b+5744, b+528, 747848, 5662680)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = k
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iX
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
	B = float64(767472)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = t
	if t&4294967167 != 67 {
		goto O
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iZ
P:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i4&4294967167 != 67 {
		goto Q
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i6
R:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jc
	Fn10157(m, b+3600, b+480, 724936, 5662752)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = je
	Fn9896(m, b+3584, b+464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if jf&4294967167 != 67 {
		goto S
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jh
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bx
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694839471495970816
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4694840021251784704
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	Fn10143(m, l0, 7, b+2752)
	a = m.M
	goto c
m:
	bL = float64(767408)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bI
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bi
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g0
	Fn10157(m, b+5744, b+1040, 747848, 5662896)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	Fn5190(m, b+3504, l1, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bl+-1) {
		goto T
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto o
	}
p:
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hJ
	Fn10157(m, b+5744, b+864, 747848, 5663184)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bo
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hK
	if bo&4294967167 != 67 {
		goto U
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hM
V:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hR&4294967167 != 67 {
		goto W
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hT
X:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hZ
	Fn10157(m, b+3616, b+816, 725136, 5663256)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h1
	Fn9896(m, b+3600, b+800)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if h2&4294967167 != 67 {
		goto Y
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h4
Z:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bq
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694840433568645120
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4694840021251784704
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	Fn10143(m, l0, 7, b+2496)
	a = m.M
	goto c
q:
	bI = float64(767520)
	goto n
d:
	bc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(R)
	S = e + R
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))))
	jB = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gO
	Fn10157(m, b+3616, b+368, 473728, 5662248)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = p
	bd = 4694839127898587136
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gS
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gT&4294967167 != 67 {
		goto aa
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gV
ab:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694838784301203456
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bG
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = a6
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gp
	Fn10157(m, b+3600, b+1760, 212688, 5664192)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if c7 != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
	jx = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jx))))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(c8)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a7
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gs != a7 {
		goto ae
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jy, float64(1)) == 0 {
		goto s
	}
af:
	bH = float64(474904)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bH
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gx
	jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	dc = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	Q = e + dc
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gy
	jA = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jA
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gA
	Fn10157(m, b+3472, b+1696, 212688, 5664264)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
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
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gE
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gF&4294967167 != 67 {
		goto ah
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gH
ai:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bb
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4694842907469807616
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4694842976189284352
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	bG = float64(474904)
	goto r
aj:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gg
	Fn10157(m, b+5744, b+1568, 747848, 5664408)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a2
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gh
	if a2&4294967167 != 67 {
		goto ak
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gj
al:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4694843594664574976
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
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ge
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c3 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c3 != 0 {
		goto aj
	}
	goto b
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4694843182347714560
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
an:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gc
	Fn9072(m, b+5744, b+1872)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if f6 != aW {
		goto ao
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(jw, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	Fn9872(m, b+3648, b+1808)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto v
x:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694842495152947200
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aq:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn9072(m, b+5744, b+1488)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto x
ar:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fm
	Fn10157(m, b+5744, b+1376, 444352, 5663472)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cJ = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cJ == 0 {
		goto as
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fo
	Fn10157(m, b+3648, b+1344, 722640, 5663544)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fp&4294967167 != 67 {
		goto at
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fr
au:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694841052043935744
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4694840708446552064
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2448)
	a = m.M
	goto c
av:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fk
	Fn9072(m, b+5744, b+1392)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto y
e:
	bI = float64(767536)
	goto n
aw:
	if v == 0 {
		goto e
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fi
	cG = Fn10003(m, b+1056)
	a = m.M
	if cG != 0 {
		goto q
	}
	goto e
f:
	bL = float64(767424)
	goto h
ax:
	if ab == 0 {
		goto f
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fg
	cF = Fn10003(m, b+720)
	a = m.M
	if cF != 0 {
		goto m
	}
	goto f
ay:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eY
	Fn10157(m, b+3664, b+400, 473728, 5662104)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if cy != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cz = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jr))))
	bC = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bC
	bE = bC
aA:
	if base.F64_eq(bE, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eI
	L = e + l1
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eJ
	jq = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = jq
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	Fn10157(m, b+3600, b+64, 45304, 5662032)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn9870(m, b+3584, b+48, b+32, b+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if eQ&4294967167 != 67 {
		goto aB
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eS
aC:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = as
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4694838028386959360
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4694838303264866304
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aD:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	Fn9072(m, b+5744, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cp
aF:
	if K != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ao
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ez
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	cr = Fn10130(m, b+1920, b+1904)
	a = m.M
	if cr == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eB
	Fn10157(m, b+5744, b+1888, 747848, 5664336)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aq
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eC
	if aq&4294967167 != 67 {
		goto an
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eE
	goto u
L:
	if f != 195 {
		goto aG
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = ck
aH:
	if J != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = al
	et = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eu
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = al
	cm = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cm == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ew
	Fn10157(m, b+5744, b+1824, 212688, 5664120)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = an
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ex
	if base.I32_wrap_i64(an) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jp = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	co = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jp))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(co)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cg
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
	em = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	ci = Fn10130(m, b+1536, b+1520)
	a = m.M
	if ci == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ep
	Fn10157(m, b+5744, b+1504, 748272, 5664048)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ak
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eq
	if ak&4294967167 != 67 {
		goto aq
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = es
	goto x
J:
	if f != 195 {
		goto aK
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ca
aL:
	if G != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ee
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	cc = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cc == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eg
	Fn10157(m, b+5744, b+1440, 444352, 5663328)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ce = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ce == 0 {
		goto ar
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ei
	Fn10157(m, b+3648, b+1408, 142880, 5663400)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if ej&4294967167 != 67 {
		goto av
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = el
	goto y
F:
	if f != 195 {
		goto aM
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b6
aN:
	if F != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ac
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d9
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	b8 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b8 == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eb
	Fn10157(m, b+5744, b+1072, 723208, 5662824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = v
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ec
	if 1 < uint64(v+-1) {
		goto aw
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b2
aP:
	if E != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Z
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b4 = Fn10130(m, b+768, b+752)
	a = m.M
	if b4 == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	Fn10157(m, b+3664, b+736, 723208, 5662320)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(ab+-1) {
		goto ax
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bY
aR:
	if D != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = V
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	b0 = Fn10130(m, b+432, b+416)
	a = m.M
	if b0 != 0 {
		goto ay
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = X
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	b1 = Fn10130(m, b+160, b+144)
	a = m.M
	if b1 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694843388506144768
	goto c
H:
	if f != 195 {
		goto aS
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bU
aT:
	if C != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bW = Fn10130(m, b+128, b+112)
	a = m.M
	if bW == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	Fn10157(m, b+3664, b+96, 232304, 5661960)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if dX&4294967167 != 67 {
		goto aD
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dZ
	goto A
aS:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bV
	goto aT
aQ:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bZ
	goto aR
aO:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b3
	goto aP
aM:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b7
	goto aN
aK:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cb
	goto aL
aI:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ch
	goto aJ
aG:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cl
	goto aH
aE:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cq
	goto aF
aB:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn9072(m, b+5744, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aC
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(N)
	O = e + N
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))))
	js = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	Fn10157(m, b+3584, b+272, 473728, 5662176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn9878(m, b+3568, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	Fn9870(m, b+5744, b+224, b+208, b+192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jt
	if aw&4294967167 != 67 {
		goto aU
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fb
aV:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fe
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694838509423296512
	Fn10143(m, l0, 3, b+3088)
	a = m.M
	goto c
aW:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bD) != 1 {
		goto d
	}
	goto z
az:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	Fn9872(m, b+3648, b+384)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if at != 1 {
		goto aW
	}
	bE = bD
	goto aA
aU:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	Fn9072(m, b+3136, b+176)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aV
as:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fv
	Fn10157(m, b+5744, b+1312, 444352, 5663616)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cN = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cN == 0 {
		goto aX
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	Fn10157(m, b+3648, b+1280, 206696, 5663688)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fy&4294967167 != 67 {
		goto aY
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fA
aZ:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694841395641319424
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ft
	Fn9072(m, b+5744, b+1328)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto au
aX:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fE
	Fn10157(m, b+5744, b+1248, 444352, 5663760)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cR = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cR == 0 {
		goto a0
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fG
	Fn10157(m, b+3648, b+1216, 137896, 5663832)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fH&4294967167 != 67 {
		goto a1
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fJ
a2:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694841739238703104
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
aY:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fC
	Fn9072(m, b+5744, b+1264)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fM
	jv = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = jv
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fO
	Fn10157(m, b+3632, b+1184, 444352, 5663904)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	Fn9878(m, b+5744, b+1168, b+1152)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if x == 0 {
		goto B
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if x != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bF
a4:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if fX&4294967167 != 67 {
		goto a5
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fZ
a6:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694842220275040256
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
a1:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fL
	Fn9072(m, b+5744, b+1200)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto a2
B:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fU
	Fn10157(m, b+3600, b+1136, 444352, 5663976)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fW
	goto a4
a5:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f1
	Fn9072(m, b+5744, b+1120)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto a6
w:
	bG = float64(0)
	goto r
ao:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ga
	c0 = Fn10149(m, b+1792, b+1776)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 1 {
		goto t
	}
	goto w
ak:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gl
	Fn9072(m, b+5744, b+1552)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto al
ac:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gr
	Fn9872(m, b+3584, b+1744)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ad
s:
	bH = float64(0)
	goto ag
ae:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gw
	da = Fn10149(m, b+1728, b+1712)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 1 {
		goto af
	}
	goto s
ah:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gJ
	Fn9072(m, b+5744, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ai
aa:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gX
	Fn9072(m, b+5744, b+288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ab
o:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g4
	Fn10157(m, b+5744, b+992, 747848, 5662968)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bm
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g5
	if bm&4294967167 != 67 {
		goto a7
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g7
a8:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hc&4294967167 != 67 {
		goto a9
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = he
ba:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hk
	Fn10157(m, b+3616, b+944, 725136, 5663040)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hm
	Fn9896(m, b+3600, b+928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hn&4294967167 != 67 {
		goto bb
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hp
bc:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hv
	Fn10157(m, b+3568, b+896, 760424, 5663112)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if hw&4294967167 != 67 {
		goto bd
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hy
be:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4694840433568645120
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694839883812831232
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h
	bn = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bn
	jC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hF
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bn
	Fn10143(m, l0, 9, b+2608)
	a = m.M
	goto c
T:
	if bl == 0 {
		goto p
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g2
	dl = Fn10003(m, b+1008)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto o
a7:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g9
	Fn9072(m, b+5744, b+976)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a8
a9:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hg
	Fn9072(m, b+5744, b+960)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ba
bb:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hr
	Fn9072(m, b+5744, b+912)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto bc
bd:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hA
	Fn9072(m, b+5744, b+880)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto be
U:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hO
	Fn9072(m, b+5744, b+848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto V
W:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hV
	Fn9072(m, b+5744, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto X
Y:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h6
	Fn9072(m, b+5744, b+784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto Z
i:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ii
	Fn10157(m, b+5744, b+656, 747848, 5662464)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = i
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ij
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
	z = float64(767472)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = r
	if r&4294967167 != 67 {
		goto bg
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = il
bh:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if iq&4294967167 != 67 {
		goto bi
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = is
bj:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iy
	Fn10157(m, b+3600, b+608, 724936, 5662536)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iA
	Fn9896(m, b+3584, b+592)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if iB&4294967167 != 67 {
		goto bk
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iD
bl:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iJ
	Fn10157(m, b+5744, b+560, 760424, 5662608)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if s == 0 {
		goto bm
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if s != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bO) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4683735366128107520
bn:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iL
bo:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4694839471495970816
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4694839883812831232
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = j
	bv = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bv
	jD = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iS
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bv
	Fn10143(m, l0, 9, b+2864)
	a = m.M
	goto c
M:
	if bu == 0 {
		goto j
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ig
	dC = Fn10003(m, b+672)
	a = m.M
	if dC == 0 {
		goto j
	}
	goto i
bg:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	Fn9072(m, b+5744, b+640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bh
bi:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iu
	Fn9072(m, b+5744, b+624)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bj
bk:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iF
	Fn9072(m, b+5744, b+576)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bl
bp:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iN
	Fn9072(m, b+3136, b+544)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	if s&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i1
	Fn9072(m, b+5744, b+512)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto P
Q:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i8
	Fn9072(m, b+5744, b+496)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto R
S:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jj
	Fn9072(m, b+5744, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bM, b, bN, bO, bP, f, e, d, bQ, bR, bS, A, bT, bU, bV, bW int32
	var B, bX, bY, bZ, b0, C, b1, b2, b3, b4, D, b5, b6, b7, b8, E int32
	var b9, ca, cb, cc, cd, ce, F, G, cf, cg, ch, ci, H, cj, ck, cl int32
	var cm, cn, I, co, cp, cq, J, cr, cs, ct, cu, cv, cw, cx, K, L int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, N, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, O, da, db, dc, P, Q, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN int32
	var c, dO, dP, R, dQ, dR, S, dS, dT, dU, dV, dW, T, dX, dY, U int64
	var V, dZ, d0, W, X, d1, d2, Y, d3, d4, Z, aa, d5, d6, ab, d7 int64
	var d8, q, d9, ac, ea, eb, ad, ec, ed, ae, af, ee, ef, eg, eh, ei int64
	var ag, ej, ek, ah, el, em, ai, en, eo, ep, aj, eq, er, ak, es, et int64
	var al, eu, am, ev, ew, an, ex, ey, ao, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, i, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, ap, aq, ar int64
	var eS, eT, eU, eV, eW, eX, as, eY, eZ, e0, at, au, e1, e2, j, e3 int64
	var e4, e5, e6, av, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aw int64
	var ax, fi, fj, ay, az, fk, fl, fm, fn, fo, fp, fq, aA, aB, fr, fs int64
	var aC, aD, ft, fu, fv, fw, fx, fy, fz, aE, aF, fA, fB, aG, aH, fC int64
	var fD, fE, fF, fG, fH, fI, aI, aJ, fJ, fK, fL, fM, fN, fO, fP, r int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, aK, aL, fZ, f0, aM, aN, f1 int64
	var f2, aO, f3, f4, f5, f6, f7, f8, f9, aP, aQ, aR, ga, gb, aS, gc int64
	var gd, aT, ge, gf, gg, gh, gi, aU, aV, s, gj, gk, gl, gm, gn, aW int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, k, aX, aY, gy, gz, gA, gB int64
	var gC, gD, gE, gF, gG, aZ, a0, t, gH, gI, a1, a2, gJ, gK, gL, l int64
	var a3, a4, gM, gN, gO, gP, gQ, gR, gS, gT, gU, a5, a6, a7, gV, gW int64
	var gX, a8, a9, ba, gY, gZ, g0, g1, bb, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, bc, hy, hz, hA, hB, u, bd int64
	var hC, hD, hE, hF, hG, be, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bf, bg, bh int64
	var h4, h5, h6, h7, bi, bj, bk, h8, h9, ia, bl, bm, bn, ib, ic, id int64
	var ie, g, ig, n, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, o, iH int64
	var iI, iJ, iK, bo, iL, iM, iN, iO, v, bp, iP, iQ, iR, iS, iT, h int64
	var iU, p, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, bq, br, bs, jh, ji, jj, jk, bt int64
	var bu int64
	var jl, bv, bw, bx, by, jm, jn, jo, bz, bA, bB, jp, jq, jr, js, bC float64
	var jt, bD, ju, jv, bE, jw, jx, jy, bF, bG, bH, jz, bI, bJ, bK, w float64
	var x, bL, jA, y, z float64
	bM = m.G0
	b = bM - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bN-(b+3696)) < 131073 {
		goto g
	}
	Fn8678(m, b+3696)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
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
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dP
	Fn10157(m, b+3680, b+1936, 125304, 5691912)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jl = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	d = e + base.I32_trunc_sat_f64_u(jl)
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bQ + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694986187578802176
c:
	m.G0 = b + 5760
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bI
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bk
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ia
	Fn10157(m, b+5744, b+704, 747848, 5692416)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	Fn5242(m, b+3536, l1, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bn+-1) {
		goto M
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto i
	}
j:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iT
	Fn10157(m, b+5744, b+528, 747848, 5692704)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iU
	if h == 0 {
		goto N
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if h != 7 {
		p = h
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		p = h
		z = y
		goto k
	}
N:
	p = 195
	z = float64(3152)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = p
	if p&4294967167 != 67 {
		goto O
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iW
P:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i1&4294967167 != 67 {
		goto Q
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i3
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i9
	Fn10157(m, b+3600, b+480, 724936, 5692776)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jb
	Fn9896(m, b+3584, b+464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if jc&4294967167 != 67 {
		goto S
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = je
l:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = br
	bs = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694981377215430656
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4694981583373860864
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jk
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bu
	Fn10143(m, l0, 7, b+2752)
	a = m.M
	goto c
m:
	bI = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bF
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a7
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gX
	Fn10157(m, b+5744, b+1040, 747848, 5692920)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	Fn5242(m, b+3504, l1, b+1024)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(ba+-1) {
		goto T
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto o
	}
p:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hG
	Fn10157(m, b+5744, b+864, 747848, 5693208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = be
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hH
	if be&4294967167 != 67 {
		goto U
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hJ
V:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if hO&4294967167 != 67 {
		goto W
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hQ
X:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hW
	Fn10157(m, b+3616, b+816, 725136, 5693280)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hY
	Fn9896(m, b+3600, b+800)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hZ&4294967167 != 67 {
		goto Y
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h1
Z:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bg
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694981858251767808
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4694981583373860864
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h7
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bi
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bj
	Fn10143(m, l0, 7, b+2496)
	a = m.M
	goto c
q:
	bF = float64(127448)
	goto n
d:
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(P)
	Q = e + P
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))))
	jy = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gL
	Fn10157(m, b+3616, b+368, 473728, 5692272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = l
	a3 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gP
	Fn9876(m, b+3600, b+352, b+336, b+320, b+304)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if gQ&4294967167 != 67 {
		goto aa
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gS
ab:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694980758740140032
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = s
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gl
	Fn10157(m, b+3600, b+1760, 212688, 5694216)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if c4 != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	c5 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ju))))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(c5)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aW
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if gp != aW {
		goto ae
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(jv, float64(1)) == 0 {
		goto s
	}
af:
	bE = float64(784472)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bE
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gu
	jw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	O = e + c9
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gv
	jx = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jx
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gx
	Fn10157(m, b+3472, b+1696, 212688, 5694288)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	aX = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aX
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gB
	Fn9876(m, b+3456, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if gC&4294967167 != 67 {
		goto ah
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gE
ai:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = a0
	t = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4694985362945081344
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gI
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4694985569103511552
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 7, b+2048)
	a = m.M
	goto c
t:
	s = 67
	bD = float64(784440)
	goto r
aj:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5744, b+1568, 747848, 5694432)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aT
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ge
	if aT&4294967167 != 67 {
		goto ak
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gg
al:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4694986462456709120
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	Fn10143(m, l0, 3, b+1952)
	a = m.M
	goto c
am:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aR
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aS = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	c0 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c0 != 0 {
		goto aj
	}
	goto b
u:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4694985912700895232
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
an:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f9
	Fn9072(m, b+5744, b+1872)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4607182418800017408
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aO
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if f3 != aO {
		goto ao
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(jt, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f2
	Fn9872(m, b+3648, b+1808)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto v
x:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694984744469790720
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aq:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5744, b+1488)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto x
ar:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5744, b+1376, 444352, 5693496)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	cG = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cG == 0 {
		goto as
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3648, b+1344, 722640, 5693568)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fm&4294967167 != 67 {
		goto at
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fo
au:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694982682885488640
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2400)
	a = m.M
	goto c
y:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4694982064410198016
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2448)
	a = m.M
	goto c
av:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5744, b+1392)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto y
e:
	bF = float64(127432)
	goto n
aw:
	if q == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cD = Fn10003(m, b+1056)
	a = m.M
	if cD != 0 {
		goto q
	}
	goto e
f:
	bI = float64(127440)
	goto h
ax:
	if Z == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cC = Fn10003(m, b+720)
	a = m.M
	if cC != 0 {
		goto m
	}
	goto f
ay:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn10157(m, b+3664, b+400, 473728, 5692128)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if cv != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cw = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jo))))
	bz = base.F64_convert_i32_u(cw)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bz
	bB = bz
aA:
	if base.F64_eq(bB, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eF
	J = e + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eG
	jn = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = jn
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	Fn10157(m, b+3600, b+64, 45304, 5692056)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	Fn9870(m, b+3584, b+48, b+32, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if eN&4294967167 != 67 {
		goto aB
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eP
aC:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aq
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4694980208984326144
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 4694980552581709824
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 195
	Fn10143(m, l0, 5, b+3184)
	a = m.M
	goto c
aD:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	Fn9072(m, b+5744, b+80)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cm
aF:
	if I != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = am
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ew
	an = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = am
	co = Fn10130(m, b+1920, b+1904)
	a = m.M
	if co == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ey
	Fn10157(m, b+5744, b+1888, 747848, 5694360)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ao
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ez
	if ao&4294967167 != 67 {
		goto an
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eB
	goto u
L:
	if f != 195 {
		goto aG
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ch
aH:
	if H != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aj
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = er
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aj
	cj = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cj == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = et
	Fn10157(m, b+5744, b+1824, 212688, 5694144)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = al
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eu
	if base.I32_wrap_i64(al) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cl = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jm))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(cl)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cd
aJ:
	G = F & 65535
	if G == 105 {
		goto am
	}
	if G != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ag
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	cf = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cf == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = em
	Fn10157(m, b+5744, b+1504, 748272, 5694072)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ai
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = en
	if ai&4294967167 != 67 {
		goto aq
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ep
	goto x
J:
	if f != 195 {
		goto aK
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b7
aL:
	if E != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ac
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eb
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	b9 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b9 == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ed
	Fn10157(m, b+5744, b+1440, 444352, 5693352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	cb = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cb == 0 {
		goto ar
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	Fn10157(m, b+3648, b+1408, 142880, 5693424)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if eg&4294967167 != 67 {
		goto av
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ei
	goto y
F:
	if f != 195 {
		goto aM
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b3
aN:
	if D != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aa
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d6
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	b5 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b5 == 0 {
		goto b
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d8
	Fn10157(m, b+5744, b+1072, 723208, 5692848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = q
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d9
	if 1 < uint64(q+-1) {
		goto aw
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bZ
aP:
	if C != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = X
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d2
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	b1 = Fn10130(m, b+768, b+752)
	a = m.M
	if b1 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	Fn10157(m, b+3664, b+736, 723208, 5692344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(Z+-1) {
		goto ax
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bV
aR:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = T
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	U = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	bX = Fn10130(m, b+432, b+416)
	a = m.M
	if bX != 0 {
		goto ay
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = V
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	W = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	bY = Fn10130(m, b+160, b+144)
	a = m.M
	if bY == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694986187578802176
	goto c
H:
	if f != 195 {
		goto aS
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bR
aT:
	if A != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = R
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	S = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	bT = Fn10130(m, b+128, b+112)
	a = m.M
	if bT == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	Fn10157(m, b+3664, b+96, 232304, 5691984)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if dU&4294967167 != 67 {
		goto aD
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dW
	goto A
aS:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bS
	goto aT
aQ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bW
	goto aR
aO:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b0
	goto aP
aM:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b4
	goto aN
aK:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b8
	goto aL
aI:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ce
	goto aJ
aG:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ci
	goto aH
aE:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cn
	goto aF
aB:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	Fn9072(m, b+5744, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aC
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(K)
	L = e + K
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))))
	jp = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	Fn10157(m, b+3584, b+272, 473728, 5692200)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	Fn9878(m, b+3568, b+256, b+240)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9870(m, b+5744, b+224, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jq
	if av&4294967167 != 67 {
		goto aU
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e8
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fb
	jr = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694980208984326144
	Fn10143(m, l0, 3, b+3088)
	a = m.M
	goto c
aW:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bA) != 1 {
		goto d
	}
	goto z
az:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9872(m, b+3648, b+384)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if as != 1 {
		goto aW
	}
	bB = bA
	goto aA
aU:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+3136, b+176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aV
as:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5744, b+1312, 444352, 5693640)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	cK = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cK == 0 {
		goto aX
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3648, b+1280, 206696, 5693712)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fv&4294967167 != 67 {
		goto aY
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fx
aZ:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694983301360779264
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5744, b+1328)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto au
aX:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5744, b+1248, 444352, 5693784)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aG
	cO = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cO == 0 {
		goto a0
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3648, b+1216, 137896, 5693856)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if fE&4294967167 != 67 {
		goto a1
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fG
a2:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694983851116593152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
aY:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5744, b+1264)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(N)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fJ
	js = *(*float64)(unsafe.Add(a, uint32(N)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = js
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3632, b+1184, 444352, 5693928)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5744, b+1168, b+1152)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if r == 0 {
		goto B
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if r != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = bC
a4:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if fU&4294967167 != 67 {
		goto a5
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fW
a6:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694984538311360512
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
a1:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5744, b+1200)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto a2
B:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3600, b+1136, 444352, 5694000)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fT
	goto a4
a5:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5744, b+1120)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto a6
w:
	s = 195
	bD = float64(0)
	goto r
ao:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f7
	cX = Fn10149(m, b+1792, b+1776)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 1 {
		goto t
	}
	goto w
ak:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5744, b+1552)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto al
ac:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gn
	Fn9872(m, b+3584, b+1744)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ad
s:
	bE = float64(784480)
	goto ag
ae:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gt
	c7 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 1 {
		goto af
	}
	goto s
ah:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gG
	Fn9072(m, b+5744, b+1616)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ai
aa:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gU
	Fn9072(m, b+5744, b+288)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ab
o:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g1
	Fn10157(m, b+5744, b+992, 747848, 5692992)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bb
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g2
	if bb&4294967167 != 67 {
		goto a7
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g4
a8:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if g9&4294967167 != 67 {
		goto a9
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hb
ba:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hh
	Fn10157(m, b+3616, b+944, 725136, 5693064)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hj
	Fn9896(m, b+3600, b+928)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if hk&4294967167 != 67 {
		goto bb
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hm
bc:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hs
	Fn10157(m, b+3568, b+896, 760424, 5693136)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if ht&4294967167 != 67 {
		goto bd
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hv
be:
	bc = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4694981858251767808
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694981583373860864
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hB
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = u
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bd
	jz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hC
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2608)
	a = m.M
	goto c
T:
	if ba == 0 {
		goto p
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gZ
	di = Fn10003(m, b+1008)
	a = m.M
	if di == 0 {
		goto p
	}
	goto o
a7:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g6
	Fn9072(m, b+5744, b+976)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a8
a9:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hd
	Fn9072(m, b+5744, b+960)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto ba
bb:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ho
	Fn9072(m, b+5744, b+912)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto bc
bd:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hx
	Fn9072(m, b+5744, b+880)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto be
U:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hL
	Fn9072(m, b+5744, b+848)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto V
W:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hS
	Fn9072(m, b+5744, b+832)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto X
Y:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h3
	Fn9072(m, b+5744, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto Z
i:
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ie
	Fn10157(m, b+5744, b+656, 747848, 5692488)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = g
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ig
	if g == 0 {
		goto bf
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if g != 7 {
		n = g
		x = w
		goto C
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		n = g
		x = w
		goto C
	}
bf:
	n = 195
	x = float64(3152)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	if n&4294967167 != 67 {
		goto bg
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ii
bh:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if in&4294967167 != 67 {
		goto bi
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ip
bj:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iv
	Fn10157(m, b+3600, b+608, 724936, 5692560)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ix
	Fn9896(m, b+3584, b+592)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if iy&4294967167 != 67 {
		goto bk
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iA
bl:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iG
	Fn10157(m, b+5744, b+560, 760424, 5692632)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if o == 0 {
		goto bm
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if o != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bL) != 0 {
		goto D
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4683735366128107520
bn:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iI
bo:
	bo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4694981377215430656
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4694981583373860864
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iO
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = v
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bp
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iP
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4676634170280116224
	Fn10143(m, l0, 9, b+2864)
	a = m.M
	goto c
M:
	if bn == 0 {
		goto j
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ic
	dz = Fn10003(m, b+672)
	a = m.M
	if dz == 0 {
		goto j
	}
	goto i
bg:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ik
	Fn9072(m, b+5744, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bh
bi:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ir
	Fn9072(m, b+5744, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bj
bk:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iC
	Fn9072(m, b+5744, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bl
bp:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iK
	Fn9072(m, b+3136, b+544)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bo
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bp
	}
	goto bn
O:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iY
	Fn9072(m, b+5744, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto P
Q:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	Fn9072(m, b+5744, b+496)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto R
S:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jg
	Fn9072(m, b+5744, b+448)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto l
	goto l
}
