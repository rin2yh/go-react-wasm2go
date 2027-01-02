package p115

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p114"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bE, b, bF, bG, bH, f, e, d, bI, bJ, bK, C, bL, bM, bN, bO int32
	var D, bP, bQ, bR, bS, E, bT, bU, bV, bW, F, bX, bY, bZ, b0, G int32
	var b1, b2, b3, b4, b5, b6, H, I, b7, b8, b9, ca, J, cb, K, L int32
	var cc, cd, ce, cf, N, cg, ch, ci, O, cj, ck, cl, cm, cn, co, cp int32
	var P, Q, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, R, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var S, T, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt int32
	var c, du, dv, U, dw, dx, V, dy, dz, dA, dB, dC, W, dD, dE, X int64
	var Y, dF, dG, Z, aa, dH, dI, ab, dJ, dK, ac, ad, dL, dM, ae, dN int64
	var dO, s, dP, af, dQ, dR, ag, dS, dT, ah, ai, dU, dV, dW, dX, dY int64
	var aj, dZ, d0, ak, d1, d2, al, d3, d4, d5, am, d6, d7, an, ao, d8 int64
	var d9, ea, i, ap, aq, eb, ec, ed, ee, ef, eg, eh, ar, ei, ej, as int64
	var ek, el, at, em, en, eo, ep, eq, er, es, et, eu, ev, j, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, au, av, aw, eF, eG, eH, eI, eJ, eK int64
	var ax, eL, eM, eN, ay, az, eO, eP, k, eQ, eR, eS, eT, aA, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, aB, aC, e5, e6, aD, aE, e7 int64
	var e8, e9, fa, fb, fc, fd, aF, aG, fe, ff, aH, aI, fg, fh, fi, fj int64
	var fk, fl, fm, aJ, aK, fn, fo, aL, aM, fp, fq, fr, fs, ft, fu, fv int64
	var aN, aO, fw, fx, fy, fz, fA, fB, fC, t, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, aP, aQ, fM, fN, aR, aS, fO, fP, aT, aU, fQ, fR, aV int64
	var aW, aX, fS, fT, aY, fU, fV, aZ, fW, fX, fY, fZ, f0, a0, a1, a2 int64
	var f1, f2, f3, l, a3, a4, f4, f5, f6, f7, f8, f9, ga, gb, gc, a5 int64
	var a6, a7, gd, ge, gf, a8, a9, ba, gg, gh, gi, gj, bb, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, n int64
	var u, gT, gU, gV, gW, gX, gY, gZ, bc, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var bd, be, hn, ho, v, bf, hp, hq, bg, hr, hs, ht, bh, bi, bj, hu int64
	var hv, hw, hx, g, hy, o, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var p, hZ, h0, h1, h2, bk, bl, h3, h4, q, w, h5, h6, h7, h8, h9 int64
	var ia, h, ib, r, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, bm, bn, iz, iA, x, bo int64
	var iB, iC int64
	var iD, bp, bq, br, bs, iE, iF, iG, bt, bu, bv, iH, iI, iJ, iK, bw float64
	var iL, bx, by, bz, iM, bA, bB, bC, y, z, bD, A, B float64
	bE = m.G0
	b = bE - 5504
	m.G0 = b
	if 33030144 <= uint32(b+3440) {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+3440)) < 131073 {
		goto g
	}
	Fn8678(m, b+3440)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
g:
	c = 0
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
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dv
	Fn10157(m, b+3424, b+1808, 125304, 5711352)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	d = e + base.I32_trunc_sat_f64_u(iD)
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bI + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695083219479953408
c:
	m.G0 = b + 5504
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bA
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bg
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ht
	Fn10157(m, b+5488, b+704, 747848, 5711856)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	Fn100(m, b+3280, l1, b+688)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(bj+-1) {
		goto I
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto i
	}
j:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ia
	Fn10157(m, b+5488, b+528, 747848, 5712144)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = h
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ib
	if h == 0 {
		goto J
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if h != 7 {
		r = h
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		r = h
		B = A
		goto k
	}
J:
	r = 67
	B = float64(795160)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = r
	if r&4294967167 != 67 {
		goto K
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = id
L:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if ij&4294967167 != 67 {
		goto M
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = il
N:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ir
	Fn10157(m, b+3344, b+480, 724936, 5712216)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = it
	Fn9896(m, b+3328, b+464)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if iu&4294967167 != 67 {
		goto O
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iw
l:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695077240885477376
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iA
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = x
	bo = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bo
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	Fn10143(m, l0, 7, b+2544)
	a = m.M
	goto c
m:
	bA = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bx
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a7
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gf
	Fn10157(m, b+5488, b+1040, 747848, 5712360)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	Fn100(m, b+3232, l1, b+1024)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(ba+-1) {
		goto P
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto o
	}
p:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gZ
	Fn10157(m, b+5488, b+864, 747848, 5712648)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bc
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = g0
	if bc&4294967167 != 67 {
		goto Q
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g2
R:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if g7&4294967167 != 67 {
		goto S
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g9
T:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hf
	Fn10157(m, b+3360, b+816, 725136, 5712720)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hh
	Fn9896(m, b+3344, b+800)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hi&4294967167 != 67 {
		goto U
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hk
V:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695077721921814528
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ho
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = v
	bf = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bf
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	Fn10143(m, l0, 7, b+2288)
	a = m.M
	goto c
q:
	bx = float64(127448)
	goto n
d:
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(S)
	T = e + S
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	iL = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f3
	Fn10157(m, b+3360, b+368, 473728, 5711712)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l
	a3 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f7
	Fn9876(m, b+3344, b+352, b+336, b+320, b+304)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if f8&4294967167 != 67 {
		goto W
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ga
X:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695076484971233280
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	Fn10143(m, l0, 3, b+2800)
	a = m.M
	goto c
Y:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fV
	Fn10157(m, b+5488, b+1568, 747848, 5713728)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aZ
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = fW
	if aZ&4294967167 != 67 {
		goto Z
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fY
aa:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4695083631796813824
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 0
	Fn10143(m, l0, 3, b+1824)
	a = m.M
	goto c
ab:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aX
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fT
	aY = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aX
	cQ = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cQ != 0 {
		goto Y
	}
	goto b
r:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4695082738443616256
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	Fn10143(m, l0, 3, b+1872)
	a = m.M
	goto c
ac:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fR
	Fn9072(m, b+5488, b+1744)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto r
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695082394846232576
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
	Fn10143(m, l0, 3, b+1920)
	a = m.M
	goto c
ad:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fP
	Fn9072(m, b+5488, b+1616)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto s
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4695081707651465216
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
ae:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fN
	Fn9072(m, b+5488, b+1488)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto t
af:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e6
	Fn10157(m, b+5488, b+1376, 444352, 5712936)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aD
	cy = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cy == 0 {
		goto ag
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e8
	Fn10157(m, b+3392, b+1344, 722640, 5713008)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if e9&4294967167 != 67 {
		goto ah
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fb
ai:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4695078890152919040
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2192)
	a = m.M
	goto c
u:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695078065519198208
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2240)
	a = m.M
	goto c
aj:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e4
	Fn9072(m, b+5488, b+1392)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto u
e:
	bx = float64(127432)
	goto n
ak:
	if s == 0 {
		goto e
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e2
	cv = Fn10003(m, b+1056)
	a = m.M
	if cv != 0 {
		goto q
	}
	goto e
f:
	bA = float64(127440)
	goto h
al:
	if ac == 0 {
		goto f
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e0
	cu = Fn10003(m, b+720)
	a = m.M
	if cu != 0 {
		goto m
	}
	goto f
am:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	Fn10157(m, b+3408, b+400, 473728, 5711568)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if cn != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	co = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iG))))
	bt = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bt
	bv = bt
ao:
	if base.F64_eq(bv, float64(1)) != 0 {
		goto v
	}
	goto d
w:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = es
	O = e + l1
	et = int64(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = et
	iF = *(*float64)(unsafe.Add(a, uint32(O)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = iF
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	Fn10157(m, b+3344, b+64, 45304, 5711496)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	Fn9870(m, b+3328, b+48, b+32, b+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if eA&4294967167 != 67 {
		goto ap
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eC
aq:
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = av
	aw = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4695075454179082240
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695076141373849600
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	Fn10143(m, l0, 5, b+2976)
	a = m.M
	goto c
ar:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	Fn9072(m, b+5488, b+80)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto w
C:
	if f != 195 {
		goto as
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = ce
at:
	if N != 105 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ar
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ej
	as = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ar
	cg = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cg == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = el
	Fn10157(m, b+5488, b+1760, 747848, 5713656)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = at
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = em
	if at&4294967167 != 67 {
		goto ac
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eo
	goto r
H:
	if f != 195 {
		goto au
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = b9
av:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = am
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d7
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = am
	cb = Fn10130(m, b+1728, b+1712)
	a = m.M
	if cb == 0 {
		goto b
	}
	ao = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(K)
	L = e + K
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))))
	iE = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ea
	Fn10157(m, b+3360, b+1696, 212688, 5713584)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = i
	ap = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ap
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ee
	Fn9876(m, b+3344, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if ef&4294967167 != 67 {
		goto ad
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eh
	goto s
G:
	if f != 195 {
		goto aw
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = b5
ax:
	I = H & 65535
	if I == 105 {
		goto ab
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aj
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d0
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	b7 = Fn10130(m, b+1536, b+1520)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d2
	Fn10157(m, b+5488, b+1504, 748272, 5713512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = al
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d3
	if al&4294967167 != 67 {
		goto ae
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d5
	goto t
F:
	if f != 195 {
		goto ay
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = bZ
az:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = af
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dR
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	b1 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b1 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dT
	Fn10157(m, b+5488, b+1440, 444352, 5712792)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	b3 = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if b3 == 0 {
		goto af
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dV
	Fn10157(m, b+3392, b+1408, 142880, 5712864)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if dW&4294967167 != 67 {
		goto aj
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dY
	goto u
B:
	if f != 195 {
		goto aA
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = bV
aB:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ad
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dM
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	bX = Fn10130(m, b+1104, b+1088)
	a = m.M
	if bX == 0 {
		goto b
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dO
	Fn10157(m, b+5488, b+1072, 723208, 5712288)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = s
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dP
	if 1 < uint64(s+-1) {
		goto ak
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto e
	}
	goto q
A:
	if f != 195 {
		goto aC
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = bR
aD:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aa
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dI
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	bT = Fn10130(m, b+768, b+752)
	a = m.M
	if bT == 0 {
		goto b
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dK
	Fn10157(m, b+3408, b+736, 723208, 5711784)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(ac+-1) {
		goto al
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto f
	}
	goto m
E:
	if f != 195 {
		goto aE
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bN
aF:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = W
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dE
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	bP = Fn10130(m, b+432, b+416)
	a = m.M
	if bP != 0 {
		goto am
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dG
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	bQ = Fn10130(m, b+160, b+144)
	a = m.M
	if bQ == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695083219479953408
	goto c
D:
	if f != 195 {
		goto aG
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bJ
aH:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = U
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dx
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	bL = Fn10130(m, b+128, b+112)
	a = m.M
	if bL == 0 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	Fn10157(m, b+3408, b+96, 232304, 5711424)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if dA&4294967167 != 67 {
		goto ar
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dC
	goto w
aG:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bK
	goto aH
aE:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bO
	goto aF
aC:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = bS
	goto aD
aA:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = bW
	goto aB
ay:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = b0
	goto az
aw:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = b6
	goto ax
au:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = ca
	goto av
as:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = cf
	goto at
ap:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	Fn9072(m, b+5488, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aq
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(P)
	Q = e + P
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))))
	iH = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	Fn10157(m, b+3328, b+272, 473728, 5711640)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eP
	Fn9878(m, b+3312, b+256, b+240)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eT
	Fn9870(m, b+5488, b+224, b+208, b+192)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iI
	if aA&4294967167 != 67 {
		goto aI
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eV
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eY
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4695075454179082240
	Fn10143(m, l0, 3, b+2880)
	a = m.M
	goto c
aK:
	if base.I32_wrap_i64(ax) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bu) != 1 {
		goto d
	}
	goto v
an:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eK
	Fn9872(m, b+3392, b+384)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if ax != 1 {
		goto aK
	}
	bv = bu
	goto ao
aI:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	Fn9072(m, b+2928, b+176)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aJ
ag:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ff
	Fn10157(m, b+5488, b+1312, 444352, 5713080)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	cC = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cC == 0 {
		goto aL
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fh
	Fn10157(m, b+3392, b+1280, 206696, 5713152)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fi&4294967167 != 67 {
		goto aM
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fk
aN:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695079646067163136
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2144)
	a = m.M
	goto c
ah:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fd
	Fn9072(m, b+5488, b+1328)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ai
aL:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fo
	Fn10157(m, b+5488, b+1248, 444352, 5713224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cG = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cG == 0 {
		goto aO
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fq
	Fn10157(m, b+3392, b+1216, 137896, 5713296)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fr&4294967167 != 67 {
		goto aP
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ft
aQ:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4695080264542453760
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	Fn10143(m, l0, 3, b+2096)
	a = m.M
	goto c
aM:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fm
	Fn9072(m, b+5488, b+1264)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	R = e + l1
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(R)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fw
	iK = *(*float64)(unsafe.Add(a, uint32(R)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = iK
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fy
	Fn10157(m, b+3376, b+1184, 444352, 5713368)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fC
	Fn9878(m, b+5488, b+1168, b+1152)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if t == 0 {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if t != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto x
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bw
aS:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if fH&4294967167 != 67 {
		goto aT
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fJ
aU:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4695081364054081536
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 0
	Fn10143(m, l0, 3, b+2048)
	a = m.M
	goto c
aP:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fv
	Fn9072(m, b+5488, b+1200)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aQ
x:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fE
	Fn10157(m, b+3344, b+1136, 444352, 5713440)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fG
	goto aS
aT:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fL
	Fn9072(m, b+5488, b+1120)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aU
Z:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f0
	Fn9072(m, b+5488, b+1552)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aa
W:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gc
	Fn9072(m, b+5488, b+288)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto X
o:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gj
	Fn10157(m, b+5488, b+992, 747848, 5712432)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bb
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gk
	if bb&4294967167 != 67 {
		goto aV
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gm
aW:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if gs&4294967167 != 67 {
		goto aX
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gu
aY:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gA
	Fn10157(m, b+3360, b+944, 725136, 5712504)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gC
	Fn9896(m, b+3344, b+928)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gD&4294967167 != 67 {
		goto aZ
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gF
a0:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gL
	Fn10157(m, b+3312, b+896, 760424, 5712576)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if gM&4294967167 != 67 {
		goto a1
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gO
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695077721921814528
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gS
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	u = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = u
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = u
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gV
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = u
	Fn10143(m, l0, 9, b+2400)
	a = m.M
	goto c
P:
	if ba == 0 {
		goto p
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gh
	cY = Fn10003(m, b+1008)
	a = m.M
	if cY == 0 {
		goto p
	}
	goto o
aV:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gp
	Fn9072(m, b+5488, b+976)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aW
aX:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	Fn9072(m, b+5488, b+960)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aY
aZ:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gH
	Fn9072(m, b+5488, b+912)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto a0
a1:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gQ
	Fn9072(m, b+5488, b+880)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto a2
Q:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g4
	Fn9072(m, b+5488, b+848)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto R
S:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hb
	Fn9072(m, b+5488, b+832)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto T
U:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hm
	Fn9072(m, b+5488, b+784)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto V
i:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hx
	Fn10157(m, b+5488, b+656, 747848, 5711928)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = g
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hy
	if g == 0 {
		goto a3
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if g != 7 {
		o = g
		z = y
		goto y
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		o = g
		z = y
		goto y
	}
a3:
	o = 67
	z = float64(795160)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = o
	if o&4294967167 != 67 {
		goto a4
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hA
a5:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if hF&4294967167 != 67 {
		goto a6
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hH
a7:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hN
	Fn10157(m, b+3344, b+608, 724936, 5712000)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hP
	Fn9896(m, b+3328, b+592)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if hQ&4294967167 != 67 {
		goto a8
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hS
a9:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hY
	Fn10157(m, b+5488, b+560, 760424, 5712072)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if p == 0 {
		goto ba
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if p != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(bD) != 0 {
		goto z
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695066451927629824
bb:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h0
bc:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695077240885477376
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h4
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = q
	w = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = w
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = w
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
	Fn10143(m, l0, 9, b+2656)
	a = m.M
	goto c
I:
	if bj == 0 {
		goto j
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hv
	df = Fn10003(m, b+672)
	a = m.M
	if df == 0 {
		goto j
	}
	goto i
a4:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hC
	Fn9072(m, b+5488, b+640)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a5
a6:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hJ
	Fn9072(m, b+5488, b+624)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto a7
a8:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hU
	Fn9072(m, b+5488, b+576)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a9
bd:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h2
	Fn9072(m, b+2928, b+544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto bc
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = p
	if p&4294967167 != 67 {
		goto bd
	}
	goto bb
K:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ig
	Fn9072(m, b+5488, b+512)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto L
M:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = in
	Fn9072(m, b+5488, b+496)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto N
O:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iy
	Fn9072(m, b+5488, b+448)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cr, b, cs, ct, d, j, e, cu, ak, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, al, cF, am, g, cG, an, cH, cI, cJ, ao, ap, cK, aq int32
	var h, cL, ar, cM, cN, cO, y, z, as, at, cP, cQ, au, av, cR, aw int32
	var i, cS, ax, cT, cU, cV, ay, az, aA, cW, cX, cY, cZ, c0, P, aB int32
	var Q, c1, f, aC, c2, c3, aD, c4, R, c5, c6, c7, aE, aF, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, x, r, k, dl, aG int32
	var dm, aH, S, dn, do, dp, aI, dq, dr, ds, aJ, aK, aL, A, dt, aM int32
	var T, du, dv, dw, aN, dx, dy, dz, aO, dA, aP, aQ, dB, dC, dD, aR int32
	var U, aS, s, dE, aT, dF, dG, dH, aU, aV, dI, dJ, dK, aW, V, aX int32
	var t, dL, aY, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, aZ, a0, W, B, d6, d7, d8, d9, u int32
	var a1, ea, C, eb, ec, ed, ee, ef, a2, a3, eg, eh, ei, ej, ek, el int32
	var a4, a5, X, D, em, en, eo, ep, v, a6, eq, E, er, es, et, eu int32
	var ev, Y, a7, ew, ex, ey, ez, F, G, a8, eA, a9, Z, eB, eC, eD int32
	var eE, eF, l int32
	var c, ba, bb, eG, eH, eI, aa, bc, eJ, eK, eL, eM, eN, eO, eP, bd int64
	var eQ, eR, eS, eT, eU, eV, be, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, bf, e8, e9, fa, fb, fc, bg, fd, fe, ff, fg, fh, fi int64
	var fj, fk, bh, fl, fm, fn, fo, fp, fq, fr, fs, ft, bi, w, bj, bk int64
	var fu, fv, fw, fx, fy, fz, bl, bm, fA, bn, fB, fC, bo, bp, n, fD int64
	var fE, o, bq, br, fF, fG, fH, fI, fJ, bs, fK, fL, fM, H, fN, I int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, bt, bu, fW, fX, fY, fZ, f0, f1 int64
	var bv, bw, f2, bx, f3, by, ab, ac, bz, f4, f5, bA, bB, ad, bC, f6 int64
	var f7, f8, f9, J, p, ae, bD, ga, gb, bE, bF, bG, gc, gd, ge, gf int64
	var bH, bI, gg, bJ, gh, gi, gj, af, gk, gl, bK, gm, ag, gn, gp, gq int64
	var gr, q, bL, bM, gs, gt, gu, gv, bN, bO, gw, gx, gy, gz, bP, bQ int64
	var gA, bR, gB, gC, gD, gE, gF, gG, gH, gI, bS, gJ, gK, gL, bT, bU int64
	var gM, gN, bV, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, bW, gZ int64
	var bX, bY, ah, ai, bZ, b0, g0, g1, b1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, b2, hd, he, hf, hg, hh, b3, hi, hj, hk, hl, hm int64
	var hn, ho, b4, b5, b6, b7, hp, hq, hr, hs, b8, ht, hu, hv, aj, K int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, b9, hY, hZ, h0 int64
	var L, h1, N, h2, h3, h4, h5, h6, h7, h8, h9, ca, cb, ia, ib, ic int64
	var id, ie, ig, ih, ii, cc, ij, ik, il, im, in, cd, ce, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, cf, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR float64
	var iS, cg, ch, iT, ci, iU, cj, iV, O, iW, iX, ck, iY, iZ, cl, i0 float64
	var cm, i1, cn, i2, i3, co, i4, cp, i5, cq, i6 float64
	cr = m.G0
	b = cr - 4720
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cs-(b+2672)) < 131073 {
		goto p
	}
	Fn8678(m, b+2672)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 4)
	a = m.M
	e = d + j
	iD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = iD
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ba)
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto w
	}
	Fn10056(m, j)
	a = m.M
w:
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = iE
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bb)
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto x
	}
	Fn10056(m, j)
	a = m.M
x:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eH
	Fn10157(m, b+2640, b+1856, 3152, 5612352)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eI
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aa
	ak = base.I32_wrap_i64(aa)
	if uint32(ak) <= 2 {
		goto q
	}
	Fn10056(m, j)
	a = m.M
	if ak != 33 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	if cv != 0 {
		cf = float64(87808)
		goto y
	}
	cw = Fn9358(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cf = base.F64_convert_i32_u(cw)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = cf
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bc
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bc
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eL
	Fn9164(m, b+2304, b+1824, b+1808)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
z:
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_ne(iG, float64(0)) != 0 {
		goto A
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	Fn10157(m, b+2304, b+272, 710344, 5612424)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bd
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eQ
	if base.I32_wrap_i64(bd) != 72 {
		goto B
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iH))+12))
	if cC == 0 {
		goto C
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	Fn10157(m, b+2576, b+160, 111680, 5612496)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eU
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	al = d + cE
	iI = *(*float64)(unsafe.Add(a, uint32(al)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = 4
	Fn9120(m, b+2496, am)
	a = m.M
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	g = d + base.I32_trunc_sat_f64_u(iJ)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681419794640011264
	cG = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cG)
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = iK
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cF)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = iI
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if an != 0 {
		goto D
	}
	cH = Fn10115(m, 756688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cH)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	Fn9394(m, b+2304, b+144, 2502240, b+128)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
E:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e4
	Fn9870(m, b+2608, b+112, b+96, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	l = l2
b:
	iB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iC
	m.G0 = b + 4720
	return
a:
	return
q:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eN
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn9034(m, b+2304, b+1840, 12, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto z
A:
	ay = 0
	az = Fn10106(m, ay, 2)
	a = m.M
	aA = d + az
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay
	bi = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bi
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 72
	bj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bj
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(az)
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = w
	Fn9121(m, b+2624, b+1792, b+1776, b+1760)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if cX == 0 {
		goto F
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fz
	Fn9166(m, b+2608, b+1744, 3152, b+1728, 5612640, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bm
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fA
	bn = bm & 4294967295
	if bn == 72 {
		goto G
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fC
	Fn9115(m, b+2304, b+1712)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bo
	Fn10116(m, b+1696)
	a = m.M
G:
	c0 = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aB = base.I32_trunc_sat_f64_u(iR)
	Q = d + aB
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	f = c0
d:
	if bn != 72 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aC <= f {
		goto e
	}
	if uint32(aC) <= uint32(f) {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(c2) <= uint32(f) {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+c3+f<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = n
g:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bw
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f2
	if base.I32_wrap_i64(bw) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(aB)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bx
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn9424(m, b+2576, b+1488, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
J:
	x = b + 2576
	r = f + 1
h:
	by = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = by
	ab = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ab
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	k = base.I32_wrap_i64(ab)
	if uint32(k+-80) < 12 {
		ae = ac
		goto r
	}
	bz = 0
	if k == 72 {
		J = bz
		goto i
	}
	if k == 195 {
		J = bz
		goto i
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f5
	Fn9115(m, b+2304, b+1472)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bA
	Fn10116(m, b+1456)
	a = m.M
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	aG = base.I32_trunc_sat_f64_u(iV)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bC = ad & 4294967295
	if bC != 0 {
		goto K
	}
	if aG == 0 {
		J = ad
		goto i
	}
K:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f7
	Fn9207(m, b+2304, b+1424)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f9
	bK = ad
	aK = base.B2i32(bC == 0) | base.B2i32(aG != 0)
	aL = 1
L:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gm
	O = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ag
	A = base.I32_wrap_i64(ag)
	if uint32(A) < 3 {
		goto M
	}
	Fn10056(m, j)
	a = m.M
M:
	if aL == 0 {
		goto N
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gp
	Fn9207(m, b+2304, b+1264)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gr
	aO = aK
O:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if bK != 0 {
		goto P
	}
	if aO == 0 {
		goto Q
	}
P:
	Fn10117(m)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gI
	Fn9116(m, b+2304, b+1248)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(aP)
	aQ = d + aP
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+32)))
	iX = *(*float64)(unsafe.Add(a, uint32(aQ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bS
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gJ
	Fn10157(m, b+2496, b+1232, 724328, 5612712)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gL
	Fn10157(m, b+2432, b+1216, 721928, 5612784)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bT
	Fn10157(m, b+2400, b+1200, 455464, 5612856)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gN
	aR = 0
	U = 2
	aS = Fn10106(m, aR, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aS))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 72
	ck = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ck
	Fn9120(m, b+2352, U)
	a = m.M
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	s = d + base.I32_trunc_sat_f64_u(iY)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(A)
	dE = 72
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(dE)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = ck
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = O
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(U)
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if aT != 0 {
		goto R
	}
	dF = Fn10115(m, 756784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(dF)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bV
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gQ
	Fn9394(m, b+2304, b+1184, 2502384, b+1168)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
S:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gY
	Fn9876(m, b+2448, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(aU)
	aV = d + aU
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+32)))
	iZ = *(*float64)(unsafe.Add(a, uint32(aV)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bW
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gZ
	Fn10157(m, b+2304, b+1088, 724344, 5612928)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	Fn10157(m, b+2304, b+1072, 721928, 5613000)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	Fn10157(m, b+2304, b+1056, 455464, 5613072)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bZ
	aW = 0
	V = 2
	aX = Fn10106(m, aW, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aX))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 72
	cl = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cl
	Fn9120(m, b+2304, V)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g1
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	t = d + base.I32_trunc_sat_f64_u(i0)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(gG)
	dL = 72
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(dL)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = cl
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = iW
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(V)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if aY != 0 {
		goto T
	}
	dM = Fn10115(m, 756816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(dM)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g4
	Fn9394(m, b+2304, b+1040, 2502456, b+1024)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
U:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	Fn9876(m, b+2336, b+1008, b+992, b+976, b+960)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if dP != 33 {
		goto V
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if dQ != 0 {
		cm = float64(87832)
		goto W
	}
	dR = Fn9365(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cm = base.F64_convert_i32_u(dR)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cm
	b2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b2
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b2
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hf
	Fn9164(m, b+2304, b+928, b+912)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
X:
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_ne(i1, float64(0)) != 0 {
		goto Y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if dW != 33 {
		goto Z
	}
	dX = *(*int32)(unsafe.Add(a, _consts[15]))
	if dX != 0 {
		cn = float64(87832)
		goto aa
	}
	dY = Fn9365(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cn = base.F64_convert_i32_u(dY)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cn
	b3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b3
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b3
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hk
	Fn9164(m, b+2304, b+880, b+864)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
ab:
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto ac
	}
Y:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	d3 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(i3))+12))
	if d3 == 0 {
		goto ad
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b4
	Fn10157(m, b+2304, b+736, 111680, 5613144)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b6
	d5 = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[16]))))
	W = aZ * 12
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	if uint32(d6) <= uint32(B) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17]))) = B + a0
	d7 = *(*int32)(unsafe.Add(a, _consts[19]))
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(B)>>4)))) = uint8(d8)
	u = B
af:
	a1 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ea + u
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hq
	eb = 0
	Fn10109(m, u, eb, b+720)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hs
	Fn10109(m, u, 1, b+704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(u)
	ec = *(*int32)(unsafe.Add(a, _consts[15]))
	if ec != 0 {
		co = float64(87832)
		goto ag
	}
	ed = Fn9365(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	co = base.F64_convert_i32_u(ed)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = co
	b8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hv
	Fn8940(m, b+2384, b+688, b+672)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if aj == 0 {
		goto s
	}
	if aj != 7 {
		goto ah
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(i4) == 0 {
		goto s
	}
ah:
	a2 = Fn10114(m, j, 1)
	a = m.M
	a3 = d + a2
	*(*uint8)(unsafe.Add(a, uint32(a3)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(a3)+8)) = O
	eg = Fn10113(m, P+6307, a2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(eg)
	if base.I32_wrap_i64(aj) != 32 {
		goto ai
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = K
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	Fn8768(m, b+2304, b+592, b+576, b+560)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hB
aj:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hR
	Fn9870(m, b+2304, b+544, b+528, b+512)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hT
	f = r
	goto d
B:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fh
	Fn10157(m, b+2544, b+256, 111680, 6307872)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fj
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(au)
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	av = d + au
	iO = *(*float64)(unsafe.Add(a, uint32(av)+8))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = 4
	Fn9120(m, b+2416, aw)
	a = m.M
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	i = d + base.I32_trunc_sat_f64_u(iP)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681419794640011264
	cS = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(cS)
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = iQ
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(cR)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = iO
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if ax != 0 {
		goto ak
	}
	cT = Fn10115(m, 908752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(cT)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	Fn9394(m, b+2304, b+240, 5612568, b+224)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
al:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ft
	Fn9870(m, b+2624, b+208, b+192, b+176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	l = l2
	goto b
C:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e6
	ap = d + ao
	iL = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = 4
	Fn9120(m, b+2544, aq)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	h = d + base.I32_trunc_sat_f64_u(iM)
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(e7)
	cL = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cL)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681419794640011264
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = iN
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = iL
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if ar != 0 {
		goto am
	}
	cM = Fn10115(m, 756736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(cM)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
	Fn9394(m, b+2304, b+64, 2502312, b+48)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
an:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	y = Fn10049(m, cO, 72)
	a = m.M
	z = d + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	as = 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + as
	at = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
	Fn10109(m, y, at, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(y)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	Fn9301(m, b+2608, b+as, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	l = l2
	goto b
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(an)
	goto E
am:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ar)
	goto an
ak:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ax)
	goto al
F:
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 97192)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 97192)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bv
	goto g
e:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if fH != 0 {
		goto ap
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto aq
	}
ap:
	Fn10117(m)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fJ
	Fn9116(m, b+2304, b+1648)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
aq:
	da = *(*int32)(unsafe.Add(a, uint32(aA)))
	if da == 0 {
		l = l2
		goto b
	}
	db = *(*int32)(unsafe.Add(a, _consts[15]))
	if db != 0 {
		ci = float64(87832)
		goto ar
	}
	dc = Fn9365(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ci = base.F64_convert_i32_u(dc)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = ci
	bs = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bs
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fM
	Fn8940(m, b+2304, b+1632, b+1616)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = H
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fN
	if H == 0 {
		goto as
	}
	if H != 7 {
		goto u
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(iU) != 0 {
		goto u
	}
as:
	Fn10017(m, 42, 97192)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fE
	Fn9207(m, b+2560, b+1680)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	R = d + base.I32_trunc_sat_f64_u(iS)
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(c5) < 3 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(c6) <= 2 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+c7)+16))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = o
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(br+-1) {
		goto au
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		x = b + 2560
		r = f
		goto h
	}
	goto e
I:
	if n&4398046511104 != 0 {
		aD = b + 2304
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
j:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bq
	goto k
at:
	if o&4398046511104 != 0 {
		aE = b + 2144
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
au:
	aF = b + 2560
	if br == 0 {
		x = aF
		r = f
		goto h
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
	c8 = Fn10003(m, b+1664)
	a = m.M
	if c8 == 0 {
		x = aF
		r = f
		goto h
	}
	goto e
u:
	dg = Fn10113(m, P+6309, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(dg)
	if base.I32_wrap_i64(H) != 32 {
		goto av
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = I
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = I
	Fn8768(m, b+2304, b+1536, b+1520, b+1504)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fT
	l = b + 2608
	goto b
av:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fV
	Fn10157(m, b+2304, b+1600, 54560, 6308376)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bt
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fZ
	Fn9870(m, b+2304, b+1584, b+1568, b+1552)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f1
	l = b + 2608
	goto b
l:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gl
	aJ = 0
	bK = af
	aK = aJ
	aL = aJ
	goto L
c:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bI
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gg
	if base.I32_wrap_i64(bI) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(aH)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bJ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gh
	Fn9424(m, b+2528, b+1440, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
aw:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gj
	af = J
	goto l
m:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bH
	goto c
r:
	if k&-129 != 67 {
		goto ax
	}
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bD
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gb
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bD
	Fn9060(m, b+2544, b+1376, b+1360)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	af = ae
	goto l
i:
	if k != 72 {
		ae = J
		goto r
	}
	aH = base.I32_trunc_sat_f64_u(cj)
	S = d + aH
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if dn == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if do == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dp)))
	if p == 0 {
		goto m
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2304)) = p
		goto c
	}
	if p&4398046511104 != 0 {
		aI = b + 2304
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
ax:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bG
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bG
	Fn9878(m, b+2304, b+1408, b+1392)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gf
	af = ae
	goto l
N:
	if k != 72 {
		goto ay
	}
	aM = base.I32_trunc_sat_f64_u(cj)
	T = d + aM
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(du) < 2 {
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dv) <= 1 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dw)+8))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = q
o:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bQ
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gA
	if base.I32_wrap_i64(bQ) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aM)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bR
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gB
	Fn9424(m, b+2512, b+1280, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
aA:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gD
v:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gF
	aO = 0
	goto O
n:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bP
	goto o
ay:
	if k&-129 != 67 {
		goto aB
	}
	bL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bM
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	Fn9060(m, b+2304, b+1312, b+1296)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gv
	goto v
az:
	if q&4398046511104 != 0 {
		aN = b + 2304
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
aB:
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bO
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bO
	Fn9878(m, b+2304, b+1344, b+1328)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gz
	goto v
R:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aT)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aY)
	goto U
V:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hh
	dU = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+2304, b+944, 32, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto X
s:
	goto ao
ac:
	cd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cd
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cq
	Z = d + a9
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	i6 = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ce
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	io = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iA
	Fn774(m, b+2304, eB, b+848, b+832, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	f = r
	goto d
Z:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hm
	d1 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+2304, b+896, 32, d1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto ab
ad:
	el = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[16]))))
	X = a4 * 12
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17])))
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	if uint32(em) <= uint32(D) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))) = D + a5
	en = *(*int32)(unsafe.Add(a, _consts[19]))
	eo = 72
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(D)>>4)))) = uint8(eo)
	v = D
aD:
	a6 = 0
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	E = eq + v
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hV
	er = 0
	Fn10109(m, v, er, b+496)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hX
	Fn10109(m, v, 1, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(v)
	es = *(*int32)(unsafe.Add(a, _consts[15]))
	if es != 0 {
		cp = float64(87832)
		goto aE
	}
	et = Fn9365(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cp = base.F64_convert_i32_u(et)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cp
	b9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h0
	Fn8940(m, b+2304, b+464, b+448)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = L
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h1
	if L == 0 {
		goto t
	}
	if L != 7 {
		goto aF
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(i5) == 0 {
		goto t
	}
aF:
	Y = Fn10114(m, j, 1)
	a = m.M
	a7 = d + Y
	*(*uint8)(unsafe.Add(a, uint32(a7)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(a7)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(Y)
	ew = Fn10113(m, P+6308, Y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ew)
	if base.I32_wrap_i64(L) != 32 {
		goto aG
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = N
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	Fn8768(m, b+2304, b+368, b+352, b+336)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h7
aH:
	F = Fn10049(m, c1, 72)
	a = m.M
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ii
	Fn10109(m, F, a8, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(F)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = il
	Fn9301(m, b+2304, b+304, b+288)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = in
	f = r
	goto d
ae:
	d9 = Fn10019(m, a0, 72)
	a = m.M
	u = d9
	goto af
ai:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hD
	Fn10157(m, b+2320, b+656, 54560, 6308232)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hJ
	Fn9870(m, b+2304, b+640, b+624, b+608)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hL
	goto aj
aC:
	ep = Fn10019(m, a5, 72)
	a = m.M
	v = ep
	goto aD
aG:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h9
	Fn10157(m, b+2304, b+432, 54560, 6308304)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = id
	Fn9870(m, b+2304, b+416, b+400, b+384)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ig
	goto aH
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bI, b, bJ, bK, bL, f, e, d, bM, bN, bO, y, bP, bQ, bR, bS int32
	var z, bT, bU, bV, bW, A, bX, bY, bZ, b0, B, b1, b2, b3, b4, C int32
	var b5, b6, b7, b8, b9, ca, D, E, cb, cc, cd, ce, F, cf, G, H int32
	var cg, ch, ci, cj, I, ck, cl, cm, J, cn, co, cp, cq, cr, cs, ct int32
	var K, L, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, N, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var O, P, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx int32
	var c, dy, dz, Q, dA, dB, R, dC, dD, dE, dF, dG, S, dH, dI, T int64
	var U, dJ, dK, V, W, dL, dM, X, dN, dO, Y, Z, dP, dQ, aa, dR int64
	var dS, q, dT, ab, dU, dV, ac, dW, dX, ad, ae, dY, dZ, d0, d1, d2 int64
	var af, d3, d4, ag, d5, d6, ah, d7, d8, d9, ai, ea, eb, aj, ak, ec int64
	var ed, ee, i, al, am, ef, eg, eh, ei, ej, ek, el, an, em, en, ao int64
	var eo, ep, ap, eq, er, es, et, eu, ev, ew, ex, ey, ez, j, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, aq, ar, as, eJ, eK, eL, eM, eN, eO int64
	var at, eP, eQ, eR, au, av, eS, eT, k, eU, eV, eW, eX, aw, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, ax, ay, e9, fa, az, aA, fb int64
	var fc, fd, fe, ff, fg, fh, aB, aC, fi, fj, aD, aE, fk, fl, fm, fn int64
	var fo, fp, fq, aF, aG, aH, fr, fs, aI, aJ, ft, fu, fv, fw, fx, fy int64
	var fz, aK, aL, fA, fB, fC, fD, fE, fF, fG, r, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, aM, aN, fQ, fR, aO, aP, aQ, fS, fT, aR, aS, fU int64
	var fV, aT, aU, aV, fW, fX, aW, fY, fZ, aX, f0, f1, f2, f3, f4, aY int64
	var aZ, a0, f5, f6, f7, l, a1, a2, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, a3, a4, a5, gh, gi, gj, a6, a7, a8, gk, gl, gm, gn, a9, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, ba int64
	var gV, gW, gX, gY, s, bb, gZ, g0, g1, g2, g3, bc, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, bd, be, bf, hr, hs, ht, hu, bg, bh, hv, hw, hx, bi int64
	var bj, bk, hy, hz, hA, hB, g, hC, n, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, o, h3, h4, h5, h6, bl, bm, bn, h7, h8, h9, ia, t int64
	var bo, ib, ic, id, ie, h, ig, p, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, bp, bq int64
	var br, iD, iE, iF, iG, bs int64
	var iH, bt, bu, bv, bw, iI, iJ, iK, bx, by, bz, iL, iM, iN, iO, bA float64
	var iP, bB, bC, bD, iQ, bE, bF, bG, u, v, bH, w, x float64
	bI = m.G0
	b = bI - 5504
	m.G0 = b
	if 33030144 <= uint32(b+3440) {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bJ-(b+3440)) < 131073 {
		goto g
	}
	Fn8678(m, b+3440)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
g:
	c = 0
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
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dz
	Fn10157(m, b+3424, b+1808, 125304, 5754408)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	d = e + base.I32_trunc_sat_f64_u(iH)
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695317965212483584
c:
	m.G0 = b + 5504
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bE
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bh
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hx
	Fn10157(m, b+5488, b+704, 747848, 5754912)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	Fn2734(m, b+3280, l1, b+688)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(bk+-1) {
		goto I
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto i
	}
j:
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ie
	Fn10157(m, b+5488, b+528, 747848, 5755200)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = h
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ig
	if h == 0 {
		goto J
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if h != 7 {
		p = h
		x = w
		goto k
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		p = h
		x = w
		goto k
	}
J:
	p = 67
	x = float64(822240)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = p
	if p&4294967167 != 67 {
		goto K
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ii
L:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if in&4294967167 != 67 {
		goto M
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ip
N:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iv
	Fn10157(m, b+3344, b+480, 724936, 5755272)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ix
	Fn9896(m, b+3328, b+464)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if iy&4294967167 != 67 {
		goto O
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iA
l:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bq
	br = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695309925033705472
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4695310337350565888
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iG
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	Fn10143(m, l0, 7, b+2544)
	a = m.M
	goto c
m:
	bE = float64(822160)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bB
	a5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a5
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gj
	Fn10157(m, b+5488, b+1040, 747848, 5755416)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a6
	Fn2734(m, b+3232, l1, b+1024)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(a8+-1) {
		goto P
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto o
	}
p:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g3
	Fn10157(m, b+5488, b+864, 747848, 5755704)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bc
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = g4
	if bc&4294967167 != 67 {
		goto Q
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g6
R:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if hb&4294967167 != 67 {
		goto S
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hd
T:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hj
	Fn10157(m, b+3360, b+816, 725136, 5755776)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hl
	Fn9896(m, b+3344, b+800)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hm&4294967167 != 67 {
		goto U
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ho
V:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = be
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695310887106379776
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4695310337350565888
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hu
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	Fn10143(m, l0, 7, b+2288)
	a = m.M
	goto c
q:
	bB = float64(822272)
	goto n
d:
	a0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(O)
	P = e + O
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))))
	iP = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f7
	Fn10157(m, b+3360, b+368, 473728, 5754768)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l
	a1 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gb
	Fn9876(m, b+3344, b+352, b+336, b+320, b+304)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gc&4294967167 != 67 {
		goto W
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ge
X:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695308825522077696
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	Fn10143(m, l0, 3, b+2800)
	a = m.M
	goto c
Y:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fZ
	Fn10157(m, b+5488, b+1568, 747848, 5756784)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aX
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = f0
	if aX&4294967167 != 67 {
		goto Z
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f2
aa:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 4695317552895623168
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 0
	Fn10143(m, l0, 3, b+1824)
	a = m.M
	goto c
ab:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fX
	aW = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aV
	cU = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cU != 0 {
		goto Y
	}
	goto b
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 4695316247225565184
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	Fn10143(m, l0, 3, b+1872)
	a = m.M
	goto c
ac:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fV
	Fn9072(m, b+5488, b+1744)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto r
s:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695315834908704768
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
	Fn10143(m, l0, 3, b+1920)
	a = m.M
	goto c
ad:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fT
	Fn9072(m, b+5488, b+1616)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto s
t:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aP
	aQ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4695314872836030464
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4695315628750274560
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
ae:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fR
	Fn9072(m, b+5488, b+1488)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto t
af:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fa
	Fn10157(m, b+5488, b+1376, 444352, 5755992)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cC = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cC == 0 {
		goto ag
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fc
	Fn10157(m, b+3392, b+1344, 722640, 5756064)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fd&4294967167 != 67 {
		goto ah
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ff
ai:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4695311986618007552
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2192)
	a = m.M
	goto c
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695311230703763456
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2240)
	a = m.M
	goto c
aj:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e8
	Fn9072(m, b+5488, b+1392)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto u
e:
	bB = float64(822296)
	goto n
ak:
	if q == 0 {
		goto e
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e6
	cz = Fn10003(m, b+1056)
	a = m.M
	if cz != 0 {
		goto q
	}
	goto e
f:
	bE = float64(822184)
	goto h
al:
	if Y == 0 {
		goto f
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e4
	cy = Fn10003(m, b+720)
	a = m.M
	if cy != 0 {
		goto m
	}
	goto f
am:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eM
	Fn10157(m, b+3408, b+400, 473728, 5754624)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if cr != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	iK = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	cs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iK))))
	bx = base.F64_convert_i32_u(cs)
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bx
	bz = bx
ao:
	if base.F64_eq(bz, float64(1)) != 0 {
		goto v
	}
	goto d
w:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ew
	J = e + l1
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ex
	iJ = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = iJ
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	Fn10157(m, b+3344, b+64, 45304, 5754552)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eD
	Fn9870(m, b+3328, b+48, b+32, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if eE&4294967167 != 67 {
		goto ap
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eG
aq:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ar
	as = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4695307451132542976
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695308069607833600
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	Fn10143(m, l0, 5, b+2976)
	a = m.M
	goto c
ar:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	Fn9072(m, b+5488, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto w
C:
	if f != 195 {
		goto as
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = ci
at:
	if I != 105 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = an
	em = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = en
	ao = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = an
	ck = Fn10130(m, b+1792, b+1776)
	a = m.M
	if ck == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ep
	Fn10157(m, b+5488, b+1760, 747848, 5756712)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ap
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eq
	if ap&4294967167 != 67 {
		goto ac
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = es
	goto r
H:
	if f != 195 {
		goto au
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cd
av:
	if F != 117 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ai
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eb
	aj = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ai
	cf = Fn10130(m, b+1728, b+1712)
	a = m.M
	if cf == 0 {
		goto b
	}
	ak = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	G = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(G)
	H = e + G
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))))
	iI = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ee
	Fn10157(m, b+3360, b+1696, 212688, 5756640)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = i
	al = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = al
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ei
	Fn9876(m, b+3344, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if ej&4294967167 != 67 {
		goto ad
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = el
	goto s
G:
	if f != 195 {
		goto aw
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b9
ax:
	E = D & 65535
	if E == 105 {
		goto ab
	}
	if E != 110 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d4
	ag = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = af
	cb = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cb == 0 {
		goto b
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d6
	Fn10157(m, b+5488, b+1504, 748272, 5756568)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ah
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d7
	if ah&4294967167 != 67 {
		goto ae
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d9
	goto t
F:
	if f != 195 {
		goto ay
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b3
az:
	if C != 105 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ab
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dV
	ac = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ab
	b5 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b5 == 0 {
		goto b
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dX
	Fn10157(m, b+5488, b+1440, 444352, 5755848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ad
	b7 = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if b7 == 0 {
		goto af
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dZ
	Fn10157(m, b+3392, b+1408, 142880, 5755920)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if d0&4294967167 != 67 {
		goto aj
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d2
	goto u
B:
	if f != 195 {
		goto aA
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bZ
aB:
	if B != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Z
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dQ
	aa = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	b1 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b1 == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dS
	Fn10157(m, b+5488, b+1072, 723208, 5755344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = q
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dT
	if 1 < uint64(q+-1) {
		goto ak
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto e
	}
	goto q
A:
	if f != 195 {
		goto aC
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bV
aD:
	if A != 116 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = W
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dM
	X = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	bX = Fn10130(m, b+768, b+752)
	a = m.M
	if bX == 0 {
		goto b
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dO
	Fn10157(m, b+3408, b+736, 723208, 5754840)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(Y+-1) {
		goto al
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
	goto m
E:
	if f != 195 {
		goto aE
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = bR
aF:
	if z != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = S
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	T = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	bT = Fn10130(m, b+432, b+416)
	a = m.M
	if bT != 0 {
		goto am
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = U
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dK
	V = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	bU = Fn10130(m, b+160, b+144)
	a = m.M
	if bU == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695316590822948864
	goto c
D:
	if f != 195 {
		goto aG
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = bN
aH:
	if y != 105 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Q
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dB
	R = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	bP = Fn10130(m, b+128, b+112)
	a = m.M
	if bP == 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	Fn10157(m, b+3408, b+96, 232304, 5754480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if dE&4294967167 != 67 {
		goto ar
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dG
	goto w
aG:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = bO
	goto aH
aE:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = bS
	goto aF
aC:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bW
	goto aD
aA:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b0
	goto aB
ay:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b4
	goto az
aw:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = ca
	goto ax
au:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ce
	goto av
as:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cj
	goto at
ap:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	Fn9072(m, b+5488, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aq
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(K)
	L = e + K
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))))
	iL = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eR
	Fn10157(m, b+3328, b+272, 473728, 5754696)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eT
	Fn9878(m, b+3312, b+256, b+240)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	Fn9870(m, b+5488, b+224, b+208, b+192)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iM
	if aw&4294967167 != 67 {
		goto aI
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = eZ
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e2
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4695308344485740544
	Fn10143(m, l0, 3, b+2880)
	a = m.M
	goto c
aK:
	if base.I32_wrap_i64(at) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(by) != 1 {
		goto d
	}
	goto v
an:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eO
	Fn9872(m, b+3392, b+384)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if at != 1 {
		goto aK
	}
	bz = by
	goto ao
aI:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	Fn9072(m, b+2928, b+176)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aJ
ag:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fj
	Fn10157(m, b+5488, b+1312, 444352, 5756136)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	cG = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cG == 0 {
		goto aL
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fl
	Fn10157(m, b+3392, b+1280, 206696, 5756208)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fm&4294967167 != 67 {
		goto aM
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fo
aN:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aG
	aH = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695312742532251648
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4695313361007542272
	Fn10143(m, l0, 3, b+2144)
	a = m.M
	goto c
ah:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fh
	Fn9072(m, b+5488, b+1328)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ai
aL:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fs
	Fn10157(m, b+5488, b+1248, 444352, 5756280)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	cK = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cK == 0 {
		goto aO
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fu
	Fn10157(m, b+3392, b+1216, 137896, 5756352)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fv&4294967167 != 67 {
		goto aP
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fx
aQ:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4695313704604925952
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	Fn10143(m, l0, 3, b+2096)
	a = m.M
	goto c
aM:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fq
	Fn9072(m, b+5488, b+1264)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	N = e + l1
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(N)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fA
	iO = *(*float64)(unsafe.Add(a, uint32(N)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = iO
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fC
	Fn10157(m, b+3376, b+1184, 444352, 5756424)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fG
	Fn9878(m, b+5488, b+1168, b+1152)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if r == 0 {
		goto x
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if r != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto x
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bA
aS:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if fL&4294967167 != 67 {
		goto aT
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fN
aU:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4695314529238646784
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 0
	Fn10143(m, l0, 3, b+2048)
	a = m.M
	goto c
aP:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fz
	Fn9072(m, b+5488, b+1200)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aQ
x:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fI
	Fn10157(m, b+3344, b+1136, 444352, 5756496)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fK
	goto aS
aT:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fP
	Fn9072(m, b+5488, b+1120)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aU
Z:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f4
	Fn9072(m, b+5488, b+1552)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aa
W:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gg
	Fn9072(m, b+5488, b+288)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto X
o:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gn
	Fn10157(m, b+5488, b+992, 747848, 5755488)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a9
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gp
	if a9&4294967167 != 67 {
		goto aV
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gr
aW:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if gw&4294967167 != 67 {
		goto aX
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gy
aY:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gE
	Fn10157(m, b+3360, b+944, 725136, 5755560)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gG
	Fn9896(m, b+3344, b+928)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gH&4294967167 != 67 {
		goto aZ
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gJ
a0:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gP
	Fn10157(m, b+3312, b+896, 760424, 5755632)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if gQ&4294967167 != 67 {
		goto a1
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gS
a2:
	ba = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695310887106379776
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695310337350565888
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gY
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = s
	bb = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bb
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gZ
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bb
	Fn10143(m, l0, 9, b+2400)
	a = m.M
	goto c
P:
	if a8 == 0 {
		goto p
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gl
	c2 = Fn10003(m, b+1008)
	a = m.M
	if c2 == 0 {
		goto p
	}
	goto o
aV:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	Fn9072(m, b+5488, b+976)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aW
aX:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gA
	Fn9072(m, b+5488, b+960)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aY
aZ:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gL
	Fn9072(m, b+5488, b+912)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto a0
a1:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gU
	Fn9072(m, b+5488, b+880)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto a2
Q:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g8
	Fn9072(m, b+5488, b+848)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto R
S:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hf
	Fn9072(m, b+5488, b+832)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto T
U:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hq
	Fn9072(m, b+5488, b+784)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto V
i:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hB
	Fn10157(m, b+5488, b+656, 747848, 5754984)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = g
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hC
	if g == 0 {
		goto a3
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if g != 7 {
		n = g
		v = u
		goto y
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		n = g
		v = u
		goto y
	}
a3:
	n = 67
	v = float64(822240)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = n
	if n&4294967167 != 67 {
		goto a4
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hE
a5:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if hJ&4294967167 != 67 {
		goto a6
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hL
a7:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hR
	Fn10157(m, b+3344, b+608, 724936, 5755056)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hT
	Fn9896(m, b+3328, b+592)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if hU&4294967167 != 67 {
		goto a8
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hW
a9:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h2
	Fn10157(m, b+5488, b+560, 760424, 5755128)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if o == 0 {
		goto ba
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if o != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto z
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4695297899125276672
bb:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h4
bc:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bm
	bn = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695309925033705472
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695310337350565888
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ia
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bo = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bo
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 0
	Fn10143(m, l0, 9, b+2656)
	a = m.M
	goto c
I:
	if bk == 0 {
		goto j
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hz
	dj = Fn10003(m, b+672)
	a = m.M
	if dj == 0 {
		goto j
	}
	goto i
a4:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hG
	Fn9072(m, b+5488, b+640)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a5
a6:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hN
	Fn9072(m, b+5488, b+624)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a7
a8:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hY
	Fn9072(m, b+5488, b+576)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a9
bd:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h6
	Fn9072(m, b+2928, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto bc
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
	if o&4294967167 != 67 {
		goto bd
	}
	goto bb
K:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ik
	Fn9072(m, b+5488, b+512)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto L
M:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ir
	Fn9072(m, b+5488, b+496)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto N
O:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iC
	Fn9072(m, b+5488, b+448)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dh, b, di, dj, ak, c, f, dk, g, G, dl, al, am, an, dm, dn int32
	var ao, h, do, i, H, dp, ap, aq, ar, dq, dr, ds, dt, du, dv, dw int32
	var as, j, dx, k, I, dy, at, au, av, dz, aw, l, dA, n, J, dB int32
	var ax, ay, az, dC, dD, dE, dF, dG, dH, aA, o, dI, p, K, dJ, aB int32
	var aC, aD, dK, dL, dM, dN, aE, q, dO, r, L, dP, aF, aG, aH, dQ int32
	var dR, dS, dT, aI, s, dU, t, N, dV, aJ, aK, aL, dW, dX, dY, dZ int32
	var d0, d1, aM, u, d2, v, O, d3, aN, aO, aP, d4, d5, d6, aQ, w int32
	var d7, x, P, d8, aR, aS, aT, d9, ea, eb, aU, y, ec, z, Q, ed int32
	var aV, aW, aX, ee, ef, eg, eh, ei, ej, ek, aY, el, aZ, em, en, eo int32
	var ep, a0, eq, a1, e, a2, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, a3, A, eE, B, R, eF, a4, a5, a6, eG, a7, C, eH int32
	var D, S, eI, a8, a9, ba, eJ, eK, eL, eM, eN, eO, eP, bb, E, eQ int32
	var F, T, eR, bc, bd, be, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn int32
	var d, fo, fp, fq, fr, bf, bg, bh, bi, fs, ft, fu, fv, fw, fx, fy int64
	var fz, bj, bk, bl, bm, fA, fB, bn, fC, fD, bo, bp, fE, fF, bq, fG int64
	var fH, br, bs, fI, fJ, bt, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var bu, bv, fU, fV, fW, fX, bw, bx, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, by, bz, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, bA, bB, gr, gs, bC, bD, gt, gu, gv, gw int64
	var gx, gy, gz, gA, U, V, bE, bF, gB, gC, gD, gE, bG, bH, gF, gG int64
	var bI, gH, gI, gJ, gK, gL, gM, bJ, bK, gN, gO, bL, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, W, X, bM, bN, gX, gY, bO, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, Y, Z, bP, bQ, g7, g8, bR, g9, ha, bS, hb, hc, hd int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, bT, bU, bV, hn, ho, hp, hq int64
	var hr, hs, ht, bW, hu, bX, hv, hw, bY, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, hL, bZ, b0, hM, hN, b1, hO, hP, b2 int64
	var b3, hQ, hR, b4, hS, hT, b5, b6, hU, hV, b7, hW, hX, hY, hZ, h0 int64
	var h1, b8, b9, ca, cb, h2, h3, cc, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, cd, ce, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, cf, cg, ix, iy, iz, iA, iB, iC, iD, iE int64
	var aa, ab, ch, ci, iF, iG, iH, iI, cj, ck, iJ, iK, cl, iL, iM, cm int64
	var cn, iN, iO, co, iP, iQ, iR, iS, iT, iU, ac, ad, cp, cq, iV, iW int64
	var cr, iX, iY, iZ, i0, i1, i2, ae, af, cs, ct, i3, i4, cu, i5, i6 int64
	var i7, i8, i9, ja, ag, ah, cv, cw, jb, jc, cx, jd, je, jf, jg, jh int64
	var ji, ai, aj, cy, cz, jj, jk, jl, jm, jn, cA, jo, jp, jq, cB, cC int64
	var jr, js, jt, ju, cD, cE, jv, jw, jx, jy, jz, jA, cF, cG, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, cH, cI, jL, jM, jN, jO, jP, jQ int64
	var jR, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, cJ, cK, cL, cM, cN, cO, j3, j4, j5, j6, j7, j8 float64
	var j9, ka, kb, kc, cP, cQ, kd, ke, cR, cS, kf, kg, cT, cU, kh, ki float64
	var cV, cW, cX, cY, kj, kk, kl, km, kn, cZ, c0, c1, c2, c3, c4, c5 float64
	var c6, ko, kp, kq, kr, ks, kt, c7, c8, c9, da, db, dc, dd, de, df float64
	var dg float64
	dh = m.G0
	b = dh - 5392
	m.G0 = b
	if 33030144 <= uint32(b+3344) {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(di-(b+3344)) < 131073 {
		goto w
	}
	Fn8678(m, b+3344)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
w:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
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
	ak = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	jZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fo == 7 {
		goto M
	}
	f = ak
N:
	if f == 0 {
		g = ak
		goto O
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = dk
O:
	if g == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(G)>>16) != g {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	al = c + dl
	am = G & 65535
	an = am << 3
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fp
	j0 = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = j0
P:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bg
	bh = 4635470653959438336
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bf
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fs
	Fn9870(m, b+3328, b+2352, b+2336, b+2320)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fv
	ao = 0
	j1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto Q
	}
	h = ao
R:
	if h == 0 {
		i = ao
		goto S
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = do
S:
	if i == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(H)>>16) != i {
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ap = c + dp
	aq = H & 65535
	ar = aq << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fx
	j2 = *(*float64)(unsafe.Add(a, uint32(ap+ar+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j2
T:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bl
	bm = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bj
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fA
	Fn9870(m, b+3056, b+2288, b+2272, b+2256)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(bn+-1) {
		goto U
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto z
	}
A:
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bG
	bH = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bH
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	Fn9906(m, b+2928, b+1744, b+1728)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(bI+-1) {
		goto V
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto g
	}
d:
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = he
	Fn10155(m, b+3296, b+1456, 245536, 3130224, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hg
	Fn10157(m, b+3280, b+1440, 3152, 3130296)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hm
	Fn10155(m, b+3072, b+1424, 245448, 3130368, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bT
	aY = c + l1
	el = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c + el
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+944)))
	kj = *(*float64)(unsafe.Add(a, uint32(aZ)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bV
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hn
	Fn10157(m, b+3200, b+1408, 276272, 3130440)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hr
	Fn10155(m, b+3152, b+1392, 245536, 3130512, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ht
	Fn10157(m, b+3136, b+1376, 262944, 3130584)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = c + ep
	kk = *(*float64)(unsafe.Add(a, uint32(a0)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = kk
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bW
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hu
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bX
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hv
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	Fn9878(m, b+3072, b+1360, b+1344)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	km = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	a1 = 2
	Fn9120(m, b+3104, a1)
	a = m.M
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	e = c + base.I32_trunc_sat_f64_u(kn)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(hw)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = km
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = kl
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if a2 != 0 {
		goto W
	}
	er = Fn10115(m, 277672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(er)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bY
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hz
	Fn9394(m, b+3072, b+1328, 2215680, b+1312)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
X:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hC
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hJ
	Fn9933(m, b+2800, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hL
	Fn10015(m, b+1216)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
M:
	f = base.I32_trunc_sat_f64_u(jZ)
	goto N
x:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fr
	Fn9162(m, b+3328, b+2368, 268080, 3129288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto P
Q:
	h = base.I32_trunc_sat_f64_u(j1)
	goto R
y:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fz
	Fn9162(m, b+3072, b+2304, 264544, 3129360)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto T
h:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jS
	Fn10155(m, b+3328, b+48, 227976, 3131664, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jW
	Fn9881(m, b+2384, b+32, b+16)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b))) = jY
	Fn10015(m, b)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 5392
	return
z:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bo
	bp = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bp
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bo
	Fn9906(m, b+3024, b+2224, b+2208)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(bq+-1) {
		goto Z
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		goto i
	}
j:
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fP
	as = 0
	j3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto aa
	}
	j = as
ab:
	if j == 0 {
		k = as
		goto ac
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dx
ac:
	if k == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(I)>>16) != k {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	at = c + dy
	au = I & 65535
	av = au << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fR
	j4 = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j4
ad:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bu
	aw = 0
	j5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fU == 7 {
		goto ae
	}
	l = aw
af:
	if l == 0 {
		n = aw
		goto ag
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dA
ag:
	if n == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(J)>>16) != n {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ax = c + dB
	ay = J & 65535
	az = ay << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fV
	j6 = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j6
ah:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bw
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fZ
	Fn9881(m, b+3216, b+2096, b+2080)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f2
	Fn9870(m, b+3200, b+2064, b+2048, b+2032)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if dF == 0 {
		goto ai
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f9
	Fn9166(m, b+3184, b+2016, 146776, b+2000, 3129576, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dS == 0 {
		goto ak
	}
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bC
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bD
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bC
	Fn9166(m, b+3296, b+1856, 6328, b+1840, 3129864, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gw
	aI = 0
	kb = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gx == 7 {
		goto al
	}
	s = aI
am:
	if s == 0 {
		t = aI
		goto an
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dU
an:
	if t == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[28])))
	if int32(uint32(N)>>16) != t {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aJ = c + dV
	aK = N & 65535
	aL = aK << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gy
	kc = *(*float64)(unsafe.Add(a, uint32(aJ+aL+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kc
ao:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	bE = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = V
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bF
	Fn9876(m, l0, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto e
U:
	if bn == 0 {
		goto A
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fD
	ds = Fn10003(m, b+2240)
	a = m.M
	if ds == 0 {
		goto A
	}
	goto z
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gb
	aA = 0
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gc == 7 {
		goto aq
	}
	o = aA
ar:
	if o == 0 {
		p = aA
		goto as
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dI
as:
	if p == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[29])))
	if int32(uint32(K)>>16) != p {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aB = c + dJ
	aC = K & 65535
	aD = aC << 3
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gd
	j8 = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = j8
at:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = by
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gh
	Fn9881(m, b+3264, b+1968, b+1952)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if dM == 0 {
		goto ap
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gl
	Fn9166(m, b+3248, b+1936, 146776, b+1920, 3129720, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aE = 0
	j9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gm == 7 {
		goto au
	}
	q = aE
av:
	if q == 0 {
		r = aE
		goto aw
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dO
aw:
	if r == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[30])))
	if int32(uint32(L)>>16) != r {
		goto F
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aF = c + dP
	aG = L & 65535
	aH = aG << 3
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gn
	ka = *(*float64)(unsafe.Add(a, uint32(aF+aH+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ka
ax:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bA
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gs
	Fn9881(m, b+3072, b+1888, b+1872)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aj
i:
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = br
	bs = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bs
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = br
	Fn9906(m, b+2992, b+2176, b+2160)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(bt+-1) {
		goto ay
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto j
	}
	goto k
Z:
	if bq == 0 {
		goto i
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fH
	du = Fn10003(m, b+2192)
	a = m.M
	if du != 0 {
		goto j
	}
	goto i
ay:
	if bt == 0 {
		goto k
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fL
	dw = Fn10003(m, b+2144)
	a = m.M
	if dw == 0 {
		goto k
	}
	goto j
aa:
	j = base.I32_trunc_sat_f64_u(j3)
	goto ab
B:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fT
	Fn9162(m, b+3072, b+2128, 277328, 3129432)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto ad
ae:
	l = base.I32_trunc_sat_f64_u(j5)
	goto af
C:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fX
	Fn9162(m, b+3072, b+2112, 244960, 3129504)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ah
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	o = base.I32_trunc_sat_f64_u(j7)
	goto ar
E:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gf
	Fn9162(m, b+3072, b+1984, 277048, 3129648)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto at
au:
	q = base.I32_trunc_sat_f64_u(j9)
	goto av
F:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gq
	Fn9162(m, b+3072, b+1904, 268064, 3129792)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ax
al:
	s = base.I32_trunc_sat_f64_u(kb)
	goto am
D:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gA
	Fn9162(m, b+3072, b+1824, 245008, 3129936)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto ao
f:
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bZ
	b0 = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b0
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bZ
	Fn9906(m, b+2784, b+1200, b+1184)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(b1+-1) {
		goto az
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		goto l
	}
c:
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = h9
	a3 = 0
	ko = *(*float64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ia == 7 {
		goto aA
	}
	A = a3
aB:
	if A == 0 {
		B = a3
		goto aC
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eE
aC:
	if B == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[31])))
	if int32(uint32(R)>>16) != B {
		goto G
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a4 = c + eF
	a5 = R & 65535
	a6 = a5 << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ib
	kp = *(*float64)(unsafe.Add(a, uint32(a4+a6+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kp
aD:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ig
	a7 = 0
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ih == 7 {
		goto aE
	}
	C = a7
aF:
	if C == 0 {
		D = a7
		goto aG
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eH
aG:
	if D == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[32])))
	if int32(uint32(S)>>16) != D {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a8 = c + eI
	a9 = S & 65535
	ba = a9 << 3
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ii
	kr = *(*float64)(unsafe.Add(a, uint32(a8+ba+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kr
aH:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cd
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = im
	Fn9881(m, b+3216, b+944, b+928)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ip
	Fn9870(m, b+3200, b+912, b+896, b+880)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if eM == 0 {
		goto aI
	}
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iw
	Fn9166(m, b+3184, b+864, 146776, b+848, 3130872, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eO == 0 {
		goto aJ
	}
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cf
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cg
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cf
	Fn9166(m, b+3296, b+832, 6328, b+816, 3130944, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iA
	bb = 0
	ks = *(*float64)(unsafe.Add(a, uint32(l2)))
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iB == 7 {
		goto aK
	}
	E = bb
aL:
	if E == 0 {
		F = bb
		goto aM
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eQ
aM:
	if F == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[33])))
	if int32(uint32(T)>>16) != F {
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bc = c + eR
	bd = T & 65535
	be = bd << 3
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iC
	kt = *(*float64)(unsafe.Add(a, uint32(bc+be+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kt
aN:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ab
	ch = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ci
	Fn9876(m, l0, b+784, b+768, b+752, b+736)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto e
g:
	aM = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gJ == 7 {
		goto aO
	}
	u = aM
aP:
	if u == 0 {
		v = aM
		goto aQ
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = d2
aQ:
	if v == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[34])))
	if int32(uint32(O)>>16) != v {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aN = c + d3
	aO = O & 65535
	aP = aO << 3
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gK
	ke = *(*float64)(unsafe.Add(a, uint32(aN+aP+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ke
aR:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bJ
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gO
	Fn9881(m, b+2896, b+1680, b+1664)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(bL+-1) {
		goto aS
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) != 1 {
		goto m
	}
	goto d
V:
	if bI == 0 {
		goto g
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gI
	d1 = Fn10003(m, b+1712)
	a = m.M
	if d1 != 0 {
		goto d
	}
	goto g
aO:
	u = base.I32_trunc_sat_f64_u(kd)
	goto aP
J:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gM
	Fn9162(m, b+3072, b+1696, 217632, 3130008)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aR
m:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gS
	aQ = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gT == 7 {
		goto aT
	}
	w = aQ
aU:
	if w == 0 {
		x = aQ
		goto aV
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = d7
aV:
	if x == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[35])))
	if int32(uint32(P)>>16) != x {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aR = c + d8
	aS = P & 65535
	aT = aS << 3
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gU
	kg = *(*float64)(unsafe.Add(a, uint32(aR+aT+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = kg
aW:
	W = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = W
	bM = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bM
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = W
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gX
	Fn9870(m, b+2880, b+1616, b+1600, b+1584)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(bO+-1) {
		goto aX
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		goto n
	}
o:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bS+-1) {
		goto aY
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l4)))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto f
	}
	goto d
aS:
	if bL == 0 {
		goto m
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gQ
	d6 = Fn10003(m, b+1648)
	a = m.M
	if d6 != 0 {
		goto d
	}
	goto m
aT:
	w = base.I32_trunc_sat_f64_u(kf)
	goto aU
K:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gW
	Fn9162(m, b+3072, b+1632, 267832, 3130080)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto aW
n:
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = g2
	aU = 0
	kh = *(*float64)(unsafe.Add(a, uint32(l2)))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g3 == 7 {
		goto aZ
	}
	y = aU
a0:
	if y == 0 {
		z = aU
		goto a1
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ec
a1:
	if z == 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[36])))
	if int32(uint32(Q)>>16) != z {
		goto L
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aV = c + ed
	aW = Q & 65535
	aX = aW << 3
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g4
	ki = *(*float64)(unsafe.Add(a, uint32(aV+aX+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ki
a2:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Y
	bP = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Y
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g7
	Fn9870(m, b+2848, b+1536, b+1520, b+1504)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(bR+-1) {
		goto a3
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto o
	}
	goto f
aX:
	if bO == 0 {
		goto n
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g0
	eb = Fn10003(m, b+1568)
	a = m.M
	if eb != 0 {
		goto o
	}
	goto n
aZ:
	y = base.I32_trunc_sat_f64_u(kh)
	goto a0
L:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g6
	Fn9162(m, b+3072, b+1552, 267832, 3130152)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto a2
a3:
	if bR == 0 {
		goto f
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ha
	eg = Fn10003(m, b+1488)
	a = m.M
	if eg == 0 {
		goto f
	}
	goto o
aY:
	if bS == 0 {
		goto d
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hc
	eh = Fn10003(m, b+1472)
	a = m.M
	if eh != 0 {
		goto f
	}
	goto d
W:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a2)
	goto X
p:
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cj
	ck = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ck
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cj
	Fn9906(m, b+2624, b+720, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(cl+-1) {
		goto a4
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		goto q
	}
b:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ji
	Fn10155(m, b+3072, b+384, 245520, 3131304, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ai
	cy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cy
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	Fn9876(m, b+3072, b+368, b+352, b+336, b+320)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jn
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jo
	Fn10157(m, b+3296, b+304, 97528, 3131376)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jq
	fc = Fn10129(m, b+288, 99912, 22)
	a = m.M
	if fc == 0 {
		goto a5
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fd == 0 {
		goto Y
	}
	cB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cB
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cC
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jr
	Fn9166(m, b+3072, b+272, 6328, b+256, 3131448, 1)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ju
	cD = 4684279899261763584
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cE
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	Fn8736(m, b+3072, b+240, b+224)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jA
	Fn10155(m, b+3264, b+208, 244464, 3131520, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cF
	cG = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cG
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto e
l:
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b2
	b3 = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b3
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b2
	Fn9906(m, b+2752, b+1152, b+1136)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(b4+-1) {
		goto a6
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) != 1 {
		goto r
	}
	goto c
az:
	if b1 == 0 {
		goto l
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hP
	ew = Fn10003(m, b+1168)
	a = m.M
	if ew != 0 {
		goto c
	}
	goto l
r:
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b5
	b6 = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b6
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b5
	Fn9906(m, b+2720, b+1104, b+1088)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(b7+-1) {
		goto a7
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto s
	}
	goto c
a6:
	if b4 == 0 {
		goto r
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hT
	ey = Fn10003(m, b+1120)
	a = m.M
	if ey != 0 {
		goto c
	}
	goto r
s:
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h1
	Fn10155(m, b+3280, b+1056, 267832, 3130656, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b8 = 4638848353679966208
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cb
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h2
	Fn9870(m, b+2688, b+1040, b+1024, b+1008)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(cc+-1) {
		goto a8
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto c
	}
	goto p
a7:
	if b7 == 0 {
		goto s
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hX
	eA = Fn10003(m, b+1072)
	a = m.M
	if eA != 0 {
		goto c
	}
	goto s
a8:
	if cc == 0 {
		goto p
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h5
	eD = Fn10003(m, b+992)
	a = m.M
	if eD == 0 {
		goto p
	}
	goto c
aA:
	A = base.I32_trunc_sat_f64_u(ko)
	goto aB
G:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = id
	Fn9162(m, b+3072, b+976, 277328, 3130728)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aD
aE:
	C = base.I32_trunc_sat_f64_u(kq)
	goto aF
H:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ik
	Fn9162(m, b+3072, b+960, 244960, 3130800)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aH
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	E = base.I32_trunc_sat_f64_u(ks)
	goto aL
I:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iE
	Fn9162(m, b+3072, b+800, 245008, 3131016)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aN
q:
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cm
	cn = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cn
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn9906(m, b+2592, b+672, b+656)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(co+-1) {
		goto a9
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto t
	}
	goto b
a4:
	if cl == 0 {
		goto q
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iM
	eX = Fn10003(m, b+688)
	a = m.M
	if eX != 0 {
		goto b
	}
	goto q
t:
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iU
	Fn10155(m, b+3072, b+624, 267832, 3131088, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ad
	cp = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iV
	Fn9870(m, b+2560, b+608, b+592, b+576)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(cr+-1) {
		goto ba
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto u
	}
	goto b
a9:
	if co == 0 {
		goto t
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iQ
	eZ = Fn10003(m, b+640)
	a = m.M
	if eZ != 0 {
		goto b
	}
	goto t
u:
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i2
	Fn10155(m, b+3072, b+544, 267832, 3131160, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = af
	cs = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i3
	Fn9870(m, b+2528, b+528, b+512, b+496)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(cu+-1) {
		goto bb
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto v
	}
	goto b
ba:
	if cr == 0 {
		goto u
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iY
	e2 = Fn10003(m, b+560)
	a = m.M
	if e2 != 0 {
		goto b
	}
	goto u
v:
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ja
	Fn10155(m, b+3072, b+464, 267832, 3131232, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ah
	cv = 4638848353679966208
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jb
	Fn9870(m, b+2496, b+448, b+432, b+416)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(cx+-1) {
		goto bc
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto b
	}
	goto h
bb:
	if cu == 0 {
		goto v
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	e5 = Fn10003(m, b+480)
	a = m.M
	if e5 != 0 {
		goto b
	}
	goto v
bc:
	if cx == 0 {
		goto h
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = je
	e8 = Fn10003(m, b+400)
	a = m.M
	if e8 == 0 {
		goto h
	}
	goto b
a5:
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jK
	Fn10155(m, b+3264, b+128, 244464, 3131592, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cH
	cI = 4681623204291149824
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cI
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b6, b, b7, b8, b9, ca, F, cb, P, cc, cd, ce, cf, Q, cg, ch int32
	var o, R, ci, cj, ck, S, f, cl, cm, T, cn, co, cp, cq, cr, cs int32
	var ct, G, j, cu, U, cv, cw, cx, cy, V, w, cz, W, cA, cB, cC int32
	var cD, cE, cF, cG, cH, p, X, cI, cJ, cK, Y, g, cL, cM, Z, cN int32
	var cO, cP, cQ, cR, cS, cT, H, k, cU, aa, cV, cW, cX, cY, ab, x int32
	var cZ, ac, c0, c1, c2, c3, c4, c5, I, c6, q, ad, c7, c8, c9, ae int32
	var h, da, db, af, dc, dd, de, df, dg, dh, J, l, di, ag, dj, dk int32
	var dl, dm, ah, u, dn, ai, do, dp, aj, d, ak, al, dq, am, K, dr int32
	var e, an, ds, dt, ao, du, L, dv, dw, dx, ap, aq, dy, dz, dA, y int32
	var z, dB, dC, dD, dE, dF, dG, ar, r, as, dH, dI, dJ, dK, dL, at int32
	var n, au, av, dM, dN, dO, dP, dQ, dR, dS, B, C, aw, dT, ax, ay int32
	var v, az, dU, dV, i int32
	var c, dW, dX, dY, dZ, N, d0, d1, d2, d3, d4, O, aA, D, aB, d5 int64
	var d6, aC, d7, d8, aD, aE, d9, ea, eb, ec, ed, ee, aF, aG, ef, eg int64
	var aH, eh, ei, ej, ek, aI, el, em, en, eo, aJ, aK, aL, ep, eq, er int64
	var es, et, eu, ev, ew, aM, aN, aO, ex, ey, ez, eA, eB, aP, aQ, eC int64
	var eD, eE, aR, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, aS, aT, aU, e1, e2, aV, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var aW, aX, fk, fl, fm, fn, fo, aY, aZ, A, a0, fp, fq, a1, a2, fr int64
	var fs, ft, fu, fv, fw, a3, a4, a5, fx, fy, fz, fA, fB, fC, fD, fE int64
	var a6, a7, a8, fF, fG, fH, fI, fJ, fK, a9, ba, bb, bc, fL, bd, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, be, bf, bg, ga, gb, bh, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, bi, bj int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, bk, bl, bm, bn, gD, gE, E int64
	var gF, gG, gH, gI, bo, bp, bq, gJ, gK, gL, gM, gN, gO, gP, gQ, br int64
	var bs, bt, gR, gS, gT, gU, gV, bu, gW, gX, gY, bv, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var bw, bx, by, hj, hk, bz, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, bA, hF, hG, hH, bB, bC int64
	var bD, hI, hJ, bE, bF, s, hK, hL, t, bG, bH, hM, hN, hO, hP, hQ int64
	var bI, bJ, hR, bK, hS, hT, hU, bL, bM, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, bN, h7, h8, h9, ia, bO, bP, bQ, ib, ic, bR int64
	var bS, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, bT, iw, ix, iy, iz, iA, iB, iC, iD, iE, bU, bV, iF int64
	var iG, iH, iI, bW, bX, bY, bZ, iJ, iK, iL, iM, iN, iO, iP, iQ, b0 int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, b1 int64
	var i6, i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, b2, jm, jn, jo, jp float64
	var jq, jr, js, jt, b3, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE float64
	var b4, b5, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO float64
	_ = cE
	b6 = m.G0
	b = b6 - 5184
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b7-(b+3136)) < 131073 {
		goto k
	}
	Fn8678(m, b+3136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dX
	Fn10157(m, b+3120, b+1984, 3152, 4734384)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dZ
	Fn10157(m, b+3104, b+1968, 459608, 4734456)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = N
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	F = base.I32_wrap_i64(d0)
	if uint32(F+-80) < 12 {
		D = N
		goto d
	}
	if F == 72 {
		D = 0
		goto d
	}
	if F == 195 {
		D = 0
		goto d
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d2
	Fn9115(m, b+3088, b+1952)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d4
	Fn10116(m, b+1936)
	a = m.M
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	P = base.I32_trunc_sat_f64_u(jb)
	O = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	aA = O & 4294967295
	if aA != 0 {
		goto l
	}
	if P != 0 {
		goto l
	}
	D = O
d:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aB
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d6
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aB
	Fn9878(m, b+3056, b+1888, b+1872)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d8
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aE
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ea
	Fn9878(m, b+2704, b+1856, b+1840)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ec
	aH = D
	Q = 0
r:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ei
	if aH != 0 {
		goto s
	}
	if Q == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ek
	Fn9116(m, b+2704, b+1824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
t:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if aI == 0 {
		goto u
	}
	if aI != 7 {
		goto m
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(jc) != 0 {
		goto m
	}
u:
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eo
	Fn10157(m, b+2704, b+352, 593312, 4734528)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aK
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	R = o + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1104)))
	jd = *(*float64)(unsafe.Add(a, uint32(R)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ep
	Fn10157(m, b+3008, b+336, 465008, 4734600)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if es&4294967167 != 67 {
		goto v
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eu
w:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4693673989170528256
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	Fn10143(m, b+2960, 3, b+2624)
	a = m.M
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ex&4294967167 != 67 {
		goto x
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ez
y:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aQ
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eC
	je = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4693673989170528256
	Fn10143(m, b+2944, 3, b+2576)
	a = m.M
	S = 4
	Fn9120(m, b+2928, S)
	a = m.M
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	f = o + base.I32_trunc_sat_f64_u(jf)
	cl = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693662787895820288
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = jg
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(eD)
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = jh
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(eE)
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if T != 0 {
		goto z
	}
	cn = Fn10115(m, 631816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(cn)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eH
	Fn9394(m, b+2704, b+288, 2383368, b+272)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
A:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eN
	Fn9870(m, b+2912, b+256, b+240, b+224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eP
	Fn10157(m, b+2896, b+208, 593496, 4734672)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	Fn10157(m, b+2864, b+192, 3152, 4734744)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	Fn10157(m, b+2848, b+176, 128032, 4734816)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eW&4294967167 != 67 {
		goto B
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eY
C:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4693673989170528256
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
	G = 3
	Fn10143(m, b+2800, G, b+2512)
	a = m.M
	Fn9120(m, b+2784, G)
	a = m.M
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	j = o + base.I32_trunc_sat_f64_u(ji)
	cu = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = jj
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(e1)
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = jk
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(e2)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(G)
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if U != 0 {
		goto D
	}
	cv = Fn10115(m, 631864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(cv)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e5
	Fn9394(m, b+2704, b+144, 2383440, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
E:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	Fn9870(m, b+2768, b+112, b+96, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fh
	Fn9870(m, b+2704, b+64, b+48, b+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	V = 2
	Fn9120(m, b+2704, V)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fj
	jl = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	w = o + base.I32_trunc_sat_f64_u(jl)
	cz = 1799
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(cz)
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aW
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if W != 0 {
		goto F
	}
	cA = Fn10115(m, 631936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(cA)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = fm
	Fn9394(m, b+2704, b+16, 2383512, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	i = b + 3120
b:
	i9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	m.G0 = b + 5184
	return
a:
	return
l:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	Fn9207(m, b+2704, b+1920)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aF
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eg
	Fn9207(m, b+3024, b+1904)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aH = O
	Q = base.B2i32(aA == 0) | base.B2i32(P != 0)
	goto r
m:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fo
	Fn10157(m, b+2704, b+1808, 139696, 4734888)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aY
	cD = Fn10129(m, b+1792, 596568, 6)
	a = m.M
	if cD != 0 {
		goto G
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	A = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	cE = base.B2i32(A == 0)
	if A == 0 {
		goto H
	}
	if A != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(b2) != 0 {
		goto n
	}
H:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a0
I:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fs
	cG = Fn10129(m, b+1760, 596568, 6)
	a = m.M
	if cG == 0 {
		goto J
	}
G:
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fw
	Fn10157(m, b+2704, b+1744, 593312, 4735032)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a4
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	X = p + l1
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1104)))
	jm = *(*float64)(unsafe.Add(a, uint32(X)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a5
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fx
	Fn10157(m, b+2992, b+1728, 465008, 4735104)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fA&4294967167 != 67 {
		goto K
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fC
L:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4693675775876923392
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	Fn10143(m, b+2704, 3, b+2432)
	a = m.M
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fG&4294967167 != 67 {
		goto M
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fI
N:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4693675775876923392
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bc
	Fn10143(m, b+2928, 3, b+2384)
	a = m.M
	Y = 4
	Fn9120(m, b+2912, Y)
	a = m.M
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	g = p + base.I32_trunc_sat_f64_u(jo)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = jn
	cL = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cL)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693662787895820288
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fF)
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = jp
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fL)
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bc
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	if Z != 0 {
		goto O
	}
	cN = Fn10115(m, 632008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(cN)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bd
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fO
	Fn9394(m, b+2704, b+1680, 2383584, b+1664)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
P:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fU
	Fn9870(m, b+2896, b+1648, b+1632, b+1616)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fW
	Fn10157(m, b+2880, b+1600, 593496, 4735176)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f0
	Fn10157(m, b+2848, b+1584, 3152, 4735248)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f2
	Fn10157(m, b+2832, b+1568, 128032, 4735320)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f5&4294967167 != 67 {
		goto Q
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = f7
R:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4693675775876923392
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 0
	H = 3
	Fn10143(m, b+2784, H, b+2320)
	a = m.M
	Fn9120(m, b+2768, H)
	a = m.M
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	k = p + base.I32_trunc_sat_f64_u(jq)
	cU = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = jr
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ga)
	js = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = js
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(gb)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	if aa != 0 {
		goto S
	}
	cV = Fn10115(m, 632056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(cV)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bh
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ge
	Fn9394(m, b+2704, b+1536, 2383656, b+1520)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
T:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gk
	Fn9870(m, b+2752, b+1504, b+1488, b+1472)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gr
	Fn9870(m, b+2704, b+1456, b+1440, b+1424)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ab = 2
	Fn9120(m, b+2704, ab)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gt
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	x = p + base.I32_trunc_sat_f64_u(jt)
	cZ = 1799
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cZ)
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bi
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if ac != 0 {
		goto U
	}
	c0 = Fn10115(m, 632096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(c0)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gw
	Fn9394(m, b+2704, b+1408, 2383728, b+1392)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	i = b + 3104
	goto b
v:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ew
	Fn9072(m, b+2704, b+320)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto w
x:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	Fn9072(m, b+2704, b+304)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto A
B:
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e0
	Fn9072(m, b+2704, b+160)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(U)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(W)
	i = b + 3120
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 0
	if A == 0 {
		goto c
	}
	if A != 7 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto c
	}
V:
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gy
	Fn10157(m, b+2704, b+1376, 631656, 4735392)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gC
	Fn10157(m, b+2704, b+1360, 183536, 4735464)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bk
	Fn10157(m, b+2704, b+1344, 111736, 4735536)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bn
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bm
	Fn9900(m, b+2704, b+1328, b+1312)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if E == 0 {
		goto W
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	I = base.I32_trunc_sat_f64_u(b3)
	if E != 7 {
		goto o
	}
	if I != 0 {
		goto o
	}
W:
	gF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gI
	Fn10157(m, b+2704, b+736, 593312, 4735608)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bp
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = q + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+1104)))
	ju = *(*float64)(unsafe.Add(a, uint32(ad)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gJ
	Fn10157(m, b+3008, b+720, 465008, 4735680)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gM&4294967167 != 67 {
		goto X
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gO
Y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4693677150266458112
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4693677493863841792
	Fn10143(m, b+2960, 3, b+2240)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gR&4294967167 != 67 {
		goto Z
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gT
aa:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4693677493863841792
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gW
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4693677150266458112
	Fn10143(m, b+2944, 3, b+2192)
	a = m.M
	ae = 4
	Fn9120(m, b+2928, ae)
	a = m.M
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	h = q + base.I32_trunc_sat_f64_u(jw)
	da = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(da)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693662787895820288
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = jx
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(gX)
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = jy
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(gY)
	db = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	if af != 0 {
		goto ab
	}
	dc = Fn10115(m, 632200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(dc)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g1
	Fn9394(m, b+2704, b+672, 2383800, b+656)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
ac:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g7
	Fn9870(m, b+2912, b+640, b+624, b+608)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g9
	Fn10157(m, b+2896, b+592, 593496, 4735752)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hb
	Fn10157(m, b+2864, b+576, 128032, 4735824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if he&4294967167 != 67 {
		goto ad
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hg
ae:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4693677150266458112
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4693677493863841792
	J = 3
	Fn10143(m, b+2816, J, b+2128)
	a = m.M
	Fn9120(m, b+2800, J)
	a = m.M
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	l = q + base.I32_trunc_sat_f64_u(jz)
	di = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = jA
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hj)
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = jB
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(hk)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(J)
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	if ag != 0 {
		goto af
	}
	dj = Fn10115(m, 632248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(dj)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hn
	Fn9394(m, b+2704, b+544, 2383872, b+528)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
ag:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ht
	Fn9870(m, b+2784, b+512, b+496, b+480)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hz
	Fn9870(m, b+2704, b+464, b+448, b+432)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hB
	ah = 2
	Fn9120(m, b+2704, ah)
	a = m.M
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hD
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	u = q + base.I32_trunc_sat_f64_u(jC)
	jD = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = jD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(hE)
	dn = 7
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(dn)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	if ai != 0 {
		goto ah
	}
	do = Fn10115(m, 632288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(do)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hH
	Fn9394(m, b+2704, b+416, 2383944, b+400)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	i = b + 3104
	goto b
n:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fq
	Fn10157(m, b+2704, b+1776, 139696, 4734960)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a1
	goto I
K:
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fE
	Fn9072(m, b+2704, b+1712)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto L
M:
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fK
	Fn9072(m, b+2704, b+1696)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Z)
	goto P
Q:
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f9
	Fn9072(m, b+2704, b+1552)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(ac)
	i = b + 3104
	goto b
c:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i1
	ax = 2
	Fn9120(m, b+2704, ax)
	a = m.M
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i3
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	jM = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	v = ay + base.I32_trunc_sat_f64_u(jM)
	jN = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = jN
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(i4)
	jO = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = jO
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(i5)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ax)
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[46])))
	if az != 0 {
		goto ai
	}
	dU = Fn10115(m, 632512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(dU)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i8
	Fn9394(m, b+2704, b+384, 2384160, b+368)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	i = b + 3088
	goto b
o:
	aj = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn10106(m, aj, 2)
	a = m.M
	al = d + ak
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(ak)
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = E
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bC
	bD = E & 4294967295
	if bD == bC {
		goto aj
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hJ
	Fn9115(m, b+2704, b+1296)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bE
	Fn10116(m, b+1280)
	a = m.M
aj:
	am = d + l1
	K = d + I
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	e = 0
p:
	if bD != 72 {
		goto ak
	}
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if an <= e {
		goto e
	}
	if uint32(an) <= uint32(e) {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(ds) <= uint32(e) {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+dt+e<<3)))
	if s == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(s) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = s
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bJ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hR
	if base.I32_wrap_i64(bJ) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(I)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bK
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hS
	Fn9424(m, b+2704, b+1216, e)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hU
am:
	y = b + 3024
	z = e + 1
h:
	bL = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bL
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hW
	Fn10157(m, b+2704, b+1200, 631640, 4735896)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h0
	Fn10157(m, b+3008, b+1184, 183536, 4735968)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h2
	Fn10157(m, b+2992, b+1168, 111736, 4736040)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	Fn9900(m, b+2720, b+1152, b+1136)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if bN == 0 {
		goto an
	}
	if bN != 7 {
		goto q
	}
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(jG) != 0 {
		goto q
	}
an:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ia
	Fn10157(m, b+2704, b+1008, 593312, 4736112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bP
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(am)+1104)))
	jH = *(*float64)(unsafe.Add(a, uint32(am)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bQ
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ib
	Fn10157(m, b+2704, b+992, 465008, 4736184)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ic
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = jI
	ar = 4
	Fn9120(m, b+2928, ar)
	a = m.M
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	r = d + base.I32_trunc_sat_f64_u(jJ)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 130270147
	bR = 4693678799533899776
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bR
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693662787895820288
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = bR
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if as != 0 {
		goto ao
	}
	dH = Fn10115(m, 632424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(dH)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bS
	id = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ig
	Fn9394(m, b+2704, b+976, 2384016, b+960)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
ap:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = im
	Fn9870(m, b+2912, b+944, b+928, b+912)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = io
	Fn10157(m, b+2896, b+896, 593496, 4736256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = is
	Fn10157(m, b+2864, b+880, 128032, 4736328)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iu
	at = 3
	Fn9120(m, b+2832, at)
	a = m.M
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	n = d + base.I32_trunc_sat_f64_u(jK)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4688354277037441024
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = jL
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4693678799533899776
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if av != 0 {
		goto aq
	}
	dM = Fn10115(m, 632472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(dM)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iy
	Fn9394(m, b+2704, b+864, 2384088, b+848)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
ar:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iE
	Fn9870(m, b+2704, b+832, b+816, b+800)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bV
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	Fn9870(m, b+2704, b+784, b+768, b+752)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	e = z
	goto p
X:
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gQ
	Fn9072(m, b+2704, b+704)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto Y
Z:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gV
	Fn9072(m, b+2704, b+688)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(af)
	goto ac
ad:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hi
	Fn9072(m, b+2704, b+560)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ag)
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ai)
	i = b + 3104
	goto b
f:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bI
	goto g
e:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if hO != 0 {
		goto as
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(jF) == 0 {
		goto c
	}
as:
	Fn10117(m)
	a = m.M
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hQ
	Fn9116(m, b+2704, b+1232)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
ak:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hL
	Fn9207(m, b+2816, b+1264)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	L = d + base.I32_trunc_sat_f64_u(jE)
	dv = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dv) < 3 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dw) <= 2 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dx)+16))
	if t == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(t) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = t
j:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(bH+-1) {
		goto au
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		y = b + 2816
		z = e
		goto h
	}
	goto e
al:
	if s&4398046511104 != 0 {
		ao = b + 2704
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
i:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bG
	goto j
at:
	if t&4398046511104 != 0 {
		ap = b + 2064
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto j
au:
	aq = b + 2816
	if bH == 0 {
		y = aq
		z = e
		goto h
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hN
	dy = Fn10003(m, b+1248)
	a = m.M
	if dy == 0 {
		y = aq
		z = e
		goto h
	}
	goto e
q:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if dQ == 0 {
		goto av
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bW
	Fn10157(m, b+2976, b+1120, 111680, 4736400)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bY
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iM
	Fn9870(m, b+2704, b+1104, b+1088, b+1072)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iO
aw:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iX
	e = z
	goto p
ao:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(as)
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(av)
	goto ar
av:
	B = Fn10049(m, dr, 72)
	a = m.M
	C = d + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iQ
	Fn10109(m, B, aw, b+1056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(B)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b0
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iT
	Fn9301(m, b+2704, b+1040, b+1024)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iV
	goto aw
ai:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(az)
	i = b + 3088
	goto b
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cW, a, cX, cY, d, e, cZ, c0, c1, aN, L, c2, aO, c3, c4, C int32
	var N, c5, g, aP, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, O, dj, dk, dl, dm, dn, aQ, j, aR, aa, do, dp, dq, dr, ds int32
	var dt, du, P, dv, dw, dx, dy, dz, aS, k, aT, ab, dA, dB, dC, dD int32
	var dE, dF, dG, l, dH, aU, ac, dI, dJ, dK, dL, dM, dN, aV, dO, dP int32
	var dQ, dR, dS, aW, aX, ad, dT, dU, dV, Q, dW, aY, aZ, n, a0, ae int32
	var dX, dY, dZ, d0, d1, d2, d3, af, o, d4, d5, d6, a1, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, a2, ag, ek, el, em, en int32
	var a3, a4, p, a5, ah, eo, ep, eq, er, es, et, eu, ev, ew, ex, a6 int32
	var a7, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP int32
	var c, a8, eQ, eR, eS, eT, eU, eV, eW, eX, a9, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, ba, e7, e8, e9, fa, fb, fc, fd, fe, bb, bc, bd int64
	var be, ff, ai, bf, bg, fg, fh, bh, fi, fj, fk, fl, fm, bi, bj, fn int64
	var bk, fo, aj, ak, R, fp, fq, fr, fs, ft, fu, bl, fv, fw, fx, fy int64
	var fz, q, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, bm, bn, fQ, bo, fR, fS, fT, fU, fV, fW, fX, bp, bq, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, r, f8, al, br, f9, ga, am int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, bs, gu, s, bt, bu, gv, gw, gx, gy, bv, bw, gz, gA, gB int64
	var gC, S, gD, gE, an, gF, bx, by, gG, gH, gI, gJ, bz, bA, gK, gL int64
	var gM, gN, bB, bC, gO, bD, gP, gQ, gR, ao, gS, t, ap, bE, gT, aq int64
	var bF, gU, gV, ar, as, gW, u, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, bG, at, hb, bH, hc, bI, hd, bJ, bK, v, bL int64
	var bM, he, hf, hg, bN, bO, hh, hi, hj, hk, bP, bQ, hl, hm, hn, bR int64
	var bS, ho, hp, hq, hr, hs, ht, hu, hv, bT, bU, bV, hw, hx, bW, bX int64
	var bY, hy, hz, hA, hB, bZ, au, hC, b0, hD, b1, hE, b2, w, b3, b4 int64
	var hF, b5, hG, hH, hI, hJ, hK, x, hL, av, b6, hM, hN, aw, hO, y int64
	var hP, ax, b7, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, z, i, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, T, ay int64
	var az, ig, ih, aA, ii, ij, ik, aB, il, im, in, io, ip, b8, b9, ca int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, cb, iE int64
	var U, iF, cc, cd, ce, cf, iG, aC, cg, ch, ci, iH, aD, cj, ck, cl int64
	var cm, iI, aE, cn, co, cp, iJ, aF, cq, cr, cs, iK, aG, ct, cu, cv int64
	var iL, aH, iM, iN, iO, iP, iQ, iR, cw, iS, iT, cx, cy, iU, V, cz int64
	var iV, iW, iX, iY, iZ, i0, i1, cA, i2, i3, cB, i4, W, cC, cD, cE int64
	var i5, i6, i7, i8, i9 int64
	var ja, jb, D, jc, cF, cG, jd, X, je, jf, jg, f, jh, ji, jj, h float64
	var jk, jl, jm, jn, jo, cH, jp, aI, jq, Y, cI, cJ, jr, cK, js, jt float64
	var aJ, Z, ju, cL, jv, aK, aL, E, jw, jx, jy, cM, jz, jA, jB, cN float64
	var cO, jC, jD, cP, jE, aM, F, jF, jG, cQ, jH, A, cR, B, G, H float64
	var I, jI, jJ, J, K, cS, cT, jK, jL, jM, cU, cV, jN, jO float64
	_, _, _, _ = dj, dv, dH, dL
	cW = m.G0
	a = cW - 4720
	m.G0 = a
	if 33030144 <= uint32(a+2656) {
		goto J
	}
	cX = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(cX-(a+2656)) < 131073 {
		goto J
	}
	Fn8678(m, a+2656)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
J:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + l1
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+192)))
	ja = *(*float64)(unsafe.Add(b, uint32(e)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = ja
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a8
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = eQ
	Fn10157(m, a+2624, a+1792, 440192, 4460568)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eU
	Fn10157(m, a+2592, a+1776, 97256, 4460640)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eW
	Fn10157(m, a+2576, a+1760, 182856, 4460712)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	jb = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	Fn9120(m, a+2560, 2)
	b = m.M
	D = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	aN = base.I32_trunc_sat_f64_u(D)
	L = d + aN
	*(*uint8)(unsafe.Add(b, uint32(L)+16)) = uint8(eX)
	*(*float64)(unsafe.Add(b, uint32(L)+24)) = jb
	c2 = 1
	*(*uint16)(unsafe.Add(b, uint32(L))) = uint16(c2)
	aO = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[49])))
	if aO != 0 {
		goto am
	}
	c3 = Fn10115(m, 536616)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(c3)
	a9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a9
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = e0
	Fn9394(m, a+4704, a+1744, 2326632, a+1728)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
an:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = e2
	C = a + 2304
	N = a + 1712
	c5 = m.G0
	g = c5 - 48
	m.G0 = g
	aP = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if aP == 6 {
		goto ao
	}
	if aP != 33 {
		goto ap
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(N)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(N)))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = e4
	Fn8721(m, g+32, g+16)
	b = m.M
	e5 = *(*int64)(unsafe.Add(b, uint32(g)+40))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(g)+32))
	*(*int64)(unsafe.Add(b, uint32(g))) = e6
	Fn8779(m, C, g)
	b = m.M
K:
	m.G0 = g + 48
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(ba+-1) {
		goto aq
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto L
	}
M:
	Fn10017(m, 42, 243456)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
am:
	*(*uint16)(unsafe.Add(b, uint32(L)+6)) = uint16(aO)
	goto an
ao:
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	c6 = *(*int32)(unsafe.Add(b, _consts[0]))
	jc = *(*float64)(unsafe.Add(b, uint32(N)))
	c7 = *(*int32)(unsafe.Add(b, uint32(c6+base.I32_trunc_sat_f64_u(jc))))
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(c7)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_convert_i32_u(int32(uint32(c8)>>4) & 1)
	goto K
ap:
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(C))) = 0
	goto K
L:
	Fn9120(m, a+2544, 4)
	b = m.M
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fa
	Fn10157(m, a+2528, a+1680, 376, 4460784)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fe
	Fn9306(m, a+4704, a+1664, a+1648)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto j
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ar
	}
	bd = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(bd) {
		goto as
	}
	be = bd
at:
	ai = be
N:
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ai
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bg
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bg
	Fn9895(m, l0, a+1632, a+1616, a+1600, 1, a+2296)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if bh == 0 {
		goto O
	}
	if bh != 7 {
		goto au
	}
	jd = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(jd) == 0 {
		goto O
	}
au:
	X = base.F64_convert_i32_u(l1)
	fi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fj
	Fn10157(m, a+4704, a+1584, 437744, 4460856)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fk
	je = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = je
	fl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fm
	Fn10157(m, a+2640, a+1568, 97256, 4460928)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bi
	Fn10157(m, a+4704, a+1552, 261248, 4461000)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	jf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	bk = int64(*(*uint8)(unsafe.Add(b, uint32(e)+208)))
	jg = *(*float64)(unsafe.Add(b, uint32(e)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fn
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bk
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fo
	Fn10157(m, a+4704, a+1536, 438496, 4461072)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ak
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aj
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fq
	dh = *(*int32)(unsafe.Add(b, _consts[11]))
	Fn9870(m, a+2464, a+1520, a+1504, a+1488)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f = float64(0)
av:
	O = *(*int32)(unsafe.Add(b, uint32(a)+2472))
	dj = base.B2i32(O != 72)
	if O != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	jh = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	dk = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jh))))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(dk)
ax:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = f
	bl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bl
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if fv != bl {
		goto ay
	}
	ji = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	if base.F64_lt(f, ji) != 0 {
		goto P
	}
az:
	m.G0 = a + 4720
	return
aq:
	if ba == 0 {
		goto M
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = e8
	c9 = Fn10003(m, a+1696)
	b = m.M
	if c9 == 0 {
		goto M
	}
	goto L
j:
	ai = bb<<43 | base.I64_extend_i32_u(aN) | -2251799813685248
	goto N
ar:
	if base.F64_ge(D, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	ff = Fn9997(m, D)
	b = m.M
	ai = ff
	goto N
as:
	be = 9221120237041090560
	goto at
O:
	Fn10017(m, 42, 96968)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fs
	Fn9872(m, a+4704, a+1472)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fu
	goto ax
P:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = f
	if O != 72 {
		goto aB
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	j = base.I32_trunc_sat_f64_u(f)
aC:
	if 2147483646 < uint32(j) {
		goto R
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto R
	}
	jj = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	aR = base.I32_trunc_sat_f64_u(jj)
	aa = d + aR
	do = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(do) <= uint32(j) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(dp) <= uint32(j) {
		goto k
	}
	dq = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dq+j<<3)))
	if q == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(q) {
		goto aD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = q
l:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bn
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fQ
	if base.I32_wrap_i64(bn) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2264)) = base.F64_convert_i32_u(aR)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bo
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fR
	Fn9424(m, a+4704, a+1328, j)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fT
aE:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fV
m:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fX
	bp = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bp) {
		goto aF
	}
	bq = bp
aG:
	h = float64(0)
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = h
	P = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	dv = base.B2i32(P != 72)
	if P != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	jk = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	dw = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jk))))
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(dw)
aJ:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if f2 != 1 {
		goto S
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if f3 != 1 {
		goto S
	}
	jl = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	jm = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	if base.F64_lt(jl, jm) != 0 {
		goto T
	}
aK:
	f = base.F64_add(f, float64(1))
	goto av
ay:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fz
	dm = Fn10149(m, a+1456, a+1440)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != -1 {
		goto az
	}
	goto P
k:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bm
	goto l
aB:
	if O&-129 != 67 {
		goto aL
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fH
	Fn9060(m, a+4704, a+1392, a+1376)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fJ
	goto m
Q:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aM
	}
	aQ = 0
aN:
	j = aQ
	goto aC
aM:
	aQ = -1
	goto aN
R:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fD
	Fn9878(m, a+2608, a+1360, a+1344)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto m
aD:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aL:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fN
	Fn9878(m, a+4704, a+1424, a+1408)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = fP
	goto m
aF:
	bq = 9221120237041090560
	goto aG
aO:
	Fn10017(m, 42, 96968)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fZ
	Fn9872(m, a+4704, a+1312)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = f1
	goto aJ
T:
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = h
	if P != 72 {
		goto aP
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto U
	}
	k = base.I32_trunc_sat_f64_u(h)
aQ:
	if 2147483646 < uint32(k) {
		goto V
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto V
	}
	jn = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	aT = base.I32_trunc_sat_f64_u(jn)
	ab = d + aT
	dA = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(dA) <= uint32(k) {
		goto e
	}
	dB = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(dB) <= uint32(k) {
		goto e
	}
	dC = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dC+k<<3)))
	if r == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(r) {
		goto aR
	}
	am = 1
	aI = base.F64_reinterpret_i64(r)
W:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = aI
n:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bs
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gu
	l = base.I32_wrap_i64(bs)
	dH = base.B2i32(l != 72)
	if l != 72 {
		goto aS
	}
	jq = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	aU = base.I32_trunc_sat_f64_u(jq)
	ac = d + aU
	dI = *(*int32)(unsafe.Add(b, uint32(ac)))
	if dI == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if dJ == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+dK)))
	if s == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(s) {
		goto aT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = s
p:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bC
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gO
	if base.I32_wrap_i64(bC) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2232)) = base.F64_convert_i32_u(aU)
	bD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bD
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gP
	Fn9424(m, a+4704, a+1008, 0)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gR
aU:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ao
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gS
	dS = int32(*(*uint8)(unsafe.Add(b, uint32(e)+224)))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 1
	jr = *(*float64)(unsafe.Add(b, uint32(e)+216))
	cK = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	js = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	aW = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(js))))
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(aW)
	if aW == 1 {
		Q = dS
		aJ = cK
		ap = ao
		Z = jr
		goto q
	}
	jt = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	aX = base.I32_trunc_sat_f64_u(jt)
	ad = d + aX
	dT = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(dT) < 2 {
		goto f
	}
	dU = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(dU) < 2 {
		goto f
	}
	dV = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+dV)+8))
	if t == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto aV
	}
	ar = 1
	aK = base.F64_reinterpret_i64(t)
X:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = aK
	aL = cK
	as = ao
Y:
	aY = *(*int32)(unsafe.Add(b, uint32(a)+2520))
	if aY != 72 {
		goto aW
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if gW != 1 {
		goto r
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	n = base.I32_trunc_sat_f64_u(E)
aX:
	if 2147483646 < uint32(n) {
		goto aa
	}
	if base.F64_ne(E, base.F64_convert_i32_u(n)) != 0 {
		goto aa
	}
	jw = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	a0 = base.I32_trunc_sat_f64_u(jw)
	ae = d + a0
	dX = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(dX) <= uint32(n) {
		goto s
	}
	dY = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(dY) <= uint32(n) {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+dZ+n<<3)))
	if u == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(u) {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = u
t:
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = at
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hb
	if base.I32_wrap_i64(at) != 0 {
		bJ = at
		goto aZ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2136)) = base.F64_convert_i32_u(a0)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bH
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hc
	Fn9424(m, a+4704, a+880, n)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bI
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hd
	bJ = bI
aZ:
	jy = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bK = bJ
	cM = jy
a0:
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bK
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = cM
	if l != 72 {
		goto a1
	}
	jz = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	af = base.I32_trunc_sat_f64_u(jz)
	o = d + af
	d4 = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(d4) < 3 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(d5) <= 2 {
		goto u
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+d6)+16))
	if v == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(v) {
		goto a2
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = v
v:
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = au
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hC
	if base.I32_wrap_i64(au) != 0 {
		b2 = au
		goto a3
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2120)) = base.F64_convert_i32_u(af)
	b0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b0
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hD
	Fn9424(m, a+4704, a+656, 2)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b1
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hE
	b2 = b1
a3:
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b2
	ef = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(ef) < 4 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(eg) <= 3 {
		goto w
	}
	eh = *(*int32)(unsafe.Add(b, uint32(o)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+eh)+24))
	if w == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(w) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = w
x:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = b4
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hF
	if base.I32_wrap_i64(b4) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2072)) = base.F64_convert_i32_u(af)
	b5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b5
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hG
	Fn9424(m, a+4704, a+640, 3)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hI
a5:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hK
	ej = *(*int32)(unsafe.Add(b, uint32(o)))
	if ej == 5 {
		goto a6
	}
a7:
	z = 195
	A = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = A
	ev = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if ev == 6 {
		goto a8
	}
	ew = Fn10113(m, dh+4724, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(ew)
a8:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = i
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ie
	Fn7546(m, a+4704, a+496, l1, a+480, a+464, a+448, a+432, a+416, a+400)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if T == 0 {
		goto c
	}
	cR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	a6 = base.I32_trunc_sat_f64_u(cR)
	if T != 7 {
		goto a9
	}
	if a6 == 0 {
		goto c
	}
a9:
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = cR
	a7 = a6
	ay = T
	B = aL
	az = as
ba:
	if ay != 7 {
		goto bb
	}
	if a7 == 0 {
		goto ab
	}
bb:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ih
	Fn10157(m, a+4704, a+384, 222240, 4461792)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aA
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ik
	G = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	Fn10157(m, a+4704, a+368, 222232, 4461864)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aB
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = in
	H = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	Fn10157(m, a+4704, a+352, 368, 4461936)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ip
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	I = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	Fn10157(m, a+4704, a+336, 439728, 4462008)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = b9
	if base.I32_wrap_i64(ay) != 9 {
		goto bc
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ir
	Fn8799(m, a+4704, a+304)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = it
bd:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = iB
	Fn10157(m, a+4704, a+288, 451688, 4462152)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = iD
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = X
	cb = int64(*(*uint8)(unsafe.Add(b, uint32(e)+192)))
	jI = *(*float64)(unsafe.Add(b, uint32(e)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = jI
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cb
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = iE
	Fn10157(m, a+4704, a+272, 440296, 4462224)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = f
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = U
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = iF
	jJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = jJ
	J = *(*float64)(unsafe.Add(b, uint32(l0)))
	cc = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto y
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto be
	}
	ce = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(ce) {
		goto bf
	}
	cf = ce
bg:
	aC = cf
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aC
	cg = az + -1
	if 3 < uint64(cg) {
		goto z
	}
	switch base.I32_wrap_i64(cg) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bh
	}
	ch = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(ch) {
		goto bi
	}
	ci = ch
bj:
	aD = ci
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aD
	K = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	ck = cj + -1
	if 3 < uint64(ck) {
		goto A
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bk
	}
	cl = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(cl) {
		goto bl
	}
	cm = cl
bm:
	aE = cm
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aE
	cn = aB + -1
	if 3 < uint64(cn) {
		goto B
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto bn
	}
	co = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(co) {
		goto bo
	}
	cp = co
bp:
	aF = cp
af:
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aF
	cq = aA + -1
	if 3 < uint64(cq) {
		goto C
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto bq
	}
	cr = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(cr) {
		goto br
	}
	cs = cr
bs:
	aG = cs
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aG
	ct = b8 + -1
	if 3 < uint64(ct) {
		goto D
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bt
	}
	cu = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(cu) {
		goto bu
	}
	cv = cu
bv:
	aH = cv
ah:
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aH
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iR
	Fn9895(m, a+4704, a+256, a+240, a+224, 7, a+1856)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	if 1 < uint64(cw+-1) {
		goto bw
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto ai
	}
d:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	if 1 < uint64(cA+-1) {
		goto bx
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto E
	}
c:
	h = base.F64_add(h, float64(1))
	goto aH
S:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f7
	dy = Fn10149(m, a+1296, a+1280)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != -1 {
		goto aK
	}
	goto T
aP:
	if P&-129 != 67 {
		goto by
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gk
	Fn9060(m, a+4704, a+1232, a+1216)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gm
	goto n
U:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bz
	}
	aS = 0
bA:
	k = aS
	goto aQ
bz:
	aS = -1
	goto bA
V:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ge
	Fn9878(m, a+4704, a+1200, a+1184)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gg
	goto n
e:
	*(*float64)(unsafe.Add(b, uint32(a)+2248)) = base.F64_convert_i32_u(aT)
	br = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = br
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = f9
	Fn9424(m, a+4704, a+1168, k)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	am = ga
	aI = jp
	goto W
aR:
	if r&4398046511104 == 0 {
		goto bB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	al = f8
	cH = jo
bC:
	if base.I32_wrap_i64(al) != 0 {
		am = al
		aI = cH
		goto W
	}
	goto e
bB:
	al = int64(uint64(r)>>43) & 255
	cH = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto bC
by:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gr
	Fn9878(m, a+4704, a+1264, a+1248)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gt
	goto n
ab:
	goto aO
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2184)) = base.F64_convert_i32_u(aX)
	bF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bF
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gU
	Fn9424(m, a+4704, a+992, 1)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	ar = gV
	aK = jv
	goto X
aV:
	if t&4398046511104 == 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	ju = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	aq = gT
	cL = ju
bE:
	if base.I32_wrap_i64(aq) != 0 {
		ar = aq
		aK = cL
		goto X
	}
	goto f
q:
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = Z
	bE = base.I64_extend_i32_u(Q) & 255
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bE
	if Q&255 == 0 {
		goto ab
	}
	a7 = base.I32_trunc_sat_f64_u(Z)
	ay = bE
	B = aJ
	az = ap
	goto ba
o:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bB
	goto p
aS:
	dL = base.B2i32(l&-129 != 67)
	if l&-129 != 67 {
		goto bF
	}
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bt
	bu = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gw
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bu
	Fn9060(m, a+4704, a+1120, a+1104)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gy
bG:
	Y = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = X
	S = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 37
	cI = *(*float64)(unsafe.Add(b, uint32(e)+216))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(e)+224)))
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gE
	Fn9872(m, a+4704, a+1088)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = an
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gF
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	if an != 1 {
		goto bH
	}
	if base.F64_ne(cJ, float64(1)) != 0 {
		goto F
	}
	Q = aV
	aJ = Y
	ap = S
	Z = cI
	goto q
aT:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto p
bF:
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bv
	bw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bw
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gA
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bw
	Fn9878(m, a+4704, a+1152, a+1136)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gC
	goto bG
F:
	if l&-129 != 67 {
		goto bI
	}
	bx = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bx
	by = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = by
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gH
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = by
	Fn9060(m, a+4704, a+1040, a+1024)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gJ
	aL = Y
	as = S
	goto Y
bH:
	if base.I32_wrap_i64(an) != 1 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(cJ) == 1 {
		Q = aV
		aJ = Y
		ap = S
		Z = cI
		goto q
	}
	goto F
bI:
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bz
	bA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bA
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bA
	Fn9878(m, a+4704, a+1072, a+1056)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gN
	aL = Y
	as = S
	goto Y
bD:
	aq = int64(uint64(t)>>43) & 255
	cL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto bE
s:
	bG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bG
	goto t
G:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	bK = ha
	cM = jx
	goto a0
r:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = g9
	Fn9878(m, a+4704, a+944, a+928)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto G
aW:
	if aY&-129 != 67 {
		goto r
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if g1 != 1 {
		goto r
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g5
	Fn9060(m, a+4704, a+976, a+960)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto G
Z:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bJ
	}
	aZ = 0
bK:
	n = aZ
	goto aX
bJ:
	aZ = -1
	goto bK
aa:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g0
	Fn9878(m, a+4704, a+912, a+896)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto G
aY:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto t
H:
	a3 = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if a3 != 72 {
		goto bL
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if hO != 1 {
		goto I
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	p = base.I32_trunc_sat_f64_u(F)
bM:
	if 2147483646 < uint32(p) {
		goto ak
	}
	if base.F64_ne(F, base.F64_convert_i32_u(p)) != 0 {
		goto ak
	}
	jF = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	a5 = base.I32_trunc_sat_f64_u(jF)
	ah = d + a5
	eo = *(*int32)(unsafe.Add(b, uint32(ah)))
	if uint32(eo) <= uint32(p) {
		goto g
	}
	ep = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if uint32(ep) <= uint32(p) {
		goto g
	}
	eq = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+eq+p<<3)))
	if y == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(y) {
		goto bN
	}
	z = 1
	A = base.F64_reinterpret_i64(y)
	goto b
a6:
	jC = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	a2 = base.I32_trunc_sat_f64_u(jC)
	ag = d + a2
	ek = *(*int32)(unsafe.Add(b, uint32(ag)))
	if uint32(ek) < 5 {
		goto h
	}
	el = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(el) < 5 {
		goto h
	}
	em = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+em)+32))
	if x == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(x) {
		goto bO
	}
	aw = 1
	aM = base.F64_reinterpret_i64(x)
al:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aw
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = aM
	goto H
u:
	bZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bZ
	goto v
a1:
	a1 = l & -129
	if a1 == 67 {
		goto bP
	}
	bL = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bL
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bM
	he = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bM
	Fn9878(m, a+4704, a+864, a+848)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hg
	jA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = jA
	bN = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bN
	bO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bO
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hi
	Fn9878(m, a+4704, a+832, a+816)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hk
bQ:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hv
	Fn9872(m, a+4704, a+736)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if bT != 1 {
		goto bR
	}
	if base.F64_ne(cN, float64(5)) != 0 {
		goto a7
	}
bS:
	if a1 != 67 {
		goto bT
	}
	bV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bV
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hx
	bW = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bV
	Fn9060(m, a+2400, a+688, a+672)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto H
a2:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto v
bP:
	bP = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bQ
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bQ
	Fn9060(m, a+4704, a+800, a+784)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hn
	jB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = jB
	bR = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bR
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bS
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hp
	Fn9060(m, a+4704, a+768, a+752)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hr
	goto bQ
bR:
	bU = 195
	cO = float64(0)
	if base.I32_wrap_i64(bT) != 1 {
		z = bU
		A = cO
		goto b
	}
	if base.I32_trunc_sat_f64_u(cN) != 5 {
		z = bU
		A = cO
		goto b
	}
	goto bS
bT:
	bX = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bX
	bY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bY
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bY
	Fn9878(m, a+4704, a+720, a+704)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hB
	goto H
w:
	b3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = b3
	goto x
a4:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto x
h:
	*(*float64)(unsafe.Add(b, uint32(a)+2024)) = base.F64_convert_i32_u(a2)
	b6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b6
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hM
	Fn9424(m, a+4704, a+624, 4)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	aw = hN
	aM = jE
	goto al
bO:
	if x&4398046511104 == 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	av = hL
	cP = jD
bV:
	if base.I32_wrap_i64(av) != 0 {
		aw = av
		aM = cP
		goto al
	}
	goto h
bU:
	av = int64(uint64(x)>>43) & 255
	cP = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto bV
i:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	z = h4
	A = jH
	goto b
I:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h3
	Fn9878(m, a+4704, a+576, a+560)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto i
bL:
	if a3&-129 != 67 {
		goto I
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if hV != 1 {
		goto I
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hZ
	Fn9060(m, a+4704, a+608, a+592)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto i
aj:
	if base.F64_gt(F, float64(0)) != 0 {
		goto bW
	}
	a4 = 0
bX:
	p = a4
	goto bM
bW:
	a4 = -1
	goto bX
ak:
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hU
	Fn9878(m, a+4704, a+544, a+528)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto i
g:
	*(*float64)(unsafe.Add(b, uint32(a)+1976)) = base.F64_convert_i32_u(a5)
	b7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b7
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hQ
	Fn9424(m, a+4704, a+512, p)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto i
bN:
	if y&4398046511104 == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	jG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	ax = hP
	cQ = jG
bZ:
	if base.I32_wrap_i64(ax) != 0 {
		z = ax
		A = cQ
		goto b
	}
	goto g
bY:
	ax = int64(uint64(y)>>43) & 255
	cQ = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto bZ
bc:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iv
	Fn10157(m, a+4704, a+320, 46288, 4462080)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ix
	goto bd
y:
	aC = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto ac
be:
	if base.F64_ge(J, float64(0)) == 0 {
		goto b0
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto y
	}
b0:
	iG = Fn9997(m, J)
	b = m.M
	aC = iG
	goto ac
bf:
	cf = 9221120237041090560
	goto bg
z:
	aD = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto ad
bh:
	if base.F64_ge(B, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto z
	}
b1:
	iH = Fn9997(m, B)
	b = m.M
	aD = iH
	goto ad
bi:
	ci = 9221120237041090560
	goto bj
A:
	aE = cj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto ae
bk:
	if base.F64_ge(K, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto A
	}
b2:
	iI = Fn9997(m, K)
	b = m.M
	aE = iI
	goto ae
bl:
	cm = 9221120237041090560
	goto bm
B:
	aF = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto af
bn:
	if base.F64_ge(H, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto B
	}
b3:
	iJ = Fn9997(m, H)
	b = m.M
	aF = iJ
	goto af
bo:
	cp = 9221120237041090560
	goto bp
C:
	aG = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto ag
bq:
	if base.F64_ge(G, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto C
	}
b4:
	iK = Fn9997(m, G)
	b = m.M
	aG = iK
	goto ag
br:
	cs = 9221120237041090560
	goto bs
D:
	aH = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto ah
bt:
	if base.F64_ge(I, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto D
	}
b5:
	iL = Fn9997(m, I)
	b = m.M
	aH = iL
	goto ah
bu:
	cv = 9221120237041090560
	goto bv
ai:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if cx == 0 {
		goto d
	}
	if cx != 7 {
		goto b6
	}
	jK = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	if base.I32_trunc_sat_f64_u(jK) == 0 {
		goto d
	}
b6:
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = X
	cy = int64(*(*uint8)(unsafe.Add(b, uint32(e)+192)))
	jL = *(*float64)(unsafe.Add(b, uint32(e)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cy
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = iU
	Fn10157(m, a+4704, a+192, 440336, 4462296)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = jM
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = V
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cz
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i1
	Fn9933(m, a+4704, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto d
bw:
	if cw == 0 {
		goto d
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = iT
	eH = Fn10003(m, a+208)
	b = m.M
	if eH == 0 {
		goto d
	}
	goto ai
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = X
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(e)+192)))
	jN = *(*float64)(unsafe.Add(b, uint32(e)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = jN
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cB
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i4
	Fn10157(m, a+4704, a+80, 440320, 4462368)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = jO
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = W
	cC = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cC
	cD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cE
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i9
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cC
	*(*int64)(unsafe.Add(b, uint32(a))) = cD
	Fn9933(m, a+4704, a+64, a+48, a+32, a+16, a)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto c
bx:
	if cA == 0 {
		goto c
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i3
	eK = Fn10003(m, a+96)
	b = m.M
	if eK == 0 {
		goto c
	}
	goto E
	goto E
}
func Fn8696(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	return a & 65535
}
