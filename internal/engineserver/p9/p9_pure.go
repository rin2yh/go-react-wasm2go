package p9

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p8"
	"unsafe"
)

func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c8, b, c9, da, p, d, O, P, db, dc, dd, x, Q, de, df, dg int32
	var y, dh, di, R, dj, dk, dl, z, aO, aP, aQ, S, dm, T, U, dn int32
	var do, q, dp, dq, dr, ds, V, dt, du, dv, A, dw, dx, dy, dz, W int32
	var dA, dB, dC, B, dD, dE, dF, aR, X, dG, dH, dI, C, aS, dJ, dK int32
	var dL, Y, dM, dN, Z, dO, dP, dQ, dR, dS, aa, dT, dU, ab, dV, dW int32
	var dX, e, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, aT, ek, aU, el, em, aV, f, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ac int32
	var eD, eE, eF, D, eG, eH, eI, eJ, eK, ad, eL, eM, eN, E, eO, eP int32
	var r, eQ, eR, eS, eT, eU, eV, eW, k, eX, g, eY, aW, ae, eZ, e0 int32
	var aX, e1, e2, e3, e4, e5, e6, l, e7, h, e8, aY, af, e9, fa, aZ int32
	var a0, ag, F, fb, fc, fd, fe, s, ff, a1, G, a2, fg, a3, a4, ah int32
	var H, fh, fi, fj, fk, I, fl, fm, J, a5, a6, a7, i, fn, fo, a8 int32
	var fp, fq, j, fr, t, ai, a9, aj, fs, ft, fu, ak, al, am, fv, fw int32
	var ba, bb, fx, fy, fz, fA, fB, fC, fD, fE int32
	var c, fF, fG, an, fH, n, fI, fJ, fK, ao, fL, fM, fN, fO, fP, fQ int64
	var bc, bd, be, bf, fR, fS, ap, fT, fU, bg, fV, fW, fX, fY, fZ, bh int64
	var f0, f1, f2, f3, f4, bi, bj, f5, f6, bk, bl, bm, bn, f7, f8, f9 int64
	var ga, aq, gb, gc, ar, gd, ge, gf, gg, gh, gi, bo, bp, bq, br, gj int64
	var gk, gl, gm, K, bs, gn, gp, as, gq, gr, bt, gs, bu, gt, gu, gv int64
	var gw, at, gx, gy, gz, au, bv, bw, gA, gB, gC, gD, gE, gF, bx, by int64
	var gG, gH, bz, bA, gI, gJ, gK, gL, bB, gM, gN, bC, gO, gP, bD, bE int64
	var gQ, gR, bF, gS, gT, bG, gU, gV, bH, gW, gX, bI, bJ, gY, bK, bL int64
	var gZ, g0, g1, g2, g3, g4, bM, bN, g5, g6, bO, bP, bQ, bR, g7, g8 int64
	var bS, bT, g9, ha, hb, hc, hd, he, bU, bV, hf, hg, bW, hh, bX, hi int64
	var hj, bY, hk, hl, bZ, hm, hn, b0, b1, b2, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, av, u, b3, b4, hx, hy, hz, hA, hB, hC, b5, hD, b6 int64
	var b7, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, b8, hO, hP, hQ, hR int64
	var hS, v, hT, hU, aw, hV, hW, b9, ca, cb, cc, hX, hY, cd, ce, cf int64
	var cg, hZ, h0, h1, h2, L, h3, h4, h5, ax, ch, ci, h6, h7, cj, h8 int64
	var ck, cl, h9, ia, ib, ic, cm, cn, id, ie, ig, ih, ii, ij, co, cp int64
	var ik, il, im, in, cq, cr, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, cs, ct, iI, iJ, ay, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, cu, cv, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, cw, cx int64
	var jt, cy, ju, jv, jw, jx, jy, jz, jA, jB, jC, cz, cA, jD, jE, jF int64
	var jG, jH, jI, cB, jJ, cC, jK, jL, jM, jN, jO, jP, jQ, jR, jS, cD int64
	var N, az, aA, cE, cF, aB, jT, aC, cG, cH, cI, cJ, aD, cK, cL, cM float64
	var cN, aE, jU, cO, aF, cP, cQ, cR, aG, cS, cT, cU, cV, aH, jV, cW float64
	var cX, cY, cZ, aI, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 float64
	var aJ, w, j8, j9, ka, c0, kb, aK, kc, c1, o, c2, c3, c4, aL, aM float64
	var c5, c6, c7, aN, kd, ke, kf, kg, kh, ki, kj float64
	c8 = m.G0
	b = c8 - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(c9-(b+2624)) < 131073 {
		goto w
	}
	Fn474(m, b+2624)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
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
	N = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	az = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto M
	}
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto x
	}
	aC = aA
	n = 7
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fI
	if 1 < uint64(n+-1) {
		goto N
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = N
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	ki = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jJ
	Fn2110(m, b+4672, b+64, 76208, 1127232)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = kj
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cC
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jQ
	Fn1307(m, b+4672, b+48, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
b:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fE == 0 {
		goto O
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jS
P:
	m.G0 = b + 4688
	return
a:
	return
B:
	aC = float64(0)
	n = 7
	goto y
x:
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	aC = jT
	n = fH
	goto y
M:
	if O&255 == 0 {
		goto B
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fG
	P = b + 1872
	an = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if an != 1 {
		goto Q
	}
	cE = *(*float64)(unsafe.Add(a, uint32(P)))
	cF = float64(0)
	x = base.F64_gt(cE, cF) | base.F64_lt(cE, cF)
e:
	if x == 0 {
		goto B
	}
	goto x
Q:
	aB = *(*float64)(unsafe.Add(a, uint32(P)))
	if an&-129 == 67 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[0]))
		dd = *(*int32)(unsafe.Add(a, uint32(dc+base.I32_trunc_sat_f64_u(aB))))
		x = base.B2i32(dd != db)
		goto e
	}
	if an == 4 {
		x = base.F64_ne(aB, float64(0))
		goto e
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto e
z:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fM
	Fn2110(m, b+2592, b+1840, 85840, 1126152)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fQ
	Fn2110(m, b+4672, b+1824, 85864, 1126224)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bc
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if be&4294967167 != 67 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bf+-1) {
		goto R
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l4)))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto C
	}
	goto b
N:
	if n == 0 {
		goto A
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fK
	Q = b + 1856
	ao = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ao != 1 {
		goto S
	}
	cI = *(*float64)(unsafe.Add(a, uint32(Q)))
	cJ = float64(0)
	y = base.F64_gt(cI, cJ) | base.F64_lt(cI, cJ)
f:
	if y == 0 {
		goto A
	}
	goto z
S:
	aD = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ao&-129 == 67 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[0]))
		dg = *(*int32)(unsafe.Add(a, uint32(df+base.I32_trunc_sat_f64_u(aD))))
		y = base.B2i32(dg != de)
		goto f
	}
	if ao == 4 {
		y = base.F64_ne(aD, float64(0))
		goto f
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto f
C:
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fU
	aO = b + 1792
	aP = 76768
	aQ = 15
	bg = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if bg&-129 == 67 {
		goto T
	}
	q = 0
c:
	if q == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4680977790965645312
V:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f4
	Fn2110(m, b+4672, b+1776, 90856, 1126296)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bi
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	Fn1301(m, b+2576, b+1760, b+1744)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	Fn2110(m, b+2496, b+1728, 72264, 1255968)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ga
	Fn1300(m, b+4672, b+1712, b+1696, b+1680)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aF
	if 1 < uint64(aq+-1) {
		goto W
	}
	cP = float64(0)
	if base.F64_gt(aF, cP)|base.F64_lt(aF, cP) != 1 {
		goto g
	}
h:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jI
	Fn299(m, b+4672, l1, b+80)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto b
R:
	if bf == 0 {
		goto b
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fS
	R = b + 1808
	ap = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if ap != 1 {
		goto X
	}
	cM = *(*float64)(unsafe.Add(a, uint32(R)))
	cN = float64(0)
	z = base.F64_gt(cM, cN) | base.F64_lt(cM, cN)
i:
	if z == 0 {
		goto b
	}
	goto C
X:
	aE = *(*float64)(unsafe.Add(a, uint32(R)))
	if ap&-129 == 67 {
		dj = 0
		dk = *(*int32)(unsafe.Add(a, _consts[0]))
		dl = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(aE))))
		z = base.B2i32(dl != dj)
		goto i
	}
	if ap == 4 {
		z = base.F64_ne(aE, float64(0))
		goto i
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto i
U:
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fZ&4294967167 == 67 {
		goto Y
	}
	cO = float64(30584)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cO
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bh
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f0
	goto V
T:
	jU = *(*float64)(unsafe.Add(a, uint32(aO)))
	S = base.I32_trunc_sat_f64_u(jU)
	if aP == S {
		q = 1
		goto c
	}
	dm = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = T + S
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if dn != aQ {
		goto aa
	}
	if bg == 195 {
		goto ab
	}
	do = Fn2091(m, aP, S, aQ)
	a = m.M
	q = do
	goto c
aa:
	q = dm
	goto c
ab:
	fV = *(*int64)(unsafe.Add(a, uint32(U+4)))
	fW = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	fX = *(*int64)(unsafe.Add(a, uint32(U+11)))
	fY = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	q = base.B2i32(fV == fW) & base.B2i32(fX == fY)
	goto c
Y:
	cO = float64(90840)
	goto Z
g:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ge
	Fn2110(m, b+2512, b+1648, 90856, 1126368)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gi
	Fn1301(m, b+4672, b+1632, b+1616)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gj
	Fn1303(m, b+4672, b+1600, b+1584, b+1568)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gm
	Fn2110(m, b+4672, b+1552, 85896, 1126440)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = K
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = K
	if 1 < uint64(K+-1) {
		goto ac
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto D
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = at
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gx
	if 1 < uint64(at+-1) {
		goto ad
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto E
	}
F:
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	aV = 0
	c1 = float64(0)
	o = kc
ae:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if v&-129 != 67 {
		goto af
	}
	f = base.I32_trunc_sat_f64_u(o)
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	if en != f {
		goto ag
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = eo
ag:
	ep = *(*int32)(unsafe.Add(a, _consts[8]))
	if ep != f {
		goto ah
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = eq
ah:
	er = *(*int32)(unsafe.Add(a, _consts[10]))
	if er != f {
		goto ai
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = es
ai:
	et = *(*int32)(unsafe.Add(a, _consts[12]))
	if et != f {
		goto aj
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eu
aj:
	ev = *(*int32)(unsafe.Add(a, _consts[14]))
	if ev != f {
		goto ak
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ew
ak:
	ex = *(*int32)(unsafe.Add(a, _consts[16]))
	if ex != f {
		goto al
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ey
al:
	ez = *(*int32)(unsafe.Add(a, _consts[18]))
	if ez != f {
		goto am
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eA
am:
	eB = *(*int32)(unsafe.Add(a, _consts[20]))
	if eB != f {
		goto an
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eC
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
ao:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hU
	ac = b + 768
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if aw != 1 {
		goto ap
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(ac)))
	c4 = float64(0)
	D = base.F64_gt(c3, c4) | base.F64_lt(c3, c4)
k:
	if D == 0 {
		goto l
	}
aq:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hW
	Fn2110(m, b+4672, b+752, 86200, 1126656)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	Fn2110(m, b+4672, b+736, 90928, 1126728)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cb
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn1301(m, b+4672, b+720, b+704)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cf
	cg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	Fn1303(m, b+4672, b+688, b+672, b+656)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h2
	Fn2110(m, b+4672, b+640, 86224, 1126800)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = L
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h3
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aM
	if 1 < uint64(L+-1) {
		goto ar
	}
	c5 = float64(0)
	if base.F64_gt(aM, c5)|base.F64_lt(aM, c5) == 1 {
		goto G
	}
d:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if eZ == 0 {
		goto as
	}
	cs = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ct
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	Fn1097(m, b+4672, b+384, b+368, -222109985, 1127016)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iK
	aX = base.I32_wrap_i64(ay)
	switch aX + -58 {
	case 0, 9:
		goto at
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto H
	default:
	}
	if aX != 195 {
		goto H
	}
at:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iO
	Fn644(m, b+4672, b+352, b+336)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iQ
I:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if e3 != 58 {
		goto au
	}
	cu = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i0
	Fn638(m, b+4672, b+256, b+240, -222109985, b+224, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i2
av:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if e6 == 58 {
		goto aw
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ja
ax:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jk
	goto h
W:
	if aq == 0 {
		goto g
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gc
	V = b + 1664
	ar = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ar != 1 {
		goto ay
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(V)))
	cR = float64(0)
	A = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
m:
	if A != 0 {
		goto h
	}
	goto g
ay:
	aG = *(*float64)(unsafe.Add(a, uint32(V)))
	if ar&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[0]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aG))))
		A = base.B2i32(dv != dt)
		goto m
	}
	if ar == 4 {
		A = base.F64_ne(aG, float64(0))
		goto m
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto m
D:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gr
	Fn2110(m, b+4672, b+1520, 85912, 1126512)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bt
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bu
	if bt != bu {
		goto az
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aR = base.F64_gt(jV, float64(0))
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(aR)
	goto j
ac:
	if K == 0 {
		goto j
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gp
	W = b + 1536
	as = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if as != 1 {
		goto aB
	}
	cU = *(*float64)(unsafe.Add(a, uint32(W)))
	cV = float64(0)
	B = base.F64_gt(cU, cV) | base.F64_lt(cU, cV)
n:
	if B == 0 {
		goto j
	}
	goto D
aB:
	aH = *(*float64)(unsafe.Add(a, uint32(W)))
	if as&-129 == 67 {
		dA = 0
		dB = *(*int32)(unsafe.Add(a, _consts[0]))
		dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(aH))))
		B = base.B2i32(dC != dA)
		goto n
	}
	if as == 4 {
		B = base.F64_ne(aH, float64(0))
		goto n
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto n
az:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gw
	dE = Fn2105(m, b+1504, b+1488)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aR = base.B2i32(dE == -1)
	goto aA
E:
	aS = base.I32_wrap_i64(be)
	if aS < 6 {
		goto J
	}
	if (aS|128)&255 == 195 {
		goto J
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bv
	bw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bw
	gA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gA
	Fn660(m, b+4672, b+1456, b+1440)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gD
aC:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bx
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gH
	Fn897(m, b+2448, b+1424, b+1408)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1808)))
	jW = *(*float64)(unsafe.Add(a, uint32(d)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bz
	jX = *(*float64)(unsafe.Add(a, uint32(d)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = jX
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bA
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bA
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gL
	Fn1312(m, b+2384, b+1392, b+1376, b+1360)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if Y < 6 {
		goto o
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jY) == 0) != 0 {
		goto o
	}
	if Y|128 == 195 {
		goto o
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bB
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gN
	bC = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bB
	Fn660(m, b+2368, b+1344, b+1328)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aD:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bD
	bE = 4680641890163359744
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bD
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gR
	Fn897(m, b+2352, b+1312, b+1296)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if Z < 6 {
		goto p
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jZ) == 0) != 0 {
		goto p
	}
	if Z|128 == 195 {
		goto p
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gT
	bG = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bF
	Fn660(m, b+2336, b+1280, b+1264)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aE:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bH
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gX
	bI = 4680981639256342528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bH
	Fn897(m, b+2464, b+1248, b+1232)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bJ&4294967167 == 67 {
		goto aF
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	w = j0
	u = gY
aG:
	if u&-129 != 67 {
		goto K
	}
	e = base.I32_trunc_sat_f64_u(w)
	dY = *(*int32)(unsafe.Add(a, _consts[6]))
	if dY != e {
		goto aH
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dZ
aH:
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if d0 != e {
		goto aI
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = d1
aI:
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if d2 != e {
		goto aJ
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d3
aJ:
	d4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d4 != e {
		goto aK
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = d5
aK:
	d6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d6 != e {
		goto aL
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = d7
aL:
	d8 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d8 != e {
		goto aM
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d9
aM:
	ea = *(*int32)(unsafe.Add(a, _consts[18]))
	if ea != e {
		goto aN
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eb
aN:
	ec = *(*int32)(unsafe.Add(a, _consts[20]))
	if ec != e {
		goto K
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ed
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = w
	ee = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ee == 0 {
		goto aO
	}
	b3 = 4680640240895918080
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b4
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	Fn671(m, b+4672, b+912, b+896, 914141616)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hA
	if base.I32_wrap_i64(u) != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	eg = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(w))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(eg)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_add(j8, float64(2))
aR:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if hI == 1 {
		aT = b + 2448
		goto aS
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hK
	Fn782(m, b+2048, b+832)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aT = b + 2048
aS:
	j9 = *(*float64)(unsafe.Add(a, uint32(aT)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if hL == 1 {
		aU = b + 2416
		goto aT
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hN
	Fn782(m, b+2032, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aU = b + 2032
aT:
	ka = *(*float64)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_sub(j9, ka)
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b8
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hQ
	Fn727(m, b+4672, b+800, 85912, b+784, 1126584, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	c0 = float64(0)
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.F64_ge(kb, c0) != 0 {
		goto aU
	}
	aK = c0
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aK
	aV = base.B2i32(u == 1)
	c1 = w
	o = aK
	goto ae
ad:
	if at == 0 {
		goto F
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gz
	X = b + 1472
	au = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if au != 1 {
		goto aW
	}
	cY = *(*float64)(unsafe.Add(a, uint32(X)))
	cZ = float64(0)
	C = base.F64_gt(cY, cZ) | base.F64_lt(cY, cZ)
q:
	if C == 0 {
		goto F
	}
	goto E
aW:
	aI = *(*float64)(unsafe.Add(a, uint32(X)))
	if au&-129 == 67 {
		dG = 0
		dH = *(*int32)(unsafe.Add(a, _consts[0]))
		dI = *(*int32)(unsafe.Add(a, uint32(dH+base.I32_trunc_sat_f64_u(aI))))
		C = base.B2i32(dI != dG)
		goto q
	}
	if au == 4 {
		C = base.F64_ne(aI, float64(0))
		goto q
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto q
J:
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gF
	goto aC
o:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gP
	goto aD
p:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gV
	goto aE
aF:
	if (base.I32_wrap_i64(bJ)|128)&255 == 195 {
		goto aX
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bK
	bL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bL
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gZ
	Fn660(m, b+4672, b+1216, b+1200)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g2
aY:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bN
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g6
	Fn897(m, b+4672, b+1184, b+1168)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	j1 = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bQ
	j2 = *(*float64)(unsafe.Add(a, uint32(d)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = j2
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bO
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bR
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g8
	Fn1312(m, b+2320, b+1152, b+1136, b+1120)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if aa < 6 {
		goto r
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j3) == 0) != 0 {
		goto r
	}
	if aa|128 == 195 {
		goto r
	}
	bS = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bT
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	Fn660(m, b+4672, b+1104, b+1088)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hc
aZ:
	bU = 4680983288523784192
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hg
	Fn897(m, b+4672, b+1072, b+1056)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bW
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hh
	ab = base.I32_wrap_i64(bW)
	if ab < 6 {
		goto s
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j4) == 0) != 0 {
		goto s
	}
	if ab|128 == 195 {
		goto s
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bX
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hj
	bY = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bX
	Fn660(m, b+2432, b+1040, b+1024)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
a0:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bZ
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hn
	b0 = 4680864541267984384
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	Fn897(m, b+2416, b+1008, b+992)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if b2&4294967167 != 67 {
		goto a1
	}
	if b1&4294967167 != 67 {
		goto t
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hr
	Fn2086(m, b+4672, b+944, b+928)
	a = m.M
a2:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	aJ = j7
	av = hw
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aJ
	w = aJ
	u = av
	goto aG
aX:
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g4
	goto aY
r:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = he
	goto aZ
s:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hl
	goto a0
t:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	Fn856(m, b+4672, b+976, b+960)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto a2
a1:
	if b2 != 1 {
		goto t
	}
	if b1 != 1 {
		goto t
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aJ = base.F64_add(j5, j6)
	av = 1
	goto a3
aO:
	Fn2001(m, 42, 72808)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	b6 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b7
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b7
	Fn611(m, b+4672, b+864, b+848)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hH
	goto aR
aP:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hC
	Fn1308(m, b+4672, b+880)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b5
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hD
	if b5 != 1 {
		goto a4
	}
	goto aQ
aU:
	aK = float64(1)
	goto aV
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[23]))))
	ag = aZ * 12
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	if uint32(fb) <= uint32(F) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24]))) = F + a0
	fc = *(*int32)(unsafe.Add(a, _consts[26]))
	fd = 72
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(F)>>4)))) = uint8(fd)
	s = F
a6:
	ff = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a1 + s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a2 = s + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, a1+a2, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(p+s))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(s)
	jl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jo
	fg = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[23]))))
	ah = a3 * 12
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	if uint32(fh) <= uint32(H) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24]))) = H + a4
	fi = *(*int32)(unsafe.Add(a, _consts[26]))
	fj = 7
	*(*uint8)(unsafe.Add(a, uint32(fi+int32(uint32(H)>>4)))) = uint8(fj)
	I = H
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(I)
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	J = fm + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(fg)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fl)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	a5 = I + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto a9
	}
	a7 = a6
ba:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a7
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jq
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	i = p + base.I32_trunc_sat_f64_u(kf)
	fn = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fn)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4680009670977388544
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kg
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(jr)
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = kh
	js = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(js)
	fo = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fo)
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	if a8 != 0 {
		goto bb
	}
	fp = 0
	fq = m.G0
	j = fq - 32
	m.G0 = j
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[28])))
	ai = Fn2071(m, t, t)
	a = m.M
	a9 = t << 3
	if a9 == fp {
		goto bc
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+fs, aj+90960, a9)
bc:
	if t < 1 {
		goto bd
	}
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = 90960
	al = ft
	am = fu
be:
	cw = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if cw&-8796093022208 != -1618481116086272 {
		ba = am
		goto bf
	}
	fv = Fn2080(m, base.I32_wrap_i64(cw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(fv)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cx
	jt = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = jt
	Fn2077(m, ai, al, j)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = fw
bf:
	bb = al + 1
	if t != bb {
		ak = ak + 8
		al = bb
		am = ba
		goto be
	}
bd:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(ai)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jw
	Fn1003(m, b+4672, b+192, 1055448, b+176)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
bg:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jA
	Fn244(m, b+4672, l1, b+160, b+144)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jC
	Fn2110(m, b+4672, b+128, 86224, 1127160)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jE
	Fn1320(m, b+4672, b+112, b+96)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jG
	goto h
af:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	if 1 < uint64(v+-1) {
		goto bh
	}
	c2 = float64(0)
	if base.F64_gt(o, c2)|base.F64_lt(o, c2) == 1 {
		goto aq
	}
	goto l
bh:
	if v == 0 {
		goto l
	}
	goto ao
ap:
	aL = *(*float64)(unsafe.Add(a, uint32(ac)))
	if aw&-129 == 67 {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[0]))
		eF = *(*int32)(unsafe.Add(a, uint32(eE+base.I32_trunc_sat_f64_u(aL))))
		D = base.B2i32(eF != eD)
		goto k
	}
	if aw == 4 {
		D = base.F64_ne(aL, float64(0))
		goto k
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto k
as:
	Fn2001(m, 42, 72808)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2001(m, 42, 72808)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if eO == 0 {
		goto bi
	}
	ch = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ci
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	Fn1097(m, b+4672, b+608, b+592, -222109985, 1126872)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cj
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h8
	r = base.I32_wrap_i64(cj)
	switch r + -58 {
	case 0, 9:
		goto bj
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto L
	default:
	}
	if r != 195 {
		goto L
	}
bj:
	ck = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cl
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	Fn644(m, b+4672, b+576, b+560)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ic
bk:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if eT != 58 {
		goto bl
	}
	cq = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cr
	io = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn638(m, b+4672, b+448, b+432, -222109985, b+416, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = it
bm:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if eW != 58 {
		goto d
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iB
	k = b + 400
	eX = m.G0
	g = eX - 32
	m.G0 = g
	eY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eY != 58 {
		ae = k
		goto bn
	}
	iC = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g))) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = iF
	aW = g + 16
	Fn2090(m, aW, g)
	a = m.M
	ae = aW
bn:
	iG = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iH
	m.G0 = g + 32
	goto d
ar:
	if L == 0 {
		goto d
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h5
	ad = b + 624
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if ax != 1 {
		goto bo
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(ad)))
	c7 = float64(0)
	E = base.F64_gt(c6, c7) | base.F64_lt(c6, c7)
u:
	if E == 0 {
		goto d
	}
	goto G
bo:
	aN = *(*float64)(unsafe.Add(a, uint32(ad)))
	if ax&-129 == 67 {
		eL = 0
		eM = *(*int32)(unsafe.Add(a, _consts[0]))
		eN = *(*int32)(unsafe.Add(a, uint32(eM+base.I32_trunc_sat_f64_u(aN))))
		E = base.B2i32(eN != eL)
		goto u
	}
	if ax == 4 {
		E = base.F64_ne(aN, float64(0))
		goto u
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aN) != 0)
	goto u
L:
	if r < 6 {
		goto v
	}
	if r != 7 {
		goto bp
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(kd) == 0 {
		goto v
	}
bp:
	if r|128 == 195 {
		goto v
	}
	cm = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cn
	id = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	Fn660(m, b+4672, b+544, b+528)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ih
bq:
	co = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cp
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn897(m, b+4672, b+512, b+496)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = in
	goto bk
v:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ij
	goto bq
bl:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ix
	Fn727(m, b+4672, b+480, 86224, b+464, 1126944, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iz
	goto bm
H:
	if base.B2i32(ay != 1)|(aV^1) == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
		ke = *(*float64)(unsafe.Add(a, uint32(b)+2384))
		*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_add(ke, c1)
		goto I
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iU
	Fn611(m, b+4672, b+320, b+304)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iW
	goto I
au:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i6
	Fn727(m, b+4672, b+288, 86224, b+272, 1127088, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i8
	goto av
aw:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jc
	l = b + 208
	e7 = m.G0
	h = e7 - 32
	m.G0 = h
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e8 != 58 {
		af = l
		goto br
	}
	jd = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = jg
	aY = h + 16
	Fn2090(m, aY, h)
	a = m.M
	af = aY
br:
	jh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ji
	m.G0 = h + 32
	goto ax
a5:
	fe = Fn2003(m, a0, 72)
	a = m.M
	s = fe
	goto a6
a7:
	fk = Fn2003(m, a4, 7)
	a = m.M
	I = fk
	goto a8
a9:
	a7 = a5
	goto ba
bb:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a8)
	goto bg
O:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto P
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(e-(a+128)) < 131073 {
		goto b
	}
	Fn474(m, a+128)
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
	Fn2110(m, a+112, a+64, 4208, 1111176)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn2110(m, a+96, a+48, 88744, 1111248)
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
	Fn422(m, a+80, l1, a+32, a+16, a)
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
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = aa - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+496)) < 131073 {
		goto g
	}
	Fn474(m, b+496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn2110(m, b+2544, b+384, 88784, 1097352)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	O = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = O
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
	Fn2110(m, b+2544, b+368, 88688, 1097424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bC
	if B != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+f)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ag)
q:
	P = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = y + f
	h = base.I32_wrap_i64(o)
	aj = base.B2i32(h != 72)
	c = float64(0)
s:
	if h != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ak)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = c
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aT != E {
		goto v
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_lt(c, bD) != 0 {
		goto i
	}
w:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	Fn2110(m, b+2544, b+256, 88744, 1098216)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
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
	Fn422(m, b+2544, l1, b+240, b+224, b+208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2560
	return
a:
	return
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	Fn1308(m, b+448, b+352)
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
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	ai = Fn2093(m, b+336, b+320)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto h
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn1308(m, b+464, b+304)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto u
i:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = t
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2110(m, b+2544, b+80, 88688, 1097496)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	if I != 1 {
		goto b
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bG, float64(1)) != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn2110(m, b+2544, b+64, 88544, 1097568)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	if 1 < uint64(r+-1) {
		goto C
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto b
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn279(m, b+2544, b, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(J+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto b
	}
n:
	c = base.F64_add(c, float64(1))
	goto s
v:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	am = Fn2105(m, b+288, b+272)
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
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn697(m, b+2544, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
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
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn1301(m, b+416, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(f)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn1095(m, b+2544, b+96, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	q = a0
	t = bF
	goto l
B:
	if e&4398046511104 == 0 {
		goto H
	}
	A = b + 2544
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2544))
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
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	Fn1301(m, b+2544, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	goto d
C:
	if r == 0 {
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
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
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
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
	l = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	br = *(*int64)(unsafe.Add(a, uint32(b)+2544))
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
		aC = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var em, b, en, eo, ep, eq, er, es, et, eu, ev, ah, ew, ex, ey, D int32
	var ez, eA, eB, eC, eD, eE, ai, eF, eG, eH, E, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, bi, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bj, eZ, aj int32
	var e0, e1, e2, F, e3, e4, e5, e6, ak, e7, e8, e9, G, al, fa, bk int32
	var fb, fc, fd, bl, fe, bm, ff, fg, fh, fi, fj, bn, fk, am, fl, fm int32
	var fn, H, fo, fp, bo, bp, bq, an, I, fq, fr, fs, x, J, br, ft int32
	var bs, fu, ao, bt, bu, fv, fw, bv, fx, fy, fz, fA, fB, ap, fC, fD int32
	var fE, K, fF, fG, fH, fI, bw, bx, by, aq, L, fJ, fK, fL, y, N int32
	var bz, fM, bA, fN, ar, bB, bC, fO, fP, bD, fQ, fR, fS, fT, fU, fV int32
	var fW, as, fX, fY, fZ, O, f0, f1, bE, f2, bF, f3, f4, at, f5, f6 int32
	var f7, P, f8, f9, ga, bG, bH, bI, au, Q, gb, gc, gd, z, R, bJ int32
	var ge, bK, gf, av, bL, bM, gg, gh, bN, gi, gj, gk, gl, gm, bO, gn int32
	var gp, gq, gr, aw, gs, gt, gu, S, gv, gw, gx, gy, gz, gA, bP, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, bQ, gN, gO, ax, gP int32
	var gQ, gR, T, gS, ay, gT, gU, gV, U, gW, gX, gY, gZ, A, u, g0 int32
	var j, bR, bS, g1, V, g2, g3, B, v, g4, k, bT, bU, g5, W, g6 int32
	var C, w, g7, l, bV, bW, g8, X, g9, ha, hb, hc, hd, az, Y, he int32
	var bX, hf, hg, hh, hi, bY, r, f, bZ, aA, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, b0, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, b1, hL, hM, hN, hO, hP int32
	var c, hQ, hR, hS, hT, hU, hV, hW, b2, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, aB, h7, h8, aC, h9, ia, ib, ic, id, ie, b3, ig, ih int64
	var ii, ij, ik, b4, il, im, in, io, b5, ip, iq, aD, ir, is, aE, it int64
	var iu, iv, iw, ix, iy, iz, iA, b6, iB, iC, iD, iE, iF, b7, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, b8, iT, iU, iV, iW int64
	var iX, b9, iY, iZ, i0, i1, i2, i3, i4, i5, ca, i6, i7, i8, i9, ja int64
	var jb, cb, jc, cc, cd, jd, je, jf, jg, ce, jh, s, ji, jj, aF, jk int64
	var jl, jm, jn, jo, jp, jq, jr, aG, js, jt, aH, ju, jv, jw, jx, jy int64
	var jz, cf, n, jA, jB, jC, jD, jE, jF, jG, cg, jH, jI, jJ, jK, jL int64
	var jM, aI, jN, jO, aJ, jP, jQ, ch, jR, jS, jT, ci, cj, ck, cl, cm int64
	var Z, cn, co, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int64
	var aK, cp, j7, j8, aL, j9, ka, aM, kb, kc, kd, ke, cq, cr, cs, ct int64
	var cu, cv, cw, aa, cx, o, cy, cz, cA, kf, cB, cC, d, kg, kh, ki int64
	var kj, aN, cD, p, kk, kl, km, kn, ko, kp, kq, aO, kr, ks, aP, kt int64
	var ku, kv, kw, cE, cF, cG, cH, cI, ab, cJ, cK, kx, ky, kz, cL, cM int64
	var cN, cO, kA, kB, kC, kD, kE, kF, cP, kG, kH, kI, cQ, cR, kJ, kK int64
	var cS, cT, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, cU, kV, kW, aQ int64
	var kX, kY, kZ, k0, k1, k2, k3, cV, k4, k5, k6, k7, k8, k9, cW, cX int64
	var cY, la, lb, lc, ld, le, lf, lg, lh, li, cZ, lj, lk, ll, lm, ln int64
	var c0, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var c1, lD, lE, lF, lG, lH, lI, lJ, c2, lK, lL, aR, lM, lN, lO, aS int64
	var lP, lQ, lR, c3, aT, lS, lT, lU, aU, lV, lW, lX, lY, lZ, l9, ma int64
	var mb, mc, aV, c4, md, me, c5, c6, c7, c8, c9, mf, mg, mh, mi, mj int64
	var mk, ml, da, db, mm, mn, aW, aX, dc, dd, de, mo, mp, mq, mr, ms int64
	var mt, mu, df, dg, dh, di, mv, mw, dj, mx, my, mz, mA, mB, dk, dl int64
	var mC, mD, dm, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, dn, t, do int64
	var dp, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, e, ac int64
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, dq, nr, ns, nt, nu, nv int64
	var nw, dr, nx, ny, nz, nA, nB, nC, nD, nE, ds, nF, nG, nH, nI, nJ int64
	var nK, dt, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, du, nX int64
	var nY, nZ, n0, n1, n2, dv, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, dw int64
	var og, oh, oi, aY, dx, dy, dz, aZ, oj, ok, ol, om, a0, dA, dB, dC float64
	var a1, on, oo, op, oq, or, os, ot, ou, ov, ow, dD, ox, ad, dE, dF float64
	var dG, dH, a2, dI, oy, oz, a3, oA, ae, dJ, a4, dK, dL, dM, a5, dN float64
	var af, dO, oB, dP, oC, dQ, ag, dR, oD, oE, dS, a6, dT, dU, dV, a7 float64
	var g, oF, a8, dW, dX, dY, a9, h, dZ, d0, ba, bb, d1, bc, d2, d3 float64
	var d4, bd, i, oG, be, d5, d6, d7, d8, d9, bf, oH, oI, oJ, oK, oL float64
	var ea, oM, oN, eb, ec, ed, ee, bg, oO, ef, eg, eh, ei, bh, oP, oQ float64
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, q, o4, o5 float64
	var o6, o7, ej, ek, el, o8, o9 float64
	_ = he
	em = m.G0
	b = em - 5584
	m.G0 = b
	if 33030144 <= uint32(b+3520) {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(en-(b+3520)) < 131073 {
		goto E
	}
	Fn474(m, b+3520)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
E:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	ep = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ep != 7 {
		goto ah
	}
	og = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(og) == 0 {
		goto d
	}
ah:
	hQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hR
	Fn2110(m, b+3504, b+2784, 88688, 1097136)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if er != 1 {
		goto ai
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = hT
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_add(oh, float64(-1))
	hW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hW
	b2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = b2
	if base.I32_wrap_i64(b2) == 0 {
		goto ak
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h0
	Fn727(m, b+5568, b+2752, 88688, b+2736, 1097208, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.F64_ne(oi, float64(0)) != 0 {
		goto al
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h4
	Fn281(m, b+5568, l2, b+2656, b+2640)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
d:
	id = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ie
	Fn2110(m, b+5568, b+2624, 88832, 1098288)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oj
	if base.I32_wrap_i64(b3) != 1 {
		goto am
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ih
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	ok = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_add(ok, float64(-1))
	ik = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ik
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b4
	if base.I32_wrap_i64(b4) == 0 {
		goto ao
	}
	il = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = io
	Fn727(m, b+3472, b+2592, 88832, b+2576, 1098360, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if b5 != 7 {
		goto F
	}
	ol = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(ol) != 0 {
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if eD != 7 {
		goto ap
	}
	om = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(om) == 0 {
		goto f
	}
ap:
	ip = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iq
	Fn2110(m, b+5568, b+352, 88544, 1098432)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a0
	if 1 < uint64(aD+-1) {
		goto aq
	}
	dA = float64(0)
	if base.F64_gt(a0, dA)|base.F64_lt(a0, dA) == 1 {
		goto G
	}
f:
	iz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iA
	Fn2110(m, b+5568, b+112, 88016, 1098648)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oo
	if base.I32_wrap_i64(b6) != 1 {
		goto ar
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iC
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	op = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_add(op, float64(-1))
	iF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iF
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b7
	if base.I32_wrap_i64(b7) == 0 {
		goto at
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iJ
	Fn727(m, b+5568, b+80, 88016, b+64, 1098720, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iN
	Fn2110(m, b+5568, b+48, 88016, 1098792)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 2
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bi = base.B2i32(iO == 1) & base.F64_eq(oq, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(bi)
	if bi != 1 {
		goto b
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iQ
	Fn287(m, b+5568, l2, b+32)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
b:
	n9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oa
	Fn2110(m, b+5568, b+16, 88832, 1110384)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 2
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	b1 = base.B2i32(ob == 1) & base.F64_eq(o9, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(b1)
	if b1 != 1 {
		goto au
	}
	oc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = od
	Fn288(m, b+5568, l2, b)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
au:
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hM == 0 {
		goto av
	}
	oe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
aw:
	m.G0 = b + 5584
	return
a:
	return
ax:
	Fn2001(m, 42, 72808)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2001(m, 42, 72808)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn2001(m, 42, 72808)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	kp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kq
	Fn2110(m, b+5568, b+2256, 88544, 1106424)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bc
	if 1 < uint64(aO+-1) {
		goto aA
	}
	d2 = float64(0)
	if base.F64_gt(bc, d2)|base.F64_lt(bc, d2) == 1 {
		goto H
	}
h:
	kE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kF
	Fn2110(m, b+5568, b+2096, 73776, 1106568)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cP
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = kG
	if cP != 1 {
		goto I
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if base.F64_ne(oG, float64(1)) != 0 {
		goto I
	}
	kH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kI
	Fn2110(m, b+5568, b+2080, 88680, 1106640)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cQ
	*(*float64)(unsafe.Add(a, uint32(l7))) = be
	cR = cQ & 4294967295
	if cR == 7 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4607182418800017408
aC:
	kJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kK
	Fn2110(m, b+5568, b+2064, 88744, 1106712)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cS
	kL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kM
	Fn2110(m, b+3360, b+2048, 88800, 1106784)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kQ
	Fn411(m, b+3408, l2, b+2032, b+2016)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
aD:
	kR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kU
	Fn279(m, b+3392, b, b+2000, b+1984)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(cU+-1) {
		goto aE
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto j
	}
J:
	lH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lI
	Fn2110(m, b+5568, b+1632, 88016, 1107720)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lJ
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	oM = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bQ = base.B2i32(c2 == 1) & base.F64_eq(oM, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bQ)
	if bQ != 1 {
		goto aF
	}
	lK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lL
	Fn2110(m, b+3344, b+1616, 88856, 1107792)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	gO = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(base.B2i32(gO == 7) & base.B2i32(base.I32_trunc_sat_f64_u(oN) == 0))
aF:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aR
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lM
	if 1 < uint64(aR+-1) {
		goto aG
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) == 1 {
		goto K
	}
k:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aT
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lS
	if 1 < uint64(aT+-1) {
		goto aH
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto L
	}
	goto b
M:
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[31]))
	bE = Fn1981(m, f0, 6)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = bE + f2
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bF))) = f1 + 308
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bE)
	cD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cD
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = p
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ko
	Fn54(m, b+5568, b+2336, l2, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto g
N:
	d1 = float64(0)
	if base.F64_gt(bb, d1)|base.F64_lt(bb, d1) != 1 {
		goto g
	}
	goto M
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = s
	if uint64(s+-1) < 2 {
		bb = ad
		goto N
	}
	if s == 0 {
		goto g
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kj
	as = b + 2352
	aN = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if aN != 1 {
		goto aI
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(as)))
	d0 = float64(0)
	O = base.F64_gt(dZ, d0) | base.F64_lt(dZ, d0)
m:
	if O != 0 {
		goto M
	}
	goto g
aJ:
	Fn2001(m, 42, 72808)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2001(m, 42, 72808)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn2001(m, 42, 72808)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2001(m, 42, 72808)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = 72
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[23]))))
	aq = bx * 12
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[24])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
	if uint32(fJ) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[24]))) = L + by
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(L)>>4)))) = uint8(bw)
	y = L
aN:
	N = fI + y
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	cq = 4645550976562888704
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	bz = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(bz)))
	cs = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto n
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aO
	}
	cu = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cu) {
		goto aP
	}
	cv = cu
aQ:
	aa = cv
P:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = fP + y
	*(*int32)(unsafe.Add(a, uint32(bD))) = 1
	if aa == 0 {
		goto aR
	}
	cx = aa
aS:
	*(*int64)(unsafe.Add(a, uint32(bD+fO)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = o
	cy = 4645550976562888704
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cy
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(y)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kf
	Fn240(m, b+5568, b+288, b+272, b+256, b+240)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cC
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn751(m, b+3104, b+224, b+208, b+192, b+176)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kh
	Fn1999(m, b+160)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn2001(m, 42, 72808)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2001(m, 42, 72808)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hV
	Fn749(m, b+5568, b+2768)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aj
al:
	h5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h6
	Fn2110(m, b+3456, b+2720, 88816, 1097280)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aY
	if 1 < uint64(aB+-1) {
		goto aT
	}
	dx = float64(0)
	if base.F64_gt(aY, dx)|base.F64_lt(aY, dx) != 1 {
		goto d
	}
aU:
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ic
	Fn282(m, b+5568, l2, b+2688, b+2672)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto d
aT:
	if aB == 0 {
		goto d
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h8
	ah = b + 2704
	aC = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if aC != 1 {
		goto aV
	}
	dy = *(*float64)(unsafe.Add(a, uint32(ah)))
	dz = float64(0)
	D = base.F64_gt(dy, dz) | base.F64_lt(dy, dz)
o:
	if D == 0 {
		goto d
	}
	goto aU
aV:
	aZ = *(*float64)(unsafe.Add(a, uint32(ah)))
	if aC&-129 == 67 {
		ew = 0
		ex = *(*int32)(unsafe.Add(a, _consts[0]))
		ey = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(aZ))))
		D = base.B2i32(ey != ew)
		goto o
	}
	if aC == 4 {
		D = base.F64_ne(aZ, float64(0))
		goto o
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto o
am:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ij
	Fn749(m, b+3200, b+2608)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto an
F:
	iR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iS
	Fn2110(m, b+5568, b+2560, 88688, 1104768)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = or
	if base.I32_wrap_i64(b8) != 1 {
		goto aW
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iU
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 1
	os = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_add(os, float64(-1))
	iX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iX
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b9
	if base.I32_wrap_i64(b9) == 0 {
		goto aK
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i1
	Fn727(m, b+5568, b+2528, 88688, b+2512, 1104840, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i5
	Fn2110(m, b+5568, b+2496, 73776, 1104912)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ca
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = i6
	if ca != 1 {
		goto aY
	}
	ot = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.F64_eq(ot, float64(4)) != 0 {
		goto b
	}
aY:
	i7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i8
	Fn2110(m, b+3488, b+2480, 88688, 1104984)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if i9 != 1 {
		goto Q
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.F64_ne(ou, float64(0)) != 0 {
		goto Q
	}
	ja = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jb
	Fn2110(m, b+5568, b+2464, 73776, 1105056)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jc
	if cb != 1 {
		goto R
	}
	ov = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if base.F64_ne(ov, float64(0)) != 0 {
		goto R
	}
	if b5 == 0 {
		goto aJ
	}
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cc
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cd
	jd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	je = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jd
	Fn727(m, b+5568, b+2448, 73776, b+2432, 1105128, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
R:
	eY = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if eY != 7 {
		goto S
	}
	ow = *(*float64)(unsafe.Add(a, uint32(l8)))
	bj = base.I32_trunc_sat_f64_u(ow)
	if bj != 0 {
		goto S
	}
	if bj != 0 {
		goto aZ
	}
	dD = float64(0)
a0:
	s = 2
	ad = dD
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = s
	if 1 < uint64(s+-1) {
		goto a2
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto T
	}
	goto l
G:
	it = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iu
	Fn2110(m, b+5568, b+320, 88040, 1098504)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if eJ != 7 {
		goto O
	}
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(on) != 0 {
		goto O
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if eK == 0 {
		goto aL
	}
	iv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iy
	Fn727(m, b+5568, b+144, 88040, b+128, 1098576, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto f
aq:
	if aD == 0 {
		goto f
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = is
	ai = b + 336
	aE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aE != 1 {
		goto a3
	}
	dB = *(*float64)(unsafe.Add(a, uint32(ai)))
	dC = float64(0)
	E = base.F64_gt(dB, dC) | base.F64_lt(dB, dC)
p:
	if E == 0 {
		goto f
	}
	goto G
a3:
	a1 = *(*float64)(unsafe.Add(a, uint32(ai)))
	if aE&-129 == 67 {
		eF = 0
		eG = *(*int32)(unsafe.Add(a, _consts[0]))
		eH = *(*int32)(unsafe.Add(a, uint32(eG+base.I32_trunc_sat_f64_u(a1))))
		E = base.B2i32(eH != eF)
		goto p
	}
	if aE == 4 {
		E = base.F64_ne(a1, float64(0))
		goto p
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0)
	goto p
ar:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iE
	Fn749(m, b+3200, b+96)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto as
aW:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iW
	Fn749(m, b+3200, b+2544)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aX
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	e5 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	oA = *(*float64)(unsafe.Add(a, uint32(l8)))
	ae = base.F64_convert_i32_u(base.B2i32(e5 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(oA) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ae
	dJ = float64(0)
	if base.F64_gt(ae, dJ)|base.F64_lt(ae, dJ) != 0 {
		af = ae
		goto a4
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jr
	Fn2110(m, b+5568, b+768, 88544, 1109808)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a4
	if 1 < uint64(aG+-1) {
		goto a5
	}
	dK = float64(0)
	al = base.F64_gt(a4, dK) | base.F64_lt(a4, dK) ^ 1
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 2
	dN = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = dN
	af = dN
a4:
	dO = float64(0)
	if base.F64_gt(af, dO)|base.F64_lt(af, dO) != 0 {
		ag = af
		goto V
	}
	ju = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jv
	Fn2110(m, b+5568, b+736, 73776, 1109880)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 2
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bk = base.B2i32(jw != 1) | base.F64_ne(oB, float64(1))
	dP = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = dP
	if bk != 1 {
		ag = dP
		goto V
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jy
	Fn2110(m, b+5568, b+720, 73776, 1109952)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 2
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	oC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	dQ = base.F64_convert_i32_u(base.B2i32(jz != 1) | base.F64_ne(oC, float64(3)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = dQ
	ag = dQ
V:
	dR = float64(0)
	if base.F64_gt(ag, dR)|base.F64_lt(ag, dR) != 0 {
		goto c
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[31]))
	bl = Fn1981(m, fc, 6)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = bl + fe
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bm))) = fd + 308
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bl)
	cf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cf
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jE
	Fn54(m, b+5568, b+704, l2, b+688, b+672, b+656, b+640)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jG
	Fn2110(m, b+5568, b+624, 89400, 1110024)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cg
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jH
	if base.I32_wrap_i64(cg) != 72 {
		goto a6
	}
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+base.I32_trunc_sat_f64_u(oD))))
	bn = 1
	dS = base.F64_convert_i32_u(fi)
a7:
	if bn == 0 {
		goto c
	}
	if base.F64_ne(dS, float64(1)) != 0 {
		goto c
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jM
	Fn2110(m, b+5568, b+592, 88544, 1110096)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a6
	if 1 < uint64(aI+-1) {
		goto a8
	}
	dT = float64(0)
	if base.F64_gt(a6, dT)|base.F64_lt(a6, dT) == 1 {
		goto W
	}
c:
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j6
	Fn2110(m, b+5568, b+432, 88680, 1110240)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aK
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cp
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l6))) = cp
	if base.I32_wrap_i64(aK) != 7 {
		goto a9
	}
	oF = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(oF) == 0 {
		goto b
	}
a9:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j8
	Fn2110(m, b+5568, b+416, 88816, 1110312)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a8
	if 1 < uint64(aL+-1) {
		goto ba
	}
	dW = float64(0)
	if base.F64_gt(a8, dW)|base.F64_lt(a8, dW) == 1 {
		goto X
	}
	goto b
S:
	jf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jg
	Fn2110(m, b+5568, b+2416, 88544, 1105200)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ce
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jh
	ox = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	s = ce
	ad = ox
	goto a1
aZ:
	dD = float64(1)
	goto a0
T:
	jk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jl
	Fn2110(m, b+5568, b+2384, 73776, 1105272)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if jm != 1 {
		goto bb
	}
	dI = float64(1)
	oy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.F64_eq(oy, dI) != 0 {
		a3 = dI
		goto bc
	}
bb:
	jn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jo
	Fn2110(m, b+5568, b+2368, 73776, 1105344)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	a3 = base.F64_convert_i32_u(base.B2i32(jp == 1) & base.F64_eq(oz, float64(3)))
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = a3
	bb = a3
	goto N
a2:
	if s == 0 {
		goto l
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jj
	aj = b + 2400
	aF = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if aF != 1 {
		goto bd
	}
	dG = *(*float64)(unsafe.Add(a, uint32(aj)))
	dH = float64(0)
	F = base.F64_gt(dG, dH) | base.F64_lt(dG, dH)
q:
	if F == 0 {
		goto l
	}
	goto T
bd:
	a2 = *(*float64)(unsafe.Add(a, uint32(aj)))
	if aF&-129 == 67 {
		e0 = 0
		e1 = *(*int32)(unsafe.Add(a, _consts[0]))
		e2 = *(*int32)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(a2))))
		F = base.B2i32(e2 != e0)
		goto q
	}
	if aF == 4 {
		F = base.F64_ne(a2, float64(0))
		goto q
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)
	goto q
a5:
	if base.B2i32(aG == 0) != 0 {
		al = 1
		goto U
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jt
	ak = b + 752
	aH = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if aH != 1 {
		goto be
	}
	dL = *(*float64)(unsafe.Add(a, uint32(ak)))
	dM = float64(0)
	G = base.F64_gt(dL, dM) | base.F64_lt(dL, dM)
r:
	al = base.B2i32(G == 0)
	goto U
be:
	a5 = *(*float64)(unsafe.Add(a, uint32(ak)))
	if aH&-129 == 67 {
		e7 = 0
		e8 = *(*int32)(unsafe.Add(a, _consts[0]))
		e9 = *(*int32)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(a5))))
		G = base.B2i32(e9 != e7)
		goto r
	}
	if aH == 4 {
		G = base.F64_ne(a5, float64(0))
		goto r
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(a5) != 0)
	goto r
a6:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jJ
	Fn1308(m, b+5568, b+608)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bn = base.B2i32(jK == 1)
	dS = oE
	goto a7
W:
	jP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jQ
	Fn2110(m, b+5568, b+560, 89672, 1110168)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ch
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jR
	if base.I32_wrap_i64(ch) != 72 {
		goto bf
	}
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bp = 72
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[23]))))
	an = bo * 12
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	fq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25])))
	if uint32(fq) <= uint32(I) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24]))) = I + bq
	fr = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(I)>>4)))) = uint8(bp)
	x = I
bh:
	J = fp + x
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	jS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jT
	br = b + 480
	g = *(*float64)(unsafe.Add(a, uint32(br)))
	ci = *(*int64)(unsafe.Add(a, uint32(br)+8))
	cj = ci + -1
	if 3 < uint64(cj) {
		goto s
	}
	switch base.I32_wrap_i64(cj) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bi
	}
	ck = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ck) {
		goto bj
	}
	cl = ck
bk:
	Z = cl
Y:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = fw + x
	*(*int32)(unsafe.Add(a, uint32(bv))) = 1
	if Z == 0 {
		goto bl
	}
	cn = Z
bm:
	*(*int64)(unsafe.Add(a, uint32(bv+fv)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(x)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jW
	Fn669(m, b+5568, b+464, b+448)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto c
a8:
	if aI == 0 {
		goto c
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jO
	am = b + 576
	aJ = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aJ != 1 {
		goto bn
	}
	dU = *(*float64)(unsafe.Add(a, uint32(am)))
	dV = float64(0)
	H = base.F64_gt(dU, dV) | base.F64_lt(dU, dV)
t:
	if H == 0 {
		goto c
	}
	goto W
bn:
	a7 = *(*float64)(unsafe.Add(a, uint32(am)))
	if aJ&-129 == 67 {
		fl = 0
		fm = *(*int32)(unsafe.Add(a, _consts[0]))
		fn = *(*int32)(unsafe.Add(a, uint32(fm+base.I32_trunc_sat_f64_u(a7))))
		H = base.B2i32(fn != fl)
		goto t
	}
	if aJ == 4 {
		H = base.F64_ne(a7, float64(0))
		goto t
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto t
bf:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jY
	Fn2110(m, b+3216, b+544, 108584, 1254960)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j4
	Fn1300(m, b+5568, b+528, b+512, b+496)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto c
bg:
	fs = Fn2003(m, bq, bp)
	a = m.M
	x = fs
	goto bh
s:
	Z = ci<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto Y
bi:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto s
	}
bo:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bp:
	Z = base.I64_extend_i32_u(bu) | -2212217395085312
	goto Y
bj:
	cl = 9221120237041090560
	goto bk
Z:
	ft = 0
	bs = Fn1981(m, ft, 4)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bs + fu
	cm = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(g, float64(0))
	if uint64(cm) < 4294967296 {
		goto bq
	}
	bt = 2
br:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bt
	bu = bs
	goto bp
bq:
	bt = 1
	goto br
bl:
	cn = -2243003720663040
	goto bm
X:
	kb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ke
	Fn282(m, b+5568, l2, b+384, b+368)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
ba:
	if aL == 0 {
		goto b
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ka
	ap = b + 400
	aM = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aM != 1 {
		goto bs
	}
	dX = *(*float64)(unsafe.Add(a, uint32(ap)))
	dY = float64(0)
	K = base.F64_gt(dX, dY) | base.F64_lt(dX, dY)
u:
	if K == 0 {
		goto b
	}
	goto X
bs:
	a9 = *(*float64)(unsafe.Add(a, uint32(ap)))
	if aM&-129 == 67 {
		fC = 0
		fD = *(*int32)(unsafe.Add(a, _consts[0]))
		fE = *(*int32)(unsafe.Add(a, uint32(fD+base.I32_trunc_sat_f64_u(a9))))
		K = base.B2i32(fE != fC)
		goto u
	}
	if aM == 4 {
		K = base.F64_ne(a9, float64(0))
		goto u
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(a9) != 0)
	goto u
aM:
	fL = Fn2003(m, by, bw)
	a = m.M
	y = fL
	goto aN
n:
	aa = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto P
aO:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
bt:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	bC = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bu:
	aa = base.I64_extend_i32_u(bC) | -2212217395085312
	goto P
aP:
	cv = 9221120237041090560
	goto aQ
aa:
	fM = 0
	bA = Fn1981(m, fM, 4)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bA + fN
	cw = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(h, float64(0))
	if uint64(cw) < 4294967296 {
		goto bv
	}
	bB = 2
bw:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bB
	bC = bA
	goto bu
bv:
	bB = 1
	goto bw
aR:
	cx = -2243003720663040
	goto aS
aI:
	ba = *(*float64)(unsafe.Add(a, uint32(as)))
	if aN&-129 == 67 {
		fX = 0
		fY = *(*int32)(unsafe.Add(a, _consts[0]))
		fZ = *(*int32)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(ba))))
		O = base.B2i32(fZ != fX)
		goto m
	}
	if aN == 4 {
		O = base.F64_ne(ba, float64(0))
		goto m
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto m
H:
	kt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ku
	Fn2110(m, b+3424, b+2224, 89456, 1106496)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if f9 != 72 {
		goto bx
	}
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bH = 72
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[23]))))
	au = bG * 12
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	if uint32(gb) <= uint32(Q) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24]))) = Q + bI
	gc = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(Q)>>4)))) = uint8(bH)
	z = Q
bz:
	R = ga + z
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	kv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kw
	bJ = b + 2144
	i = *(*float64)(unsafe.Add(a, uint32(bJ)))
	cE = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto v
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bA
	}
	cG = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cG) {
		goto bB
	}
	cH = cG
bC:
	ab = cH
ab:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = gh + z
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1
	if ab == 0 {
		goto bD
	}
	cJ = ab
bE:
	*(*int64)(unsafe.Add(a, uint32(bN+gg)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(z)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cK
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kz
	Fn669(m, b+5568, b+2128, b+2112)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto h
aA:
	if aO == 0 {
		goto h
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ks
	at = b + 2240
	aP = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aP != 1 {
		goto bF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(at)))
	d4 = float64(0)
	P = base.F64_gt(d3, d4) | base.F64_lt(d3, d4)
w:
	if P == 0 {
		goto h
	}
	goto H
bF:
	bd = *(*float64)(unsafe.Add(a, uint32(at)))
	if aP&-129 == 67 {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[0]))
		f7 = *(*int32)(unsafe.Add(a, uint32(f6+base.I32_trunc_sat_f64_u(bd))))
		P = base.B2i32(f7 != f5)
		goto w
	}
	if aP == 4 {
		P = base.F64_ne(bd, float64(0))
		goto w
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0)
	goto w
bx:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cL
	Fn2110(m, b+3392, b+2208, 108584, 1254744)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cN
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kD
	Fn1300(m, b+5568, b+2192, b+2176, b+2160)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto h
by:
	gd = Fn2003(m, bI, bH)
	a = m.M
	z = gd
	goto bz
v:
	ab = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto ab
bA:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto v
	}
bG:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bH:
	ab = base.I64_extend_i32_u(bM) | -2212217395085312
	goto ab
bB:
	cH = 9221120237041090560
	goto bC
ac:
	ge = 0
	bK = Fn1981(m, ge, 4)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	av = bK + gf
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(i, float64(0))
	if uint64(cI) < 4294967296 {
		goto bI
	}
	bL = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bL
	bM = bK
	goto bH
bI:
	bL = 1
	goto bJ
bD:
	cJ = -2243003720663040
	goto bE
e:
	np = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nq
	Fn2110(m, b+5568, b+1264, 88832, 1109376)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nr
	if base.I32_wrap_i64(dq) != 1 {
		goto bK
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nt
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_add(o6, float64(1))
	nw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nw
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dr
	if base.I32_wrap_i64(dr) == 0 {
		goto az
	}
	nx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nA
	Fn727(m, b+5568, b+1232, 88832, b+1216, 1109448, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = nE
	Fn2110(m, b+5568, b+1200, 88688, 1109520)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ds
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nF
	if base.I32_wrap_i64(ds) != 1 {
		goto bM
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nH
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_add(o7, float64(-1))
	nK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nK
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dt
	if base.I32_wrap_i64(dt) == 0 {
		goto ay
	}
	nL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nO
	Fn727(m, b+5568, b+1168, 88688, b+1152, 1109592, 1)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 2
	ej = float64(0)
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.F64_eq(ek, ej) != 0 {
		goto bO
	}
	el = ej
bP:
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = el
	if base.F64_ne(ek, float64(0)) != 0 {
		goto bQ
	}
	nR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nU
	Fn281(m, b+5568, l2, b+1136, b+1120)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
bQ:
	nV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nW
	Fn2110(m, b+5568, b+1104, 88832, 1109664)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = du
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nX
	if base.I32_wrap_i64(du) != 1 {
		goto bR
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nZ
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_add(o8, float64(-1))
	n2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = n2
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dv
	if base.I32_wrap_i64(dv) == 0 {
		goto ax
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n6
	Fn727(m, b+5568, b+1072, 88832, b+1056, 1109736, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = n8
	goto b
bT:
	Fn2001(m, 42, 72808)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn2001(m, 42, 72808)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn2001(m, 42, 72808)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn2001(m, 42, 72808)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = l9
	Fn2110(m, b+5568, b+1536, 73776, 1107936)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if ma != 1 {
		goto b
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.F64_ne(oP, float64(5)) != 0 {
		goto b
	}
	mb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mc
	Fn2110(m, b+5568, b+1520, 88680, 1108008)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aV
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c4
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l6))) = c4
	if base.I32_wrap_i64(aV) != 7 {
		goto bX
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(oQ) == 0 {
		goto b
	}
bX:
	md = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = me
	Fn2110(m, b+5568, b+1504, 88856, 1108080)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c7
	c8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c5
	A = b + 1488
	u = b + 1472
	g0 = m.G0
	j = g0 - 32
	m.G0 = j
	c9 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if c9 != 1 {
		goto bY
	}
	mf = *(*int64)(unsafe.Add(a, uint32(u)+8))
	oR = *(*float64)(unsafe.Add(a, uint32(A)))
	oS = *(*float64)(unsafe.Add(a, uint32(u)))
	V = base.B2i32(mf == 1) & base.F64_eq(oR, oS)
x:
	m.G0 = j + 32
	if V != 0 {
		goto e
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ml
	Fn2110(m, b+5568, b+1456, 88856, 1108152)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = db
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l7))) = db
	mm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mn
	Fn2110(m, b+5568, b+1440, 4208, 1108224)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aX
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dc
	dd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aW
	B = b + 1424
	v = b + 1408
	g4 = m.G0
	k = g4 - 32
	m.G0 = k
	de = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if de != 1 {
		goto bZ
	}
	mo = *(*int64)(unsafe.Add(a, uint32(v)+8))
	oV = *(*float64)(unsafe.Add(a, uint32(B)))
	oW = *(*float64)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(mo == 1) & base.F64_eq(oV, oW)
y:
	m.G0 = k + 32
	if W != 0 {
		goto e
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mu
	Fn2110(m, b+5568, b+1392, 88784, 1108296)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dg
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(l8))) = dg
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dh
	di = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dh
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mw
	C = b + 1376
	w = b + 1360
	g7 = m.G0
	l = g7 - 32
	m.G0 = l
	dj = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if dj != 1 {
		goto b0
	}
	mx = *(*int64)(unsafe.Add(a, uint32(w)+8))
	oZ = *(*float64)(unsafe.Add(a, uint32(C)))
	o0 = *(*float64)(unsafe.Add(a, uint32(w)))
	X = base.B2i32(mx == 1) & base.F64_eq(oZ, o0)
z:
	m.G0 = l + 32
	if X != 0 {
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+3256))
	if g9 == 0 {
		goto bT
	}
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dk
	dl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dl
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dl
	Fn727(m, b+5568, b+1344, 88784, b+1328, 1108368, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[31]))
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	o3 = *(*float64)(unsafe.Add(a, uint32(l8)))
	az = base.I32_trunc_sat_f64_u(o3)
	Y = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	he = base.B2i32(Y != 72)
	q = float64(0)
	bX = hb
b1:
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = q
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dm
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mE
	if Y != 72 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	hf = *(*int32)(unsafe.Add(a, uint32(hd+az)))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(hf)
b3:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if mJ != 1 {
		goto b4
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	if base.F64_lt(q, o4) != 0 {
		goto ad
	}
	goto e
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	bO = base.I32_trunc_sat_f64_u(be)
	if bO != 0 {
		goto b5
	}
	d5 = float64(0)
b6:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = d5
	if bO == 0 {
		goto aD
	}
	goto aC
b5:
	d5 = float64(1)
	goto b6
j:
	kX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kY
	Fn2110(m, b+3376, b+1952, 88832, 1106856)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if gw != 1 {
		goto b7
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k0
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_add(oH, float64(1))
	k3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = k3
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cV
	if base.I32_wrap_i64(cV) == 0 {
		goto bW
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k7
	Fn727(m, b+3328, b+1920, 88832, b+1904, 1106928, 1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k9
	Fn2110(m, b+5568, b+1888, 89480, 1107000)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(l2)
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = gA + l2
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+3248)))
	oI = *(*float64)(unsafe.Add(a, uint32(bP)+3240))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cY
	la = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lc
	Fn1321(m, b+5568, b+1872, b+1856, b+1840)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = le
	Fn2110(m, b+3312, b+1824, 89480, 1107360)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lg
	Fn1322(m, b+5568, b+1808)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if cR != 7 {
		goto b9
	}
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto ae
	}
b9:
	lh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = li
	Fn2110(m, b+5568, b+1792, 88688, 1107432)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = oJ
	if base.I32_wrap_i64(cZ) != 1 {
		goto ca
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lk
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_add(oK, float64(-1))
	ln = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ln
	c0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c0
	if base.I32_wrap_i64(c0) == 0 {
		goto bV
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lr
	Fn727(m, b+3264, b+1760, 88688, b+1744, 1107504, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	oL = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.F64_ne(oL, float64(0)) != 0 {
		goto ae
	}
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lv
	Fn281(m, b+5568, l2, b+1728, b+1712)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
ae:
	lw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lx
	Fn2110(m, b+3296, b+1696, 88832, 1107576)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if gJ != 1 {
		goto cc
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lz
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	ea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_add(ea, float64(-1))
	lC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lC
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c1
	if base.I32_wrap_i64(c1) == 0 {
		goto bU
	}
	lD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lG
	Fn727(m, b+5568, b+1664, 88832, b+1648, 1107648, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = ea
	goto J
aE:
	if cU == 0 {
		goto j
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kW
	aw = b + 1968
	aQ = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aQ != 1 {
		goto ce
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(aw)))
	d9 = float64(0)
	S = base.F64_gt(d8, d9) | base.F64_lt(d8, d9)
A:
	if S != 0 {
		goto J
	}
	goto j
ce:
	bf = *(*float64)(unsafe.Add(a, uint32(aw)))
	if aQ&-129 == 67 {
		gs = 0
		gt = *(*int32)(unsafe.Add(a, _consts[0]))
		gu = *(*int32)(unsafe.Add(a, uint32(gt+base.I32_trunc_sat_f64_u(bf))))
		S = base.B2i32(gu != gs)
		goto A
	}
	if aQ == 4 {
		S = base.F64_ne(bf, float64(0))
		goto A
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0)
	goto A
b7:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = k2
	Fn749(m, b+5568, b+1936)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto b8
ca:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lm
	Fn749(m, b+3200, b+1776)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto cb
cc:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lB
	Fn749(m, b+5568, b+1680)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto cd
K:
	lP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lQ
	Fn2110(m, b+5568, b+1584, 88112, 1107864)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lR
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 2
	oO = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(c3) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(oO) != 0))
	goto k
aG:
	if aR == 0 {
		goto k
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lO
	ax = b + 1600
	aS = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if aS != 1 {
		goto cf
	}
	ed = *(*float64)(unsafe.Add(a, uint32(ax)))
	ee = float64(0)
	T = base.F64_gt(ed, ee) | base.F64_lt(ed, ee)
B:
	if T == 0 {
		goto k
	}
	goto K
cf:
	bg = *(*float64)(unsafe.Add(a, uint32(ax)))
	if aS&-129 == 67 {
		gP = 0
		gQ = *(*int32)(unsafe.Add(a, _consts[0]))
		gR = *(*int32)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(bg))))
		T = base.B2i32(gR != gP)
		goto B
	}
	if aS == 4 {
		T = base.F64_ne(bg, float64(0))
		goto B
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(bg) != 0)
	goto B
L:
	lV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lW
	Fn325(m, b+5568, l2, b+1552)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lY
	goto b
aH:
	if aT == 0 {
		goto b
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lU
	ay = b + 1568
	aU = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if aU != 1 {
		goto cg
	}
	eh = *(*float64)(unsafe.Add(a, uint32(ay)))
	ei = float64(0)
	U = base.F64_gt(eh, ei) | base.F64_lt(eh, ei)
C:
	if U == 0 {
		goto b
	}
	goto L
cg:
	bh = *(*float64)(unsafe.Add(a, uint32(ay)))
	if aU&-129 == 67 {
		gT = 0
		gU = *(*int32)(unsafe.Add(a, _consts[0]))
		gV = *(*int32)(unsafe.Add(a, uint32(gU+base.I32_trunc_sat_f64_u(bh))))
		U = base.B2i32(gV != gT)
		goto C
	}
	if aU == 4 {
		U = base.F64_ne(bh, float64(0))
		goto C
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0)
	goto C
bY:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bS = base.I32_wrap_i64(c9)
	if bS&-129 != 67 {
		goto ch
	}
	if bR&-129 == 67 {
		mg = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = mg
		mh = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = mh
		mi = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(j))) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = mj
		g1 = Fn2093(m, j+16, j)
		a = m.M
		V = g1
		goto x
	}
ch:
	if bS != bR {
		V = 0
		goto x
	}
	oT = *(*float64)(unsafe.Add(a, uint32(A)))
	oU = *(*float64)(unsafe.Add(a, uint32(u)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(oT) == base.I32_trunc_sat_f64_u(oU))
	goto x
bZ:
	bT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bU = base.I32_wrap_i64(de)
	if bU&-129 != 67 {
		goto ci
	}
	if bT&-129 == 67 {
		mp = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = mp
		mq = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = mq
		mr = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k))) = mr
		ms = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = ms
		g5 = Fn2093(m, k+16, k)
		a = m.M
		W = g5
		goto y
	}
ci:
	if bU != bT {
		W = 0
		goto y
	}
	oX = *(*float64)(unsafe.Add(a, uint32(B)))
	oY = *(*float64)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(oX) == base.I32_trunc_sat_f64_u(oY))
	goto y
b0:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = base.I32_wrap_i64(dj)
	if bW&-129 != 67 {
		goto cj
	}
	if bV&-129 == 67 {
		my = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = my
		mz = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = mz
		mA = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l))) = mA
		mB = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = mB
		g8 = Fn2093(m, l+16, l)
		a = m.M
		X = g8
		goto z
	}
cj:
	if bW != bV {
		X = 0
		goto z
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(C)))
	o2 = *(*float64)(unsafe.Add(a, uint32(w)))
	X = base.B2i32(base.I32_trunc_sat_f64_u(o1) == base.I32_trunc_sat_f64_u(o2))
	goto z
b2:
	mF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mG
	Fn1308(m, b+5568, b+1312)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mI
	goto b3
ad:
	if Y != 72 {
		goto ck
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto af
	}
	r = base.I32_trunc_sat_f64_u(q)
cl:
	if 2147483646 < uint32(r) {
		goto ag
	}
	if base.F64_ne(q, base.F64_convert_i32_u(r)) != 0 {
		goto ag
	}
	f = b + 3344
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bZ + az
	hj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(hj) <= uint32(r) {
		goto cm
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(r) < uint32(hk) {
		goto cn
	}
cm:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(f))) = dn
i:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	if hm != 0 {
		goto co
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(az)
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dp
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mO
	Fn1095(m, b+5568, b+944, r)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mQ
co:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mS
D:
	nb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ng
	Fn271(m, b+5568, l2, b+928, b+912, b+896)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bX&1 == 0 {
		hs = 0
		ht = Fn1981(m, hs, 6)
		a = m.M
		hu = *(*int32)(unsafe.Add(a, _consts[0]))
		b0 = ht + hu
		*(*int32)(unsafe.Add(a, uint32(b0)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b0))) = hc + 310
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	nj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	Fn286(m, b+5568, b+880, l2, b+864, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = no
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	q = base.F64_add(o5, float64(1))
	bX = 1
	goto b1
b4:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mN
	hh = Fn2105(m, b+1296, b+1280)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh != -1 {
		goto e
	}
	goto ad
ck:
	if Y&-129 != 67 {
		goto cp
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = m2
	Fn697(m, b+5568, b+1008, b+992)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = m4
	goto D
af:
	if base.F64_gt(q, float64(0)) != 0 {
		goto cq
	}
	bY = 0
cr:
	r = bY
	goto cl
cq:
	bY = -1
	goto cr
ag:
	mT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mW
	Fn1301(m, b+5568, b+976, b+960)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mY
	goto D
cn:
	hl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bZ+hl+r<<3)))
	if t == 0 {
		do = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = do
		*(*int64)(unsafe.Add(a, uint32(f))) = do
		goto i
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = t
		goto i
	}
	if t&4398046511104 != 0 {
		Fn1982(m, f, t)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto i
cp:
	m5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = m8
	Fn1301(m, b+5568, b+1040, b+1024)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = na
	goto D
bK:
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nv
	Fn749(m, b+5568, b+1248)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto bL
bM:
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nJ
	Fn749(m, b+5568, b+1184)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto bN
bO:
	el = float64(1)
	goto bP
bR:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n1
	Fn749(m, b+5568, b+1088)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto bS
av:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	goto aw
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, a3, a4, y, t, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, s, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, k, z, bw, K, bx, by, bz, bA, L, u, v int32
	var bB, bC, bD, bE, D, N, l, bF, bG, bH, O, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, P, n, Q, E, bV, bW, bX, R int32
	var bY, bZ, b0, b1, S, F, T, b2, b3, b4, U, o, b5, b6, b7, V int32
	var b8, b9, ca, cb, cc, cd, ce, cf, W, cg, ch, ci, cj, ck, X, Y int32
	var Z, G, A, cl, cm, cn, w, B, aa, co, ab, cp, H, ac, ad, cq int32
	var cr, ae, cs, ct, cu int32
	var c, af, ag, cv, cw, cx, cy, ah, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, ai, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aj, ak, cS, cT int64
	var cU, cV, al, am, cW, cX, cY, cZ, an, ao, ap, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, aq, ar, c9, da, as, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, at, au, dr, ds, dt, du, av int64
	var aw, dv, dw, I, ax, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, ay int64
	var dH, dI, dJ, p, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var az, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aA, aB int64
	var ep, aC, eq, er, es, et, eu, ev, ew, q, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aD, aE, eN, aF, eO, eP int64
	var eQ, eR, eS, eT, eU, aG, eV, eW, eX, eY, eZ, e0, e1, e2, r, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, aH int64
	var aI, fj, aJ, fk, fl, fm, fn, fo, fp, fq, fr, fs, i, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, aK, aL, aM, aN, aO, aP, aQ, C, aR int64
	var j, aS, aT, aU, fD, aV, aW, d, fE, fF int64
	var x, aX, fG, fH, fI, aY, J, g, fJ, fK, fL, fM, e, fN, fO, fP float64
	var fQ, fR, f, fS, fT, h float64
	_, _, _ = a5, bw, bB
	aZ = m.G0
	b = aZ - 6080
	m.G0 = b
	if 33030144 <= uint32(b+1952) {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a0-(b+1952)) < 131073 {
		goto n
	}
	Fn474(m, b+1952)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a2 == 0 {
		goto K
	}
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = af
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	Fn727(m, b+4032, b+1440, 88544, b+1424, 1094904, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cy
	Fn2110(m, b+4032, b+1408, 73776, 1094976)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if ah != 1 {
		goto L
	}
	if base.F64_eq(x, float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(x, float64(5)) != 0 {
		goto b
	}
	if base.F64_eq(x, float64(1)) != 0 {
		goto p
	}
	if base.F64_eq(x, float64(3)) != 0 {
		goto q
	}
r:
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	X = 72
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[23]))))
	G = Y * 12
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	if uint32(cl) <= uint32(A) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24]))) = A + Z
	cm = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(A)>>4)))) = uint8(X)
	w = A
N:
	B = ck + w
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	aK = 4645568568748933120
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aK
	aa = b + 1392
	h = *(*float64)(unsafe.Add(a, uint32(aa)))
	aM = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto c
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto O
	}
	aO = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aO) {
		goto P
	}
	aP = aO
Q:
	C = aP
s:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = cr + w
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	if C == 0 {
		goto R
	}
	aR = C
S:
	*(*int64)(unsafe.Add(a, uint32(ae+cq)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	aS = 4645568568748933120
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(w)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aU
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fD
	Fn240(m, b+4032, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aW
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	Fn751(m, b+1504, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fF
	Fn1999(m, b+1248)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	m.G0 = b + 6080
	return
K:
	Fn2001(m, 42, 72808)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2001(m, 42, 72808)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2001(m, 42, 72808)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = at
	au = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = au
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	Fn727(m, b+1936, b+1232, 73776, b+1216, 1095624, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4607182418800017408
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = du
	Fn2110(m, b+4032, b+1200, 88664, 1095696)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = av
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dw
	Fn2110(m, b+4032, b+1184, 74728, 1095768)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = I
	ax = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ax
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l4))) = ax
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = float64(0)
	z = base.I32_wrap_i64(I)
	bw = base.B2i32(z != 72)
	J = aY
	K = bu
	g = aY
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = g
	if z != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	fJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bx = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(fJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bx)
X:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if dz != 1 {
		goto t
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if dA != 1 {
		goto t
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.F64_lt(fK, fL) == 0 {
		goto u
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = g
	if z != 72 {
		goto Z
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto v
	}
	n = base.I32_trunc_sat_f64_u(g)
aa:
	if 2147483646 < uint32(n) {
		goto w
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto w
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	Q = base.I32_trunc_sat_f64_u(fQ)
	E = k + Q
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bV) <= uint32(n) {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bW) <= uint32(n) {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = *(*int64)(unsafe.Add(a, uint32(k+bX+n<<3)))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = q
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aE
	eN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eN
	if base.I32_wrap_i64(aE) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(Q)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eO
	Fn1095(m, b+1872, b+736, n)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
ac:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eQ
g:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eS
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	S = base.I32_trunc_sat_f64_u(fR)
	F = k + S
	T = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	f = J
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = f
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	Fn2110(m, b+4032, b+720, 30944, 1095840)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aG
	eV = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if eW != 1 {
		goto x
	}
	if aG != 1 {
		goto x
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.F64_lt(fS, fT) != 0 {
		goto y
	}
ae:
	if K&1 == 0 {
		cd = 0
		ce = Fn1981(m, cd, 6)
		a = m.M
		cf = *(*int32)(unsafe.Add(a, _consts[0]))
		W = ce + cf
		*(*int32)(unsafe.Add(a, uint32(W)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(W))) = bv + 316
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fs
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fA
	Fn337(m, b+4032, b+672, l1, b+656, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fC
	J = f
	K = 1
	g = base.F64_add(g, float64(1))
	goto V
b:
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cR
	Fn2110(m, b+1936, b+320, 88568, 1095264)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ak
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	Fn727(m, b+4032, b+304, 88600, b+288, 1095336, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cV
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = al
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = am
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn727(m, b+1904, b+272, 88624, b+256, 1095408, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	Fn2110(m, b+4032, b+240, 85864, 1095480)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ao
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(l1)
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bg + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3312)))
	fG = *(*float64)(unsafe.Add(a, uint32(s)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ap
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	Fn150(m, b+4032, l1, b+224, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	Fn2110(m, b+1824, b+192, 88640, 1095552)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn150(m, b+4032, l1, b+176, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	Fn1313(m, b+1808, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	fH = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = fH
	as = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	db = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	Fn2110(m, b+4016, b+112, 86240, 1089864)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	Fn1300(m, l2, b+96, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	Fn150(m, b+4032, l1, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	fI = *(*float64)(unsafe.Add(a, uint32(s)+3320))
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3328)))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = fI
	if 33030144 <= uint32(b+4032) {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bo-(b+4032)) < 131073 {
		goto z
	}
	Fn474(m, b+4032)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
z:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn150(m, b+4016, l1, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
o:
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	Fn2110(m, b+1920, b+416, 88576, 1095048)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if a7 != 1 {
		goto af
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cE
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	aX = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_add(aX, float64(1))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cH
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ai
	if base.I32_wrap_i64(ai) == 0 {
		goto T
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cL
	Fn727(m, b+1872, b+384, 88576, b+368, 1095120, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = aX
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if ba == 0 {
		goto U
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cP
	Fn727(m, b+1888, b+352, 88568, b+336, 1095192, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
L:
	y = base.I32_trunc_sat_f64_u(x)
	t = base.I32_wrap_i64(ah)
	if t != 1 {
		goto ah
	}
	if y == 0 {
		goto o
	}
ah:
	a5 = base.B2i32(t != 1)
	if t != 1 {
		goto ai
	}
	if y == 5 {
		goto b
	}
ai:
	if t != 1 {
		goto aj
	}
	if y == 1 {
		goto p
	}
aj:
	if t != 1 {
		goto r
	}
	if y != 3 {
		goto r
	}
	goto q
af:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	Fn749(m, b+4032, b+400)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto ag
W:
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dy
	Fn1308(m, b+1920, b+1168)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto X
u:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	L = base.I32_trunc_sat_f64_u(fM)
	u = k + L
	v = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	bB = base.B2i32(v != 72)
	e = J
ak:
	if v != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bC)
	D = b + 1920
A:
	fN = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(e, base.F64_add(fN, float64(-1))) == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = e
	if v != 72 {
		goto an
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(e)
ao:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bF) <= uint32(l) {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bG) <= uint32(l) {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = *(*int64)(unsafe.Add(a, uint32(k+bH+l<<3)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = p
i:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aB
	ep = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ep
	if base.I32_wrap_i64(aB) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(L)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eq
	Fn1095(m, b+1856, b+992, l)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
aq:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = es
j:
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ew
	Fn150(m, b+4032, l1, b+976, b+960)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto ak
t:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dE
	bz = Fn2105(m, b+1152, b+1136)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == -1 {
		goto Y
	}
	goto u
al:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dG
	Fn1308(m, b+4032, b+1120)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ay
	dH = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dH
	if ay == 1 {
		D = b + 1920
		goto A
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dJ
	Fn782(m, b+4032, b+1104)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	D = b + 4032
	goto A
h:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aA
	goto i
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = e
	if v != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bL)
as:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if d6 != 1 {
		goto D
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if d7 != 1 {
		goto D
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.F64_lt(fO, fP) != 0 {
		goto E
	}
F:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	goto d
an:
	if v&-129 != 67 {
		goto at
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dT
	Fn697(m, b+4032, b+1056, b+1040)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dV
	goto j
B:
	if base.F64_gt(e, float64(0)) != 0 {
		goto au
	}
	N = 0
av:
	l = N
	goto ao
au:
	N = -1
	goto av
C:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dN
	Fn1301(m, b+4032, b+1024, b+1008)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dP
	goto j
ap:
	if p&4398046511104 != 0 {
		O = b + 4032
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
at:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dZ
	Fn1301(m, b+4032, b+1088, b+1072)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d1
	goto j
ar:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d3
	Fn1308(m, b+4032, b+944)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d5
	goto as
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = e
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = az
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eg
	Fn1301(m, b+4032, b+896, b+880)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ei
	if 33030144 <= uint32(b+4032) {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bQ-(b+4032)) < 131073 {
		goto G
	}
	Fn474(m, b+4032)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
G:
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = em
	Fn150(m, b+4016, l1, b+864, b+848)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4607182418800017408
	goto F
D:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eb
	bN = Fn2105(m, b+928, b+912)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != -1 {
		goto F
	}
	goto E
e:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aD
	goto f
Z:
	if z&-129 != 67 {
		goto aw
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eE
	Fn697(m, b+4032, b+800, b+784)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eG
	goto g
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ax
	}
	P = 0
ay:
	n = P
	goto aa
ax:
	P = -1
	goto ay
w:
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eA
	Fn1301(m, b+1888, b+768, b+752)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
ab:
	if q&4398046511104 != 0 {
		R = b + 4032
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
aw:
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eK
	Fn1301(m, b+4032, b+832, b+816)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eM
	goto g
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = f
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e2
	if T != 72 {
		goto az
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_u(f)
aA:
	if 2147483646 < uint32(o) {
		goto I
	}
	if base.F64_ne(f, base.F64_convert_i32_u(o)) != 0 {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b5) <= uint32(o) {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(b6) <= uint32(o) {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = *(*int64)(unsafe.Add(a, uint32(k+b7+o<<3)))
	if r == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(r) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = r
l:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aI
	fj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fj
	if base.I32_wrap_i64(aI) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(S)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fk
	Fn1095(m, b+1824, b+464, o)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
aC:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fm
m:
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fq
	Fn150(m, b+4032, l1, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto ad
x:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e0
	b3 = Fn2105(m, b+704, b+688)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != -1 {
		goto ae
	}
	goto y
k:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aH
	goto l
az:
	if T&-129 != 67 {
		goto aD
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fa
	Fn697(m, b+4032, b+528, b+512)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fc
	goto m
H:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aE
	}
	U = 0
aF:
	o = U
	goto aA
aE:
	U = -1
	goto aF
I:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e6
	Fn1301(m, b+1840, b+496, b+480)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto m
aB:
	if r&4398046511104 != 0 {
		V = b + 4032
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto l
aD:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fg
	Fn1301(m, b+4032, b+560, b+544)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fi
	goto m
M:
	cn = Fn2003(m, Z, X)
	a = m.M
	w = cn
	goto N
c:
	C = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
O:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
aG:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aH:
	C = base.I64_extend_i32_u(ad) | -2212217395085312
	goto s
P:
	aP = 9221120237041090560
	goto Q
J:
	co = 0
	ab = Fn1981(m, co, 4)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ab + cp
	aQ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(h, float64(0))
	if uint64(aQ) < 4294967296 {
		goto aI
	}
	ac = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	ad = ab
	goto aH
aI:
	ac = 1
	goto aJ
R:
	aR = -2243003720663040
	goto S
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var di, b, dj, dk, dl, dm, dn, P, Q, R, do, dp, dq, dr, ds, aO int32
	var dt, du, dv, dw, S, dx, dy, dz, u, dA, dB, dC, dD, aP, d, dE int32
	var dF, aQ, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aR, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, aS, aT, d1, d2, d3, aU, aV, aW int32
	var T, v, d4, d5, d6, q, w, aX, d7, aY, d8, U, aZ, a0, d9, ea int32
	var a1, eb, ec, ed, ee, ef, eg, V, eh, ei, ej, x, ek, el, em, en int32
	var n, e, W, X, eo, ep, eq, y, er, Y, es, et, eu, z, a2, j int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, Z, eS, eT, eU, A, eV, aa, eW, eX int32
	var eY, B, eZ, e0, e1, e2, e3, e4, e5, a3, a4, a5, ab, C, e6, e7 int32
	var e8, r, D, a6, e9, a7, fa, ac, a8, a9, fb, fc, ba, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, ad, fr, fs, ft, bb int32
	var fu, bc, bd, fv, fw, ae, fx, fy, fz, E, fA, fB, fC, be, fD, af int32
	var fE, fF, fG, F, fH, fI, fJ, ag, fK, fL, fM, G, fN, fO, fP, fQ int32
	var fR, fS, fT, bf, fU, fV, fW, fX, fY, bg, fZ, H, bh, f0, f1, ah int32
	var ai, aj, f2, bi, bj, bk, ak, I, f3, f4, f5, s, J, bl, f6, bm int32
	var f7, al, bn, bo, f8, f9, bp, ga, gb, gc int32
	var c, gd, ge, bq, gf, br, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, bs, bt, gx, gy, gz, gA, bu, bv, gB, gC int64
	var gD, gE, gF, gG, bw, gH, gI, gJ, t, gK, gL, gM, gN, gO, gP, bx int64
	var gQ, gR, gS, gT, am, gU, gV, gW, an, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, by, bz, bA, g8, g9, ha, bB, hb, hc, hd, bC, bD int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, bE, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, bF, hy, hz, hA, bG, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, h0, bH, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, bI, ii, ij, ik, il, im, in, io, bJ, ip, iq int64
	var ir, bK, bL, bM, bN, bO, K, bP, bQ, is, it, iu, iv, iw, ix, iy int64
	var bR, bS, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, bT, bU, iP, iQ, iR, iS, iT, ao, iU, iV, ap, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aq int64
	var je, jf, jg, jh, bV, ji, jj, ar, bW, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bX, jB, jC, jD, bY, jE int64
	var jF, as, jG, jH, at, jI, jJ, jK, au, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, bZ, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int64
	var j7, b0, j8, j9, ka, b1, b2, b3, b4, b5, L, b6, b7, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int64
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int64
	var k0, k1, b8, k2, k3, av, k4, k5, k6, aw, k7, k8, k9, la, b9, ca int64
	var lb, lc, ld, le, cb, lf, lg, lh, li, lj, lk, ll, ax, lm, ln, lo int64
	var ay, lp, lq, cc, lr, ls, lt, lu, lv, lw, cd, lx, ly, lz, lA, lB int64
	var lC, az, lD, lE, lF, aA, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var ce, lQ, lR, lS, lT, lU, aB, cf, lV, lW, cg, lX, lY, lZ, l9, ma int64
	var ch, ci, mb, mc, md, me, k, mf, mg, mh, mi, mj, mk, ml, mm, mn int64
	var mo, cj, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, ck, cl, cm int64
	var cn, co, cp, cq, N, cr, l, cs, ct, cu, mA, f, mB, mC, mD, mE int64
	var mF, mG, mH, aC, cv, mI, cw, mJ, cx, cy, cz, cA, cB, aD, o, mK float64
	var mL, mM, mN, mO, mP, mQ, mR, mS, cC, mT, mU, cD, cE, cF, g, cG float64
	var cH, cI, cJ, aE, p, aF, cK, cL, cM, aG, cN, cO, cP, cQ, aH, aI float64
	var mV, mW, mX, mY, cR, cS, cT, cU, aJ, cV, cW, cX, cY, aK, cZ, h float64
	var c0, mZ, m0, c1, c2, c3, c4, aL, m1, c5, c6, c7, c8, c9, aM, m2 float64
	var da, m3, db, dc, dd, de, df, aN, m4, m5, dg, m6, dh, O, m7, m8 float64
	var i float64
	di = m.G0
	b = di - 5328
	m.G0 = b
	if 33030144 <= uint32(b+3216) {
		goto A
	}
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(dj-(b+3216)) < 131073 {
		goto A
	}
	Fn474(m, b+3216)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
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
	gd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ge
	Fn2110(m, b+3184, b+2656, 88528, 1094832)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bq
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gf
	br = bq & 4294967295
	if br != 7 {
		goto B
	}
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(mF) != 0 {
		goto B
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gn
	Fn336(m, b+3184, l2, b+80, b+64, b+48, b+32)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dn == 0 {
		goto Z
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gs
	P = b + 16
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto C
	}
	if Q&2147483519 == 67 {
		goto C
	}
	mG = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mG) != 0) != 0 {
		R = P
		goto aa
	}
C:
	R = b
aa:
	gt = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
d:
	m.G0 = b + 5328
	return
a:
	return
D:
	bi = 72
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[23]))))
	ak = bj * 12
	I = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[25])))
	if uint32(f3) <= uint32(I) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24]))) = I + bk
	f4 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(I)>>4)))) = uint8(bi)
	s = I
ac:
	J = n + s
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	ck = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ck
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	bl = b + 816
	i = *(*float64)(unsafe.Add(a, uint32(bl)))
	cm = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto e
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ad
	}
	co = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(co) {
		goto ae
	}
	cp = co
af:
	N = cp
E:
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = f9 + s
	*(*int32)(unsafe.Add(a, uint32(bp))) = 1
	if N == 0 {
		goto ag
	}
	cr = N
ah:
	*(*int64)(unsafe.Add(a, uint32(bp+f8)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	cs = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = l
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(s)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mA
	Fn240(m, b+3104, b+800, b+784, b+768, b+752)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mC
	Fn751(m, b+2768, b+736, b+720, b+704, b+688)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mE
	Fn1999(m, b+672)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2001(m, 42, 72808)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	do = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if do == 0 {
		goto aj
	}
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bs
	bt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bt
	gx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bt
	Fn727(m, b+5312, b+2640, 88528, b+2624, 1095912, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gA
	if br == 0 {
		goto ak
	}
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bu
	bv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bv
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bv
	Fn727(m, b+5312, b+2608, 88544, b+2592, 1095984, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gG
	Fn2110(m, b+5312, b+2576, 73776, 1096056)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bw
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gH
	if bw != 1 {
		goto F
	}
	mH = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_ne(mH, float64(4)) != 0 {
		goto F
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gJ
	Fn2110(m, b+3168, b+2560, 88680, 1096128)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if base.I32_wrap_i64(t) == 7 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 4607182418800017408
am:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = t
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gK
	Fn2110(m, b+3136, b+2544, 88688, 1096200)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if du != 1 {
		goto an
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gM
ao:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gP
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_add(mI, float64(-1))
	if base.I32_wrap_i64(bx) == 0 {
		goto ap
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gT
	Fn727(m, b+3088, b+2512, 88688, b+2496, 1096272, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	cw = float64(0)
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_eq(mJ, cw) != 0 {
		goto aq
	}
	cx = cw
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = cx
as:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = am
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = gU
	if 1 < uint64(am+-1) {
		goto at
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto G
	}
f:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = g7
	Fn2110(m, b+5312, b+2384, 89712, 1111320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	o = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = by
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aP + l2
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3360)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bA
	mK = *(*float64)(unsafe.Add(a, uint32(d)+3352))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = mK
	g8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bA
	Fn326(m, b+5312, l2, b+2368, b+2352)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = o
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bB
	mL = *(*float64)(unsafe.Add(a, uint32(d)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = mL
	hb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bB
	Fn150(m, b+5312, l2, b+2336, b+2320)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if bC == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	mM = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	aQ = base.B2i32(bC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(mM) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(aQ)
	if aQ != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = o
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3392)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bD
	mN = *(*float64)(unsafe.Add(a, uint32(d)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = mN
	he = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bD
	Fn150(m, b+5312, l2, b+2304, b+2288)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hk
	Fn364(m, b+5312, l2, b+2272)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hm
	mO = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mO
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bE
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hn
	Fn2110(m, b+5296, b+2256, 86240, 1089864)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ht
	Fn1300(m, b+3072, b+2240, b+2224, b+2208)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hx
	Fn150(m, b+5312, l2, b+2192, b+2176)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = o
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3408)))
	mP = *(*float64)(unsafe.Add(a, uint32(d)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bF
	hy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bF
	Fn150(m, b+5312, l2, b+2160, b+2144)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = o
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bG
	mQ = *(*float64)(unsafe.Add(a, uint32(d)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = mQ
	hB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bG
	Fn326(m, b+5312, l2, b+2128, b+2112)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hL
	Fn336(m, b+5312, l2, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	O = o
	H = aP
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = O
	bh = H + l2
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+3504)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cj
	m7 = *(*float64)(unsafe.Add(a, uint32(bh)+3496))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = m7
	mp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	Fn326(m, b+3136, l2, b+144, b+128)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f1 == 0 {
		goto au
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mv
	ah = b + 112
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai < 6 {
		goto I
	}
	if ai&2147483519 == 67 {
		goto I
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(ai != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m8) != 0) != 0 {
		aj = ah
		goto av
	}
I:
	aj = b + 96
av:
	mw = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mx
	goto d
Z:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = p
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3456)))
	c0 = *(*float64)(unsafe.Add(a, uint32(e)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = base.I64_extend_i32_u(ad)
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kL
	Fn2110(m, b+5312, b+1392, 88096, 1112904)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kN
	if ad&127 != 67 {
		goto aw
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if kO&4294967167 != 67 {
		goto h
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kS
	Fn2086(m, b+5312, b+1344, b+1328)
	a = m.M
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kU
J:
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(e)+3448)) = m0
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(e)+3456)) = uint8(b8)
	if uint32(base.I32_wrap_i64(b8)) < 3 {
		goto i
	}
	ft = 0
	bb = *(*int32)(unsafe.Add(a, _consts[37]))
	if bb == ft {
		goto i
	}
	if uint32(l2) < uint32(bb) {
		goto ax
	}
	fu = *(*int32)(unsafe.Add(a, _consts[38]))
	bc = int32(uint32(l2) >> 5)
	bd = fu + bc&134217472 + bc&224
	k2 = *(*int64)(unsafe.Add(a, uint32(bd)))
	k3 = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if k2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(k3^-1) == 0 {
		goto i
	}
ax:
	fv = *(*int32)(unsafe.Add(a, _consts[39]))
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(l2)>>9)))) = uint8(fw)
i:
	av = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = av
	k4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = k4
	if 1 < uint64(av+-1) {
		goto ay
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l8)))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto K
	}
j:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = le
	Fn2110(m, b+3120, b+1248, 88680, 1113048)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cb
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l7))) = lf
	if base.I32_wrap_i64(cb) == 7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4607182418800017408
aA:
	lg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lj
	Fn279(m, b+5312, l2, b+1232, b+1216)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ll
aB:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ax
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lm
	if 1 < uint64(ax+-1) {
		goto aC
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) == 1 {
		goto L
	}
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = az
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lD
	if 1 < uint64(az+-1) {
		goto aD
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto M
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = p
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ce
	m4 = *(*float64)(unsafe.Add(a, uint32(e)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = m4
	lQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ce
	Fn326(m, b+5312, l2, b+1024, b+1008)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lU
	Fn2110(m, b+5312, b+992, 89400, 1113264)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aB
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cf
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l7))) = cf
	if base.I32_wrap_i64(aB) != 72 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	m5 = *(*float64)(unsafe.Add(a, uint32(l7)))
	fS = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(m5))))
	dg = base.F64_convert_i32_u(fS)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dg
	bf = 0
	dh = dg
aF:
	if bf != 0 {
		goto D
	}
	if base.F64_ne(dh, float64(1)) != 0 {
		goto D
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ma
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ci
	mb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	mc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mb
	Fn1301(m, b+5312, b+960, b+944)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = me
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[31]))
	fX = Fn1981(m, fV, 6)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = fX + fY
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bg))) = fW + 316
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mo
	Fn337(m, b+5312, b+928, l2, b+912, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	O = p
	H = n
	goto g
aG:
	Fn2001(m, 42, 72808)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2001(m, 42, 72808)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn2001(m, 42, 72808)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn2001(m, 42, 72808)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2001(m, 42, 72808)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2001(m, 42, 72808)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2001(m, 42, 72808)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hN
	Fn2110(m, b+3168, b+2032, 73776, 1111392)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if hO != 1 {
		goto aK
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_eq(mR, float64(1)) != 0 {
		goto aL
	}
aK:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hQ
	Fn2110(m, b+3136, b+656, 73776, 1111464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	mS = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aR = base.B2i32(hR == 1) & base.F64_eq(mS, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(aR)
	if aR != 1 {
		goto aM
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hV
	Fn2110(m, b+3088, b+640, 88576, 1111536)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if dR != 1 {
		goto aN
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hX
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	cC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(cC, float64(1))
	h0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h0
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bH
	if base.I32_wrap_i64(bH) == 0 {
		goto aJ
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h4
	Fn727(m, b+3040, b+608, 88576, b+592, 1111608, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cC
	dU = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if dU == 0 {
		goto aI
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h8
	Fn727(m, b+3056, b+576, 89560, b+560, 1111680, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ia
aM:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ic
	Fn2110(m, b+3104, b+544, 89400, 1111752)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if dX != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+base.I32_trunc_sat_f64_u(mT))))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(dZ)
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 0
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bI
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if ii != bI {
		goto aR
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	cD = float64(0)
	aS = base.F64_gt(mU, cD)
	if aS != 0 {
		goto aS
	}
	cE = cD
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cE
	if aS != 0 {
		goto N
	}
O:
	iH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iK
	Fn2110(m, b+5312, b+352, 85864, 1111968)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iO
	Fn2110(m, b+5312, b+336, 89560, 1112040)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bU
	iP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	Fn329(m, b+5312, l2, b+320, b+304, b+288)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iT
	ao = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ao
	if 1 < uint64(ao+-1) {
		goto aU
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l8)))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto P
	}
m:
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jb
	Fn336(m, b+5312, l2, b+208, b+192, b+176, b+160)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	O = base.F64_convert_i32_u(l2)
	H = en
	goto g
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	aO = base.I32_trunc_sat_f64_u(aC)
	if aO != 0 {
		goto aV
	}
	cv = float64(0)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = cv
	if aO == 0 {
		goto as
	}
	goto am
aV:
	cv = float64(1)
	goto aW
an:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gO
	Fn749(m, b+5312, b+2528)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ao
aq:
	cx = float64(1)
	goto ar
G:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = t
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gX
	Fn2110(m, b+5312, b+2464, 4208, 1111176)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gZ
	Fn2110(m, b+5296, b+2448, 88744, 1111248)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g5
	Fn422(m, b+5280, l2, b+2432, b+2416, b+2400)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto f
at:
	if am == 0 {
		goto f
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gW
	S = b + 2480
	an = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if an != 1 {
		goto aX
	}
	cA = *(*float64)(unsafe.Add(a, uint32(S)))
	cB = float64(0)
	u = base.F64_gt(cA, cB) | base.F64_lt(cA, cB)
n:
	if u == 0 {
		goto f
	}
	goto G
aX:
	aD = *(*float64)(unsafe.Add(a, uint32(S)))
	if an&-129 == 67 {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		dz = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(aD))))
		u = base.B2i32(dz != dx)
		goto n
	}
	if an == 4 {
		u = base.F64_ne(aD, float64(0))
		goto n
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto n
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	p = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = p
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + l2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3440)))
	aF = *(*float64)(unsafe.Add(a, uint32(e)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto aY
	}
	cK = float64(0)
	if base.F64_gt(aF, cK)|base.F64_lt(aF, cK) != 1 {
		goto o
	}
	goto b
aN:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hZ
	Fn749(m, b+5312, b+624)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aO
aP:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ie
	Fn1308(m, b+5312, b+528)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ih
	goto aQ
N:
	in = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = io
	Fn2110(m, b+5312, b+480, 89672, 1111824)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bJ
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ip
	if base.I32_wrap_i64(bJ) != 72 {
		goto aZ
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	aV = 72
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[23]))))
	T = aU * 12
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	if uint32(d4) <= uint32(v) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24]))) = v + aW
	d5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(v)>>4)))) = uint8(aV)
	q = v
a1:
	w = d3 + q
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ir
	aX = b + 400
	g = *(*float64)(unsafe.Add(a, uint32(aX)))
	bK = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto p
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto a2
	}
	bM = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bM) {
		goto a3
	}
	bN = bM
a4:
	K = bN
Q:
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = ea + q
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	if K == 0 {
		goto a5
	}
	bP = K
a6:
	*(*int64)(unsafe.Add(a, uint32(a1+d9)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(q)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	is = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iu
	Fn669(m, b+5312, b+384, b+368)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iw
a7:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iG
	goto O
aR:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = im
	aT = Fn2105(m, b+512, b+496)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	if aT == -1 {
		goto a8
	}
	cF = float64(0)
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cF
	if aT != -1 {
		goto O
	}
	goto N
aS:
	cE = float64(1)
	goto aT
a8:
	cF = float64(1)
	goto a9
aZ:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iy
	Fn2110(m, b+3024, b+464, 108584, 1255032)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iC
	Fn1300(m, b+5312, b+448, b+432, b+416)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iE
	goto a7
a0:
	d6 = Fn2003(m, aW, aV)
	a = m.M
	q = d6
	goto a1
p:
	K = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto Q
a2:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto p
	}
ba:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bb:
	K = base.I64_extend_i32_u(a0) | -2212217395085312
	goto Q
a3:
	bN = 9221120237041090560
	goto a4
R:
	d7 = 0
	aY = Fn1981(m, d7, 4)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aY + d8
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(g, float64(0))
	if uint64(bO) < 4294967296 {
		goto bc
	}
	aZ = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aZ
	a0 = aY
	goto bb
bc:
	aZ = 1
	goto bd
a5:
	bP = -2243003720663040
	goto a6
P:
	iW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iZ
	Fn2110(m, b+2976, b+256, 89752, 1112112)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i3
	Fn411(m, b+3008, l2, b+240, b+224)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto m
aU:
	if ao == 0 {
		goto m
	}
	iU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iV
	V = b + 272
	ap = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ap != 1 {
		goto be
	}
	cI = *(*float64)(unsafe.Add(a, uint32(V)))
	cJ = float64(0)
	x = base.F64_gt(cI, cJ) | base.F64_lt(cI, cJ)
q:
	if x == 0 {
		goto m
	}
	goto P
be:
	aE = *(*float64)(unsafe.Add(a, uint32(V)))
	if ap&-129 == 67 {
		eh = 0
		ei = *(*int32)(unsafe.Add(a, _consts[0]))
		ej = *(*int32)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(aE))))
		x = base.B2i32(ej != eh)
		goto q
	}
	if ap == 4 {
		x = base.F64_ne(aE, float64(0))
		goto q
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto q
o:
	je = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jh
	Fn279(m, b+2880, l2, b+2000, b+1984)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(bV+-1) {
		goto bf
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto b
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = p
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3456)))
	bW = base.I64_extend_i32_u(a2)
	aI = *(*float64)(unsafe.Add(a, uint32(e)+3448))
	if bW&127 != 67 {
		goto S
	}
	j = base.I32_trunc_sat_f64_u(aI)
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	if ev != j {
		goto bh
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ew
bh:
	ex = *(*int32)(unsafe.Add(a, _consts[8]))
	if ex != j {
		goto bi
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ey
bi:
	ez = *(*int32)(unsafe.Add(a, _consts[10]))
	if ez != j {
		goto bj
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eA
bj:
	eB = *(*int32)(unsafe.Add(a, _consts[12]))
	if eB != j {
		goto bk
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eC
bk:
	eD = *(*int32)(unsafe.Add(a, _consts[14]))
	if eD != j {
		goto bl
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eE
bl:
	eF = *(*int32)(unsafe.Add(a, _consts[16]))
	if eF != j {
		goto bm
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = eG
bm:
	eH = *(*int32)(unsafe.Add(a, _consts[18]))
	if eH != j {
		goto bn
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eI
bn:
	eJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if eJ != j {
		goto S
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eK
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bW & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = aI
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = jl
	Fn2110(m, b+3088, b+1952, 88096, 1112184)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if a2&255 != 1 {
		goto T
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if jm != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(aI, mV)
bo:
	jr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = js
	Fn2110(m, b+3056, b+1904, 89776, 1112256)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if jt != 1 {
		goto U
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if ju != 1 {
		goto U
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.F64_gt(mW, mX) == 0 {
		goto V
	}
c:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jO
	Fn2110(m, b+3104, b+1760, 88576, 1112472)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if e0 != 1 {
		goto bp
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jQ
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(cZ, float64(1))
	jT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jT
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bZ
	if base.I32_wrap_i64(bZ) == 0 {
		goto aH
	}
	jU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jX
	Fn727(m, b+5312, b+1728, 88576, b+1712, 1112544, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = cZ
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if e3 == 0 {
		goto aG
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j3
	Fn727(m, b+5312, b+1696, 89560, b+1680, 1112616, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j7
	Fn2110(m, b+5312, b+1664, 89456, 1112688)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b0
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j8
	if base.I32_wrap_i64(b0) != 72 {
		goto br
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	a4 = 72
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[23]))))
	ab = a3 * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	if uint32(e6) <= uint32(C) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24]))) = C + a5
	e7 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(C)>>4)))) = uint8(a4)
	r = C
bt:
	D = n + r
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ka
	a6 = b + 1584
	h = *(*float64)(unsafe.Add(a, uint32(a6)))
	b1 = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto r
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bu
	}
	b3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b3) {
		goto bv
	}
	b4 = b3
bw:
	L = b4
W:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = fc + r
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	if L == 0 {
		goto bx
	}
	b6 = L
by:
	*(*int64)(unsafe.Add(a, uint32(ba+fb)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(r)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b7
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kd
	Fn669(m, b+5312, b+1568, b+1552)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kf
bz:
	kq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kr
	Fn2110(m, b+3024, b+1536, 85864, 1112760)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kv
	Fn2110(m, b+2992, b+1520, 89560, 1112832)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kB
	Fn329(m, b+5312, l2, b+1504, b+1488, b+1472)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kJ
	Fn336(m, b+5312, l2, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	O = p
	H = n
	goto g
aY:
	if W&255 == 0 {
		goto o
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jd
	X = b + 2016
	aq = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if aq != 1 {
		goto bA
	}
	cL = *(*float64)(unsafe.Add(a, uint32(X)))
	cM = float64(0)
	y = base.F64_gt(cL, cM) | base.F64_lt(cL, cM)
s:
	if y != 0 {
		goto b
	}
	goto o
bA:
	aG = *(*float64)(unsafe.Add(a, uint32(X)))
	if aq&-129 == 67 {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[0]))
		eq = *(*int32)(unsafe.Add(a, uint32(ep+base.I32_trunc_sat_f64_u(aG))))
		y = base.B2i32(eq != eo)
		goto s
	}
	if aq == 4 {
		y = base.F64_ne(aG, float64(0))
		goto s
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto s
bf:
	if bV == 0 {
		goto b
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = jj
	Y = b + 1968
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if ar != 1 {
		goto bB
	}
	cP = *(*float64)(unsafe.Add(a, uint32(Y)))
	cQ = float64(0)
	z = base.F64_gt(cP, cQ) | base.F64_lt(cP, cQ)
t:
	if z == 0 {
		goto b
	}
	goto bg
bB:
	aH = *(*float64)(unsafe.Add(a, uint32(Y)))
	if ar&-129 == 67 {
		es = 0
		et = *(*int32)(unsafe.Add(a, _consts[0]))
		eu = *(*int32)(unsafe.Add(a, uint32(et+base.I32_trunc_sat_f64_u(aH))))
		z = base.B2i32(eu != es)
		goto t
	}
	if ar == 4 {
		z = base.F64_ne(aH, float64(0))
		goto t
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto t
T:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jq
	Fn611(m, b+3072, b+1936, b+1920)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bo
V:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jA
	Fn2110(m, b+3040, b+1856, 88800, 1112328)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3472)))
	mY = *(*float64)(unsafe.Add(a, uint32(e)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bX
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bX
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jD
	Fn335(m, b+5312, b+1840, b+1824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if 1 < uint64(bY+-1) {
		goto bC
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) != 1 {
		goto u
	}
	goto c
U:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jy
	eO = Fn2105(m, b+1888, b+1872)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 1 {
		goto c
	}
	goto V
u:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jH
	Fn2110(m, b+5312, b+1792, 86872, 1112400)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = at
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jI
	if 1 < uint64(at+-1) {
		goto bD
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) != 1 {
		goto b
	}
	goto c
bC:
	if bY == 0 {
		goto u
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jF
	Z = b + 1808
	as = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if as != 1 {
		goto bE
	}
	cT = *(*float64)(unsafe.Add(a, uint32(Z)))
	cU = float64(0)
	A = base.F64_gt(cT, cU) | base.F64_lt(cT, cU)
v:
	if A != 0 {
		goto c
	}
	goto u
bE:
	aJ = *(*float64)(unsafe.Add(a, uint32(Z)))
	if as&-129 == 67 {
		eS = 0
		eT = *(*int32)(unsafe.Add(a, _consts[0]))
		eU = *(*int32)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(aJ))))
		A = base.B2i32(eU != eS)
		goto v
	}
	if as == 4 {
		A = base.F64_ne(aJ, float64(0))
		goto v
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aJ) != 0)
	goto v
bD:
	if at == 0 {
		goto b
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jK
	aa = b + 1776
	au = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if au != 1 {
		goto bF
	}
	cX = *(*float64)(unsafe.Add(a, uint32(aa)))
	cY = float64(0)
	B = base.F64_gt(cX, cY) | base.F64_lt(cX, cY)
w:
	if B == 0 {
		goto b
	}
	goto c
bF:
	aK = *(*float64)(unsafe.Add(a, uint32(aa)))
	if au&-129 == 67 {
		eW = 0
		eX = *(*int32)(unsafe.Add(a, _consts[0]))
		eY = *(*int32)(unsafe.Add(a, uint32(eX+base.I32_trunc_sat_f64_u(aK))))
		B = base.B2i32(eY != eW)
		goto w
	}
	if au == 4 {
		B = base.F64_ne(aK, float64(0))
		goto w
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0)
	goto w
bp:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jS
	Fn749(m, b+5312, b+1744)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto bq
br:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kh
	Fn2110(m, b+2944, b+1648, 108584, 1255104)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kn
	Fn1300(m, b+5312, b+1632, b+1616, b+1600)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kp
	goto bz
bs:
	e8 = Fn2003(m, a5, a4)
	a = m.M
	r = e8
	goto bt
r:
	L = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto W
bu:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto r
	}
bG:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	a9 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bH:
	L = base.I64_extend_i32_u(a9) | -2212217395085312
	goto W
bv:
	b4 = 9221120237041090560
	goto bw
X:
	e9 = 0
	a7 = Fn1981(m, e9, 4)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = a7 + fa
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(h, float64(0))
	if uint64(b5) < 4294967296 {
		goto bI
	}
	a8 = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	a9 = a7
	goto bH
bI:
	a8 = 1
	goto bJ
bx:
	b6 = -2243003720663040
	goto by
h:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kZ
	Fn856(m, b+5312, b+1376, b+1360)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = k1
	goto J
aw:
	if ad != 1 {
		goto h
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if kV != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(c0, mZ)
	goto J
K:
	k7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = la
	Fn2110(m, b+5312, b+1296, 88800, 1112976)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ca
	lb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b9
	Fn411(m, b+5312, l2, b+1280, b+1264)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto j
ay:
	if av == 0 {
		goto j
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = k6
	ae = b + 1312
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aw != 1 {
		goto bK
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(ae)))
	c4 = float64(0)
	E = base.F64_gt(c3, c4) | base.F64_lt(c3, c4)
x:
	if E == 0 {
		goto j
	}
	goto K
bK:
	aL = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aw&-129 == 67 {
		fx = 0
		fy = *(*int32)(unsafe.Add(a, _consts[0]))
		fz = *(*int32)(unsafe.Add(a, uint32(fy+base.I32_trunc_sat_f64_u(aL))))
		E = base.B2i32(fz != fx)
		goto x
	}
	if aw == 4 {
		E = base.F64_ne(aL, float64(0))
		goto x
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto x
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	m1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	be = base.I32_trunc_sat_f64_u(m1)
	if be != 0 {
		goto bL
	}
	c5 = float64(0)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = c5
	if be == 0 {
		goto aB
	}
	goto aA
bL:
	c5 = float64(1)
	goto bM
L:
	lp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lq
	Fn2110(m, b+5312, b+1184, 88688, 1113120)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cc
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lr
	if base.I32_wrap_i64(cc) != 1 {
		goto bN
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lt
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(m2, float64(-1))
	lw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lw
	cd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cd
	if base.I32_wrap_i64(cd) == 0 {
		goto ai
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lA
	Fn727(m, b+5312, b+1152, 88688, b+1136, 1113192, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	da = float64(0)
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_eq(m3, da) != 0 {
		goto bP
	}
	db = da
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = db
	goto k
aC:
	if ax == 0 {
		goto k
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lo
	af = b + 1200
	ay = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if ay != 1 {
		goto bR
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(af)))
	c9 = float64(0)
	F = base.F64_gt(c8, c9) | base.F64_lt(c8, c9)
y:
	if F == 0 {
		goto k
	}
	goto L
bR:
	aM = *(*float64)(unsafe.Add(a, uint32(af)))
	if ay&-129 == 67 {
		fE = 0
		fF = *(*int32)(unsafe.Add(a, _consts[0]))
		fG = *(*int32)(unsafe.Add(a, uint32(fF+base.I32_trunc_sat_f64_u(aM))))
		F = base.B2i32(fG != fE)
		goto y
	}
	if ay == 4 {
		F = base.F64_ne(aM, float64(0))
		goto y
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto y
bN:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lv
	Fn749(m, b+5312, b+1168)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bO
bP:
	db = float64(1)
	goto bQ
M:
	lG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lH
	Fn2110(m, b+5312, b+1104, 4208, 1111176)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lJ
	Fn2110(m, b+5296, b+1088, 88744, 1111248)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lP
	Fn422(m, b+5280, l2, b+1072, b+1056, b+1040)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto l
aD:
	if az == 0 {
		goto l
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lF
	ag = b + 1120
	aA = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aA != 1 {
		goto bS
	}
	de = *(*float64)(unsafe.Add(a, uint32(ag)))
	df = float64(0)
	G = base.F64_gt(de, df) | base.F64_lt(de, df)
z:
	if G == 0 {
		goto l
	}
	goto M
bS:
	aN = *(*float64)(unsafe.Add(a, uint32(ag)))
	if aA&-129 == 67 {
		fK = 0
		fL = *(*int32)(unsafe.Add(a, _consts[0]))
		fM = *(*int32)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(aN))))
		G = base.B2i32(fM != fK)
		goto z
	}
	if aA == 4 {
		G = base.F64_ne(aN, float64(0))
		goto z
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aN) != 0)
	goto z
aE:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lW
	Fn1308(m, b+5312, b+976)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cg
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = lX
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	bf = base.B2i32(cg != 1)
	dh = m6
	goto aF
au:
	my = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mz
	goto d
ab:
	f5 = Fn2003(m, bk, bi)
	a = m.M
	s = f5
	goto ac
e:
	N = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto E
ad:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
bT:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bo = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bU:
	N = base.I64_extend_i32_u(bo) | -2212217395085312
	goto E
ae:
	cp = 9221120237041090560
	goto af
Y:
	f6 = 0
	bm = Fn1981(m, f6, 4)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bm + f7
	cq = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(i, float64(0))
	if uint64(cq) < 4294967296 {
		goto bV
	}
	bn = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bn
	bo = bm
	goto bU
bV:
	bn = 1
	goto bW
ag:
	cr = -2243003720663040
	goto ah
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ad-(b+784)) < 131073 {
		goto f
	}
	Fn474(m, b+784)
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
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2110(m, b+768, b+576, 88744, 1096776)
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
	Fn411(m, b+2848, l1, b+560, b+544)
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
	Fn727(m, b+752, b+528, 88760, b+512, 1096848, 1)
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
	Fn2110(m, b+2848, b+496, 88784, 1096920)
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
	Fn727(m, b+2848, b+480, 88784, b+464, 1096992, 1)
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
	Fn2110(m, b+2848, b+128, 88688, 1110816)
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
	Fn727(m, b+2848, b+96, 88688, b+80, 1110888, 1)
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
	Fn2110(m, b+2848, b+64, 88688, 1110960)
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
	Fn2001(m, 42, 72808)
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
	Fn2001(m, 42, 72808)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2001(m, 42, 72808)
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
	Fn1308(m, b+2848, b+448)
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
	Fn2110(m, b+2848, b+288, 88800, 1097064)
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
	Fn411(m, b+2848, l1, b+272, b+256)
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
	D = Fn1981(m, aA, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + aB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 310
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
	Fn286(m, b+2848, b+240, l1, b+224, b+208, b+192, b+176, b+160, b+144)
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
	ap = Fn2105(m, b+432, b+416)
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
	Fn697(m, b+2848, b+368, b+352)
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
	Fn1301(m, b+704, b+336, b+320)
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
	Fn1095(m, b+2848, b+304, f)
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
	Fn1301(m, b+2848, b+400, b+384)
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
	Fn749(m, b+2832, b+112)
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
	Fn2110(m, b+2848, b+16, 88744, 1111032)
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
	Fn2110(m, b+2848, b, 4208, 1111104)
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
	aJ = Fn2105(m, b+48, b+32)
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
func Fn426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, gi, b, c8, l, n, o, p, q, r, s, t, c9, gj, gk, gl int32
	var da, db, gm, gn, dc, bH, bI, as, dd, gp, gq, de, gr, df, gs, dg int32
	var dh, di, gt, gu, bJ, gv, gw, gx, aO, gy, bK, gz, gA, gB, aP, gC int32
	var gD, gE, gF, gG, bL, gH, gI, gJ, aQ, T, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, bM, g0, g1, g2, aR, g3 int32
	var U, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, V, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, bN, hD, hE, hF, aS, W, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bO, hW, hX, hY, aT int32
	var hZ, X, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, Y, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, bP, iz, iA, iB, aU, iC, iD, iE, Z, aV, H int32
	var I, J, K, L, N, O, P, iF, iG, iH, iI, bQ, iJ, iK, iL, aW int32
	var iM, iN, iO, iP, d, c, e, f, h, i, k, j, iQ, iR, iS, iT int32
	var bR, iU, iV, iW, aX, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, dj, i9, dk, dl, bS, aY, ja, jb, jc, jd, aZ, je, jf, a0, dm int32
	var dn, do, y, jg, dp, jh, ji, aa, jj, at, bT, dq, bU, jk, jl, jm int32
	var bV, bW, bX, jn, jo, dr, ds, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var dt, jy, du, jz, jA, jB, dv, jC, dw, bY, au, a1, jD, jE, jF, bZ int32
	var aq, a2, dx, dy, dz, jG, dA, a3, jH, a4, dB, jI, a5, dC, av, dD int32
	var dE, aw, b0, jJ, b1, b2, jK, dF, b3, a6, dG, jL, b4, dH, dI, jM int32
	var jN, jO, u, v, w, x, ab, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, b5, j5, j6, j7, a7, j8, ac, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, ad int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, dJ, dK, b6, a8, kL, kM, kN, kO, ar, dL, kP int32
	var a9, kQ, kR, dM, b7, ba, bb, kS, kT, kU, b8, bc, bd, dN, dO, dP int32
	var kV, dQ, be, kW, bf, dR, kX, bg, dS, ax, dT, dU, ay, b9, kY, ca int32
	var cb, kZ, dV, cc, bh, dW, k0, cd, dX, dY, ce, cf, k1, k2, k3, az int32
	var aA, aB, aC, aD, k4, k5, k6, k7, k8, k9, dZ, la, d0, d1, cg, bi int32
	var lb, lc, ld, le, bj, lf, lg, bk, d2, d3, d4, lh, z, A, B, C int32
	var D, E, F, G, li, ae, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, ch, lz, lA, lB, bl, af, lC, lD, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, d5, lS, d6, d7 int32
	var ci, bm, lT, lU, lV, lW, bn, lX, lY, bo, d8, d9, ea, eb, bp, lZ int32
	var ec, l4, l5, ag, l6, aE, cj, ed, ck, l7, l8, l9, cl, cm, cn, ma int32
	var mb, ee, ef, mc, md, eg, me, eh, ei, co, bq, mf, mg, mh, mi, br int32
	var mj, mk, bs, ej, ek, el, ml, mm, em, en, cp, eo, ep, mn, cq, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my int32
	var g, mz, mA, eq, er, bt, es, mB, mC, cr, mD, mE, bu, et, mF, mG int64
	var cs, eu, ev, mH, mI, mJ, mK, mL, mM, ew, ex, mN, mO, ct, mP, mQ int64
	var mR, cu, ah, mS, mT, cv, ey, ez, mU, mV, eA, eB, mW, mX, mY, mZ int64
	var m0, bv, aF, m1, m2, cw, m3, m4, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, eC, ne, nf, ng, bw, eD, nh, ni, cx, ai, nj, nk, cy, eE, eF int64
	var nl, nm, nn, no, eG, eH, np, nq, nr, ns, nt, bx, aG, nu, nv, cz int64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, eI, nJ, eJ int64
	var nK, nL, cA, nM, nN, eK, eL, nO, nP, nQ, nR, eM, nS, eN, nT, nU int64
	var nV, nW, nX, nY, eO, nZ, n0, cB, n1, n2, eP, eQ, n3, n4, n5, n6 int64
	var n7, n8, eR, n9, eS, oa, ob, oc, od, oe, of, cC, og, oh, oi, cD int64
	var oj, ok, cE, cF, cG, cH, eT, eU, ol, om, cI, cJ, eV, eW, on, oo int64
	var eX, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int64
	var eY, oE, oF, oG, oH, oI, eZ, e0, oJ, e1, oK, oL, oM, e2, e3, oN int64
	var oO, oP, oQ, e4, e5, oR, oS, cK, oT, oU, e6, oV, e7, e8, oW, oX int64
	var oY, oZ, o0, o1, o2, o3, e9, o4, o5, o6, o7, o8, o9, pa, fa, fb int64
	var fc, pb, fd, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po int64
	var pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE int64
	var aj, pF, pG, cL, fe, ff, pH, pI, pJ, fg, fh, pK, pL, pM, aH, aI int64
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, cM, pX, pY, fi, fj, cN int64
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, fk, fl, p8, p9, fm, fn, qa int64
	var cO, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int64
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV int64
	var qW, qX, qY, qZ, q0, q1, fo, fp, q2, q3, q4, q5, S, q6, q7, cP int64
	var q8, q9, ra, rb, rc, rd, fq, fr, re, fs, rf, rg, rh, by, ri, rj int64
	var rk, rl, rm, rn, ft, fu, bz, ro, rp, rq, fv int64
	var fw, fx, fy, fz, cQ, fA, fB, fC, fD, cR, fE, fF, fG, fH, cS, aJ float64
	var fI, fJ, fK, fL, cT, cU, bA, rr, rs, fM, fN, fO, fP, cV, aK, fQ float64
	var fR, fS, fT, cW, cX, bB, rt, ru, fU, fV, fW, fX, cY, rv, fY, fZ float64
	var f0, f1, cZ, rw, f2, f3, f4, f5, c0, rx, ry, rz, rA, rB, f6, rC float64
	var rD, rE, rF, rG, rH, rI, f7, rJ, aL, rK, an, aM, rL, rM, bC, bD float64
	var ak, f8, c1, f9, ao, ga, gb, gc, c2, rN, rO, aN, bE, rP, rQ, rR float64
	var c3, c4, Q, rS, c5, rT, ap, rU, bF, bG, al, gd, c6, ge, am, gf float64
	var gg, c7, gh, rV float64
	_, _, _, _, _, _ = gl, gn, gp, k8, li, mx
	R = 0
	gi = m.G0
	b = gi - 5920
	m.G0 = b
	c8 = -1
	l = R
	n = R
	o = R
	p = R
	q = R
	r = R
	s = R
	t = R
	c9 = R
ar:
	if c8 == 1 {
		di = c9
		goto I
	}
	if 33030144 <= uint32(b+3776) {
		goto J
	}
	gj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(gj-(b+3776)) < 131073 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	Fn474(m, b+3776)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
J:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = g
	gl = 0
	da = *(*int32)(unsafe.Add(a, _consts[50]))
	db = da + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = g
	gm = *(*int32)(unsafe.Add(a, _consts[51]))
	if da < gm {
		df = db
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	gn = 0
	dc = *(*int32)(unsafe.Add(a, _consts[50]))
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	if dc <= bH {
		dd = bH
		goto as
	}
	bI = bH
at:
	if bI != 0 {
		goto au
	}
	as = 8
av:
	if as < dc {
		bI = as
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = as
	dd = as
as:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[52]))
	de = Fn470(m, gq, dd*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = de
	if de != 0 {
		goto aw
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	m.G0 = b + 5920
	return
ax:
	mx = 0
	my = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = my + -1
	goto L
b:
	goto ax
a:
	mm = int32(m.ExcTag)
	rq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if mm == 0 {
		goto ay
	}
	m.ExcPending = 1
az:
	return
I:
	if di != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mA
	Fn2110(m, b+3744, b+2072, 85864, 1098936)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = er
	Fn2110(m, b+3328, b+2056, 88880, 1099008)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bt
	es = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bt
	if 1 < uint64(bt+-1) {
		goto aB
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fx = float64(0)
	if base.F64_gt(fw, fx)|base.F64_lt(fw, fx) == 1 {
		goto M
	}
	goto b
K:
	gs = *(*int32)(unsafe.Add(a, _consts[52]))
	dg = gs + df*164 + -164
	dh = b + 2140
	if dh == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	di = 0
	goto I
aw:
	gr = *(*int32)(unsafe.Add(a, _consts[50]))
	df = gr
	goto K
au:
	as = bI << 1
	goto av
aC:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	S = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	li = base.B2i32(S&-129 != 67)
	if S&-129 != 67 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	ae = base.I32_trunc_sat_f64_u(am)
	lj = *(*int32)(unsafe.Add(a, _consts[6]))
	if lj != ae {
		goto aE
	}
	lk = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = lk
aE:
	ll = *(*int32)(unsafe.Add(a, _consts[8]))
	if ll != ae {
		goto aF
	}
	lm = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = lm
aF:
	ln = *(*int32)(unsafe.Add(a, _consts[10]))
	if ln != ae {
		goto aG
	}
	lo = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = lo
aG:
	lp = *(*int32)(unsafe.Add(a, _consts[12]))
	if lp != ae {
		goto aH
	}
	lq = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = lq
aH:
	lr = *(*int32)(unsafe.Add(a, _consts[14]))
	if lr != ae {
		goto aI
	}
	ls = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ls
aI:
	lt = *(*int32)(unsafe.Add(a, _consts[16]))
	if lt != ae {
		goto aJ
	}
	lu = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lu
aJ:
	lv = *(*int32)(unsafe.Add(a, _consts[18]))
	if lv != ae {
		goto aK
	}
	lw = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lw
aK:
	lx = *(*int32)(unsafe.Add(a, _consts[20]))
	if lx != ae {
		goto aL
	}
	ly = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ly
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = am
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q7
	ch = b + 136
	cP = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	if cP != 1 {
		goto aN
	}
	gf = *(*float64)(unsafe.Add(a, uint32(ch)))
	gg = float64(0)
	bl = base.F64_gt(gf, gg) | base.F64_lt(gf, gg)
k:
	if bl == 0 {
		goto l
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = q9
	if S&-129 != 67 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	af = base.I32_trunc_sat_f64_u(am)
	lC = *(*int32)(unsafe.Add(a, _consts[6]))
	if lC != af {
		goto aO
	}
	lD = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = lD
aO:
	lE = *(*int32)(unsafe.Add(a, _consts[8]))
	if lE != af {
		goto aP
	}
	lF = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = lF
aP:
	lG = *(*int32)(unsafe.Add(a, _consts[10]))
	if lG != af {
		goto aQ
	}
	lH = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = lH
aQ:
	lI = *(*int32)(unsafe.Add(a, _consts[12]))
	if lI != af {
		goto aR
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = lJ
aR:
	lK = *(*int32)(unsafe.Add(a, _consts[14]))
	if lK != af {
		goto aS
	}
	lL = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = lL
aS:
	lM = *(*int32)(unsafe.Add(a, _consts[16]))
	if lM != af {
		goto aT
	}
	lN = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = lN
aT:
	lO = *(*int32)(unsafe.Add(a, _consts[18]))
	if lO != af {
		goto aU
	}
	lP = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = lP
aU:
	lQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if lQ != af {
		goto m
	}
	lR = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = lR
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	d5 = b + 2288
	lS = 2
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1)+uint32(_consts[23]))))
	ci = d6 * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[24])))
	lT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	if uint32(lT) <= uint32(bm) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[24]))) = bm + d7
	lU = *(*int32)(unsafe.Add(a, _consts[26]))
	lV = 7
	*(*uint8)(unsafe.Add(a, uint32(lU+int32(uint32(bm)>>4)))) = uint8(lV)
	bn = bm
aW:
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(d5))) = base.F64_convert_i32_u(bn)
	lX = 0
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = lY + bn
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(lS)
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(lX)
	*(*int64)(unsafe.Add(a, uint32(bo)+4)) = 65536
	d8 = bn + 16
	d9 = 2147483647
	if uint32(d8) < uint32(d9) {
		goto aX
	}
	ea = d9
aY:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ea
	rc = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = rd
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	rV = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	bp = eb + base.I32_trunc_sat_f64_u(rV)
	*(*uint8)(unsafe.Add(a, uint32(bp)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(bp)+24)) = am
	lZ = 1
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(lZ)
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[56])))
	if ec != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	l4 = 0
	l5 = m.G0
	ag = l5 - 32
	m.G0 = ag
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[57])))
	cj = Fn2071(m, aE, aE)
	a = m.M
	ed = aE << 3
	if ed == l4 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	l7 = *(*int32)(unsafe.Add(a, uint32(ck+cj)+4))
	base.MemoryCopy(m, ck+l7, ck+89296, ed)
a0:
	if aE < 1 {
		goto a1
	}
	l8 = 0
	l9 = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = 89296
	cm = l8
	cn = l9
a2:
	fq = *(*int64)(unsafe.Add(a, uint32(cn+cl)))
	if fq&-8796093022208 != -1618481116086272 {
		ee = cn
		goto a3
	}
	ma = Fn2080(m, base.I32_wrap_i64(fq))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ag)+16)) = base.F64_convert_i32_u(ma)
	fr = 72
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = fr
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = fr
	re = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = re
	Fn2077(m, cj, cm, ag)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = mb
a3:
	ef = cm + 1
	if aE != ef {
		cl = cl + 8
		cm = ef
		cn = ee
		goto a2
	}
a1:
	m.G0 = ag + 32
	fs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fs
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fs
	Fn1003(m, b+2256, b+120, 1055304, b+104)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
a4:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	rk = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rl
	Fn1300(m, b+2240, b+88, b+72, b+56)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
aA:
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = k9 + -1
	qY = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = qY
	qZ = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = q1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	dZ = b + 2160
	la = 2
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[23]))))
	cg = d0 * 12
	bi = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[24])))
	lb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[25])))
	if uint32(lb) <= uint32(bi) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[24]))) = bi + d1
	lc = *(*int32)(unsafe.Add(a, _consts[26]))
	ld = 7
	*(*uint8)(unsafe.Add(a, uint32(lc+int32(uint32(bi)>>4)))) = uint8(ld)
	bj = bi
a6:
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dZ))) = base.F64_convert_i32_u(bj)
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = lg + bj
	*(*uint16)(unsafe.Add(a, uint32(bk)+2)) = uint16(la)
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(lf)
	*(*int64)(unsafe.Add(a, uint32(bk)+4)) = 65536
	d2 = bj + 16
	d3 = 2147483647
	if uint32(d2) < uint32(d3) {
		goto a7
	}
	d4 = d3
a8:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = d4
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	q2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fo
	Fn280(m, b+2144, l1, b+2120, b+2104, b+2088)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mE
	Fn2110(m, b+3312, b+2024, 85896, 1099080)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bu
	et = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bu
	if 1 < uint64(bu+-1) {
		goto a9
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fB = float64(0)
	if base.F64_gt(fA, fB)|base.F64_lt(fA, fB) == 1 {
		goto N
	}
	goto b
aB:
	if bt == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mC
	bJ = b + 2040
	cr = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	if cr != 1 {
		goto ba
	}
	fy = *(*float64)(unsafe.Add(a, uint32(bJ)))
	fz = float64(0)
	aO = base.F64_gt(fy, fz) | base.F64_lt(fy, fz)
n:
	if aO == 0 {
		goto b
	}
	goto M
ba:
	cQ = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if cr&-129 == 67 {
		gv = 0
		gw = *(*int32)(unsafe.Add(a, _consts[0]))
		gx = *(*int32)(unsafe.Add(a, uint32(gw+base.I32_trunc_sat_f64_u(cQ))))
		aO = base.B2i32(gx != gv)
		goto n
	}
	if cr == 4 {
		aO = base.F64_ne(cQ, float64(0))
		goto n
	}
	aO = base.B2i32(base.I32_trunc_sat_f64_u(cQ) != 0)
	goto n
N:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+3768))
	if gC != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	Fn2001(m, 42, 72808)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto d
a9:
	if bu == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mG
	bK = b + 2008
	cs = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	if cs != 1 {
		goto bc
	}
	fC = *(*float64)(unsafe.Add(a, uint32(bK)))
	fD = float64(0)
	aP = base.F64_gt(fC, fD) | base.F64_lt(fC, fD)
o:
	if aP == 0 {
		goto b
	}
	goto N
bc:
	cR = *(*float64)(unsafe.Add(a, uint32(bK)))
	if cs&-129 == 67 {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[0]))
		gB = *(*int32)(unsafe.Add(a, uint32(gA+base.I32_trunc_sat_f64_u(cR))))
		aP = base.B2i32(gB != gz)
		goto o
	}
	if cs == 4 {
		aP = base.F64_ne(cR, float64(0))
		goto o
	}
	aP = base.B2i32(base.I32_trunc_sat_f64_u(cR) != 0)
	goto o
bb:
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eu
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eu
	Fn727(m, b+3296, b+1992, 85896, b+1976, 1099152, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = mK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mM
	Fn2110(m, b+3264, b+1960, 86224, 1099224)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mO
	Fn2110(m, b+3248, b+1944, 88264, 1099296)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ct
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = mP
	if 1 < uint64(ct+-1) {
		goto bd
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) == 1 {
		goto O
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ng
	Fn2110(m, b+3152, b+1752, 88280, 1099440)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bw
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bw
	if 1 < uint64(bw+-1) {
		goto be
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fN = float64(0)
	if base.F64_gt(fM, fN)|base.F64_lt(fM, fN) == 1 {
		goto P
	}
g:
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(eJ+-1) {
		goto bf
	}
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) != 1 {
		goto p
	}
	z = l
	A = n
	B = o
	C = p
	D = q
	E = r
	F = s
	G = t
	goto c
O:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if ah&-129 != 67 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	T = base.I32_trunc_sat_f64_u(aJ)
	gK = *(*int32)(unsafe.Add(a, _consts[6]))
	if gK != T {
		goto bg
	}
	gL = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = gL
bg:
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	if gM != T {
		goto bh
	}
	gN = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gN
bh:
	gO = *(*int32)(unsafe.Add(a, _consts[10]))
	if gO != T {
		goto bi
	}
	gP = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gP
bi:
	gQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if gQ != T {
		goto bj
	}
	gR = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gR
bj:
	gS = *(*int32)(unsafe.Add(a, _consts[14]))
	if gS != T {
		goto bk
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gT
bk:
	gU = *(*int32)(unsafe.Add(a, _consts[16]))
	if gU != T {
		goto bl
	}
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gV
bl:
	gW = *(*int32)(unsafe.Add(a, _consts[18]))
	if gW != T {
		goto bm
	}
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = gX
bm:
	gY = *(*int32)(unsafe.Add(a, _consts[20]))
	if gY != T {
		goto Q
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gZ
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ah
	if 1 < uint64(ah+-1) {
		goto bn
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	fJ = float64(0)
	if base.F64_gt(fI, fJ)|base.F64_lt(fI, fJ) == 1 {
		goto R
	}
	aF = ah
	bA = aJ
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = m2
	Fn2110(m, b+3184, b+1832, 88264, 1099368)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cw
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = m3
	if aF&4294967167 != 67 {
		goto bo
	}
	if cw&4294967167 != 67 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = m7
	Fn2086(m, b+3632, b+1784, b+1768)
	a = m.M
S:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eC
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ne
	if eC&-129 != 67 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	rs = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	V = base.I32_trunc_sat_f64_u(rs)
	hm = *(*int32)(unsafe.Add(a, _consts[6]))
	if hm != V {
		goto bp
	}
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = hn
bp:
	ho = *(*int32)(unsafe.Add(a, _consts[8]))
	if ho != V {
		goto bq
	}
	hp = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hp
bq:
	hq = *(*int32)(unsafe.Add(a, _consts[10]))
	if hq != V {
		goto br
	}
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = hr
br:
	hs = *(*int32)(unsafe.Add(a, _consts[12]))
	if hs != V {
		goto bs
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ht
bs:
	hu = *(*int32)(unsafe.Add(a, _consts[14]))
	if hu != V {
		goto bt
	}
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hv
bt:
	hw = *(*int32)(unsafe.Add(a, _consts[16]))
	if hw != V {
		goto bu
	}
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hx
bu:
	hy = *(*int32)(unsafe.Add(a, _consts[18]))
	if hy != V {
		goto bv
	}
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hz
bv:
	hA = *(*int32)(unsafe.Add(a, _consts[20]))
	if hA != V {
		goto bw
	}
	hB = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hB
bw:
	goto f
bd:
	if ct == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = mR
	bL = b + 1928
	cu = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	if cu != 1 {
		goto bx
	}
	fG = *(*float64)(unsafe.Add(a, uint32(bL)))
	fH = float64(0)
	aQ = base.F64_gt(fG, fH) | base.F64_lt(fG, fH)
s:
	if aQ == 0 {
		goto f
	}
	goto O
bx:
	cS = *(*float64)(unsafe.Add(a, uint32(bL)))
	if cu&-129 == 67 {
		gH = 0
		gI = *(*int32)(unsafe.Add(a, _consts[0]))
		gJ = *(*int32)(unsafe.Add(a, uint32(gI+base.I32_trunc_sat_f64_u(cS))))
		aQ = base.B2i32(gJ != gH)
		goto s
	}
	if cu == 4 {
		aQ = base.F64_ne(cS, float64(0))
		goto s
	}
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(cS) != 0)
	goto s
R:
	if ah&4294967167 != 67 {
		goto by
	}
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ey
	ez = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	Fn2086(m, b+3648, b+1864, b+1848)
	a = m.M
bz:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = m0
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bv
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if bv&-129 != 67 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	U = base.I32_trunc_sat_f64_u(cU)
	g4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if g4 != U {
		goto bA
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = g5
bA:
	g6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if g6 != U {
		goto bB
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = g7
bB:
	g8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if g8 != U {
		goto bC
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = g9
bC:
	ha = *(*int32)(unsafe.Add(a, _consts[12]))
	if ha != U {
		goto bD
	}
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = hb
bD:
	hc = *(*int32)(unsafe.Add(a, _consts[14]))
	if hc != U {
		goto bE
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hd
bE:
	he = *(*int32)(unsafe.Add(a, _consts[16]))
	if he != U {
		goto bF
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hf
bF:
	hg = *(*int32)(unsafe.Add(a, _consts[18]))
	if hg != U {
		goto bG
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hh
bG:
	hi = *(*int32)(unsafe.Add(a, _consts[20]))
	if hi != U {
		goto T
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hj
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = cU
	aF = bv
	bA = cU
	goto q
bn:
	if ah == 0 {
		aF = ah
		bA = aJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mT
	bM = b + 1912
	cv = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	if cv != 1 {
		goto bH
	}
	fK = *(*float64)(unsafe.Add(a, uint32(bM)))
	fL = float64(0)
	aR = base.F64_gt(fK, fL) | base.F64_lt(fK, fL)
t:
	if aR == 0 {
		aF = ah
		bA = aJ
		goto q
	}
	goto R
bH:
	cT = *(*float64)(unsafe.Add(a, uint32(bM)))
	if cv&-129 == 67 {
		g0 = 0
		g1 = *(*int32)(unsafe.Add(a, _consts[0]))
		g2 = *(*int32)(unsafe.Add(a, uint32(g1+base.I32_trunc_sat_f64_u(cT))))
		aR = base.B2i32(g2 != g0)
		goto t
	}
	if cv == 4 {
		aR = base.F64_ne(cT, float64(0))
		goto t
	}
	aR = base.B2i32(base.I32_trunc_sat_f64_u(cT) != 0)
	goto t
by:
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eA
	eB = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eA
	Fn856(m, b+3216, b+1896, b+1880)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mZ
	goto bz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nb
	Fn856(m, b+3168, b+1816, b+1800)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nd
	goto S
bo:
	if aF != 1 {
		goto r
	}
	if cw != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	rr = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_add(bA, rr)
	goto S
P:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if ai&-129 != 67 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	W = base.I32_trunc_sat_f64_u(aK)
	hG = *(*int32)(unsafe.Add(a, _consts[6]))
	if hG != W {
		goto bI
	}
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = hH
bI:
	hI = *(*int32)(unsafe.Add(a, _consts[8]))
	if hI != W {
		goto bJ
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hJ
bJ:
	hK = *(*int32)(unsafe.Add(a, _consts[10]))
	if hK != W {
		goto bK
	}
	hL = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = hL
bK:
	hM = *(*int32)(unsafe.Add(a, _consts[12]))
	if hM != W {
		goto bL
	}
	hN = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = hN
bL:
	hO = *(*int32)(unsafe.Add(a, _consts[14]))
	if hO != W {
		goto bM
	}
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = hP
bM:
	hQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if hQ != W {
		goto bN
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hR
bN:
	hS = *(*int32)(unsafe.Add(a, _consts[18]))
	if hS != W {
		goto bO
	}
	hT = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hT
bO:
	hU = *(*int32)(unsafe.Add(a, _consts[20]))
	if hU != W {
		goto U
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hV
U:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ai
	if 1 < uint64(ai+-1) {
		goto bP
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	fR = float64(0)
	if base.F64_gt(fQ, fR)|base.F64_lt(fQ, fR) == 1 {
		goto V
	}
	aG = ai
	bB = aK
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = nv
	Fn2110(m, b+3072, b+1640, 88280, 1099512)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cz
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nw
	if aG&4294967167 != 67 {
		goto bQ
	}
	if cz&4294967167 != 67 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nA
	Fn2086(m, b+3056, b+1592, b+1576)
	a = m.M
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nC
W:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nJ
	if eI&-129 != 67 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	ru = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	Y = base.I32_trunc_sat_f64_u(ru)
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	if ij != Y {
		goto bR
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ik
bR:
	il = *(*int32)(unsafe.Add(a, _consts[8]))
	if il != Y {
		goto bS
	}
	im = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = im
bS:
	in = *(*int32)(unsafe.Add(a, _consts[10]))
	if in != Y {
		goto bT
	}
	io = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = io
bT:
	ip = *(*int32)(unsafe.Add(a, _consts[12]))
	if ip != Y {
		goto bU
	}
	iq = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = iq
bU:
	ir = *(*int32)(unsafe.Add(a, _consts[14]))
	if ir != Y {
		goto bV
	}
	is = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = is
bV:
	it = *(*int32)(unsafe.Add(a, _consts[16]))
	if it != Y {
		goto bW
	}
	iu = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = iu
bW:
	iv = *(*int32)(unsafe.Add(a, _consts[18]))
	if iv != Y {
		goto bX
	}
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = iw
bX:
	ix = *(*int32)(unsafe.Add(a, _consts[20]))
	if ix != Y {
		goto bY
	}
	iy = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iy
bY:
	goto g
be:
	if bw == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ni
	bN = b + 1736
	cx = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if cx != 1 {
		goto bZ
	}
	fO = *(*float64)(unsafe.Add(a, uint32(bN)))
	fP = float64(0)
	aS = base.F64_gt(fO, fP) | base.F64_lt(fO, fP)
w:
	if aS == 0 {
		goto g
	}
	goto P
bZ:
	cV = *(*float64)(unsafe.Add(a, uint32(bN)))
	if cx&-129 == 67 {
		hD = 0
		hE = *(*int32)(unsafe.Add(a, _consts[0]))
		hF = *(*int32)(unsafe.Add(a, uint32(hE+base.I32_trunc_sat_f64_u(cV))))
		aS = base.B2i32(hF != hD)
		goto w
	}
	if cx == 4 {
		aS = base.F64_ne(cV, float64(0))
		goto w
	}
	aS = base.B2i32(base.I32_trunc_sat_f64_u(cV) != 0)
	goto w
V:
	if ai&4294967167 != 67 {
		goto b0
	}
	eE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eE
	eF = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eE
	Fn2086(m, b+3136, b+1672, b+1656)
	a = m.M
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = no
b1:
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = nt
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bx
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if bx&-129 != 67 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	X = base.I32_trunc_sat_f64_u(cX)
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if h0 != X {
		goto b2
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = h1
b2:
	h2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if h2 != X {
		goto b3
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = h3
b3:
	h4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if h4 != X {
		goto b4
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = h5
b4:
	h6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if h6 != X {
		goto b5
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = h7
b5:
	h8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if h8 != X {
		goto b6
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = h9
b6:
	ia = *(*int32)(unsafe.Add(a, _consts[16]))
	if ia != X {
		goto b7
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ib
b7:
	ic = *(*int32)(unsafe.Add(a, _consts[18]))
	if ic != X {
		goto b8
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = id
b8:
	ie = *(*int32)(unsafe.Add(a, _consts[20]))
	if ie != X {
		goto X
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ig
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = cX
	aG = bx
	bB = cX
	goto u
bP:
	if ai == 0 {
		aG = ai
		bB = aK
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nk
	bO = b + 1720
	cy = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	if cy != 1 {
		goto b9
	}
	fS = *(*float64)(unsafe.Add(a, uint32(bO)))
	fT = float64(0)
	aT = base.F64_gt(fS, fT) | base.F64_lt(fS, fT)
x:
	if aT == 0 {
		aG = ai
		bB = aK
		goto u
	}
	goto V
b9:
	cW = *(*float64)(unsafe.Add(a, uint32(bO)))
	if cy&-129 == 67 {
		hW = 0
		hX = *(*int32)(unsafe.Add(a, _consts[0]))
		hY = *(*int32)(unsafe.Add(a, uint32(hX+base.I32_trunc_sat_f64_u(cW))))
		aT = base.B2i32(hY != hW)
		goto x
	}
	if cy == 4 {
		aT = base.F64_ne(cW, float64(0))
		goto x
	}
	aT = base.B2i32(base.I32_trunc_sat_f64_u(cW) != 0)
	goto x
b0:
	eG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eG
	eH = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	np = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eG
	Fn856(m, b+3104, b+1704, b+1688)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ns
	goto b1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nG
	Fn856(m, b+3040, b+1624, b+1608)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nI
	goto W
bQ:
	if aG != 1 {
		goto v
	}
	if cz != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	rt = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_add(bB, rt)
	goto W
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nN
	Fn2110(m, b+3024, b+1544, 88304, 1099584)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eL
	Fn1323(m, b+3616, b+1528)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nP
	Fn1309(m, b+3600, b+1512)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = Z + l1
	H = l
	I = n
	J = o
	K = p
	L = q
	N = r
	O = s
	P = t
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nR
	Fn2110(m, b+3008, b+1496, 85912, 1099656)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = eM
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 0
	eN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = eN
	if eM != eN {
		goto cb
	}
	rv = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.F64_gt(rv, float64(0)) == 0 {
		z = H
		A = I
		B = J
		C = K
		D = L
		E = N
		F = O
		G = P
		goto c
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nY
	Fn2110(m, b+3680, b+1448, 4384, 1099728)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(eO+-1) {
		goto cd
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	fZ = float64(0)
	if base.F64_gt(fY, fZ)|base.F64_lt(fY, fZ) == 1 {
		z = H
		A = I
		B = J
		C = K
		D = L
		E = N
		F = O
		G = P
		goto c
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n2
	Fn2110(m, b+2992, b+1416, 4392, 1099800)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eQ
	Fn2110(m, b+3664, b+1400, 88320, 1099872)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n4
	Fn1323(m, b+3584, b+1384)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n6
	Fn1309(m, b+3568, b+1368)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d = H
	c = I
	e = J
	f = K
	h = L
	i = N
	k = O
	j = P
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n8
	Fn2110(m, b+2976, b+1352, 85912, 1099944)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = eR
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 0
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = eS
	if eR != eS {
		goto cf
	}
	rw = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(rw, float64(0)) != 0 {
		goto Z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qV
	Fn1309(m, b+2304, b+1272)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = qX
	H = d
	I = c
	J = e
	K = f
	L = h
	N = i
	O = k
	P = j
	goto ca
bf:
	if eJ == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	nK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nL
	bP = b + 1560
	cA = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	if cA != 1 {
		goto cg
	}
	fW = *(*float64)(unsafe.Add(a, uint32(bP)))
	fX = float64(0)
	aU = base.F64_gt(fW, fX) | base.F64_lt(fW, fX)
z:
	if aU != 0 {
		z = l
		A = n
		B = o
		C = p
		D = q
		E = r
		F = s
		G = t
		goto c
	}
	goto p
cg:
	cY = *(*float64)(unsafe.Add(a, uint32(bP)))
	if cA&-129 == 67 {
		iz = 0
		iA = *(*int32)(unsafe.Add(a, _consts[0]))
		iB = *(*int32)(unsafe.Add(a, uint32(iA+base.I32_trunc_sat_f64_u(cY))))
		aU = base.B2i32(iB != iz)
		goto z
	}
	if cA == 4 {
		aU = base.F64_ne(cY, float64(0))
		goto z
	}
	aU = base.B2i32(base.I32_trunc_sat_f64_u(cY) != 0)
	goto z
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nW
	iG = Fn2105(m, b+1480, b+1464)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG != -1 {
		z = H
		A = I
		B = J
		C = K
		D = L
		E = N
		F = O
		G = P
		goto c
	}
	goto cc
cd:
	if eO == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = P
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n0
	bQ = b + 1432
	cB = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	if cB != 1 {
		goto ch
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(bQ)))
	f1 = float64(0)
	aW = base.F64_gt(f0, f1) | base.F64_lt(f0, f1)
A:
	if aW != 0 {
		z = H
		A = I
		B = J
		C = K
		D = L
		E = N
		F = O
		G = P
		goto c
	}
	goto Y
ch:
	cZ = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if cB&-129 == 67 {
		iJ = 0
		iK = *(*int32)(unsafe.Add(a, _consts[0]))
		iL = *(*int32)(unsafe.Add(a, uint32(iK+base.I32_trunc_sat_f64_u(cZ))))
		aW = base.B2i32(iL != iJ)
		goto A
	}
	if cB == 4 {
		aW = base.F64_ne(cZ, float64(0))
		goto A
	}
	aW = base.B2i32(base.I32_trunc_sat_f64_u(cZ) != 0)
	goto A
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto d
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	Fn2001(m, 42, 72808)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = of
	Fn2110(m, b+2960, b+1304, 4384, 1100016)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cC
	og = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = og
	if 1 < uint64(cC+-1) {
		goto ck
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	f3 = float64(0)
	if base.F64_gt(f2, f3)|base.F64_lt(f2, f3) == 1 {
		goto y
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ok
	Fn2110(m, b+2944, b+1256, 4392, 1100088)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	Fn2110(m, b+2928, b+1240, 72792, 1100160)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cH
	Fn2110(m, b+2912, b+1224, 86672, 1100232)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = om
	Fn2110(m, b+2896, b+1208, 72792, 1100304)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cJ
	Fn2110(m, b+2880, b+1192, 86672, 1100448)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	on = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = oo
	Fn2110(m, b+2864, b+1176, 76752, 1100520)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eX
	op = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = op
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	rx = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = or
	Fn2110(m, b+3472, b+1160, 76840, 1100592)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	os = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	ry = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ou
	Fn2110(m, b+2848, b+1144, 76968, 1100664)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	ov = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	rz = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ox
	Fn2110(m, b+3456, b+1128, 73696, 1100736)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	rA = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = oA
	Fn2110(m, b+3440, b+1112, 76856, 1100808)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	rB = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = oD
	Fn2110(m, b+2832, b+1096, 77120, 1100880)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eY
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = oF
	Fn2110(m, b+3408, b+1080, 77176, 1100952)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = oH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	dj = b + 3376
	i9 = 7
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[23]))))
	bS = dk * 12
	aY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[24])))
	ja = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[25])))
	if uint32(ja) <= uint32(aY) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[24]))) = aY + dl
	jb = *(*int32)(unsafe.Add(a, _consts[26]))
	jc = 7
	*(*uint8)(unsafe.Add(a, uint32(jb+int32(uint32(aY)>>4)))) = uint8(jc)
	aZ = aY
cm:
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dj))) = base.F64_convert_i32_u(aZ)
	je = 0
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = jf + aZ
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(i9)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(je)
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = 65536
	dm = aZ + 16
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto cn
	}
	do = dn
co:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = do
	rC = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	y = Z + base.I32_trunc_sat_f64_u(rC)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = ry
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(eX)
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = rx
	*(*float64)(unsafe.Add(a, uint32(y)+40)) = rz
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(os)
	*(*float64)(unsafe.Add(a, uint32(y)+48)) = rA
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(ov)
	*(*float64)(unsafe.Add(a, uint32(y)+56)) = rB
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(oy)
	*(*float64)(unsafe.Add(a, uint32(y)+64)) = f6
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(oB)
	*(*uint8)(unsafe.Add(a, uint32(y)+21)) = uint8(eY)
	rD = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(y)+72)) = rD
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*uint8)(unsafe.Add(a, uint32(y)+22)) = uint8(oI)
	jg = 7
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(jg)
	dp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	if dp != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	jh = 0
	ji = m.G0
	aa = ji - 32
	m.G0 = aa
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[66])))
	bT = Fn2071(m, at, at)
	a = m.M
	dq = at << 3
	if dq == jh {
		goto cq
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	jk = *(*int32)(unsafe.Add(a, uint32(bU+bT)+4))
	base.MemoryCopy(m, bU+jk, bU+89216, dq)
cq:
	if at < 1 {
		goto cr
	}
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = 89216
	bW = jl
	bX = jm
cs:
	eZ = *(*int64)(unsafe.Add(a, uint32(bX+bV)))
	if eZ&-8796093022208 != -1618481116086272 {
		dr = bX
		goto ct
	}
	jn = Fn2080(m, base.I32_wrap_i64(eZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aa)+16)) = base.F64_convert_i32_u(jn)
	e0 = 72
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = e0
	oJ = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa))) = oJ
	Fn2077(m, bT, bW, aa)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = jo
ct:
	ds = bW + 1
	if at != ds {
		bV = bV + 8
		bW = ds
		bX = dr
		goto cs
	}
cr:
	m.G0 = aa + 32
	e1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e1
	Fn1003(m, b+2800, b+1064, 1055232, b+1048)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
cu:
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e2
	e3 = 4680019566582038528
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e2
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oQ
	Fn409(m, b+3488, l1, b+1032, b+1016, b+1000)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+3720))
	if jr != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto d
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = od
	iR = Fn2105(m, b+1336, b+1320)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR != -1 {
		goto y
	}
	goto Z
ck:
	if cC == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oi
	bR = b + 1288
	cD = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	if cD != 1 {
		goto cw
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(bR)))
	f5 = float64(0)
	aX = base.F64_gt(f4, f5) | base.F64_lt(f4, f5)
B:
	if aX != 0 {
		goto y
	}
	goto aa
cw:
	c0 = *(*float64)(unsafe.Add(a, uint32(bR)))
	if cD&-129 == 67 {
		iU = 0
		iV = *(*int32)(unsafe.Add(a, _consts[0]))
		iW = *(*int32)(unsafe.Add(a, uint32(iV+base.I32_trunc_sat_f64_u(c0))))
		aX = base.B2i32(iW != iU)
		goto B
	}
	if cD == 4 {
		aX = base.F64_ne(c0, float64(0))
		goto B
	}
	aX = base.B2i32(base.I32_trunc_sat_f64_u(c0) != 0)
	goto B
cl:
	jd = Fn2003(m, dl, 7)
	a = m.M
	aZ = jd
	goto cm
cn:
	do = dm
	goto co
cp:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(dp)
	goto cu
cv:
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e4
	e5 = 4680640240895918080
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e4
	Fn671(m, b+3392, b+984, b+968, 914141616)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if base.I32_wrap_i64(cK) != 72 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	rE = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	ju = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(rE))))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(ju)
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 1
	rF = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_add(rF, float64(2))
cz:
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if oY != 1 {
		goto cA
	}
	dt = b + 3392
cB:
	rG = *(*float64)(unsafe.Add(a, uint32(dt)))
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if o1 != 1 {
		goto cC
	}
	du = b + 3344
cD:
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	rH = *(*float64)(unsafe.Add(a, uint32(du)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_sub(rG, rH)
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e9
	Fn727(m, b+2720, b+872, 85912, b+856, 1101024, 1)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = o8
	rI = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.F64_ge(rI, float64(0)) == 0 {
		z = d
		A = c
		B = e
		C = f
		D = h
		E = i
		F = k
		G = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pa
	Fn2110(m, b+2656, b+840, 86200, 1101096)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fb
	Fn2110(m, b+2640, b+824, 76880, 1101168)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fc
	pb = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = pb
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+944)))
	f7 = *(*float64)(unsafe.Add(a, uint32(aV)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = base.I64_extend_i32_u(dv) & 255
	fd = fc & 4294967295
	jC = *(*int32)(unsafe.Add(a, uint32(b)+3528))
	if jC != 1 {
		goto cE
	}
	dw = base.I32_wrap_i64(fd)
	switch dw + -72 {
	case 0:
		goto cF
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto cG
	case 9:
		goto cH
	default:
	}
	if dw == 0 {
		goto ci
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pw
	Fn659(m, b+2592, b+664, b+648, b+632)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	u = h
	v = i
	w = k
	x = j
e:
	ao = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if aj&-129 != 67 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	ab = base.I32_trunc_sat_f64_u(ao)
	jP = *(*int32)(unsafe.Add(a, _consts[6]))
	if jP != ab {
		goto cJ
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = jQ
cJ:
	jR = *(*int32)(unsafe.Add(a, _consts[8]))
	if jR != ab {
		goto cK
	}
	jS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = jS
cK:
	jT = *(*int32)(unsafe.Add(a, _consts[10]))
	if jT != ab {
		goto cL
	}
	jU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = jU
cL:
	jV = *(*int32)(unsafe.Add(a, _consts[12]))
	if jV != ab {
		goto cM
	}
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = jW
cM:
	jX = *(*int32)(unsafe.Add(a, _consts[14]))
	if jX != ab {
		goto cN
	}
	jY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = jY
cN:
	jZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if jZ != ab {
		goto cO
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = j0
cO:
	j1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if j1 != ab {
		goto cP
	}
	j2 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = j2
cP:
	j3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if j3 != ab {
		goto cQ
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = j4
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ao
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pG
	b5 = b + 616
	cL = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	if cL != 1 {
		goto cS
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b5)))
	gc = float64(0)
	a7 = base.F64_gt(gb, gc) | base.F64_lt(gb, gc)
C:
	if a7 == 0 {
		aI = aj
		bE = ao
		goto D
	}
cT:
	if aj&4294967167 != 67 {
		goto cU
	}
	fe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fe
	ff = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fe
	Fn2086(m, b+2560, b+568, b+552)
	a = m.M
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	rN = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	aH = pJ
	aN = rN
cV:
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aH
	if aH&-129 != 67 {
		aI = aH
		bE = aN
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	ac = base.I32_trunc_sat_f64_u(aN)
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if j9 != ac {
		goto cW
	}
	ka = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ka
cW:
	kb = *(*int32)(unsafe.Add(a, _consts[8]))
	if kb != ac {
		goto cX
	}
	kc = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = kc
cX:
	kd = *(*int32)(unsafe.Add(a, _consts[10]))
	if kd != ac {
		goto cY
	}
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ke
cY:
	kf = *(*int32)(unsafe.Add(a, _consts[12]))
	if kf != ac {
		goto cZ
	}
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = kg
cZ:
	kh = *(*int32)(unsafe.Add(a, _consts[14]))
	if kh != ac {
		goto c0
	}
	ki = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ki
c0:
	kj = *(*int32)(unsafe.Add(a, _consts[16]))
	if kj != ac {
		goto c1
	}
	kk = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kk
c1:
	kl = *(*int32)(unsafe.Add(a, _consts[18]))
	if kl != ac {
		goto c2
	}
	km = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = km
c2:
	kn = *(*int32)(unsafe.Add(a, _consts[20]))
	if kn != ac {
		goto c3
	}
	ko = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ko
c3:
	aI = aH
	bE = aN
D:
	if aI&4294967167 != 67 {
		goto c4
	}
	if cK&4294967167 != 67 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pQ
	Fn2086(m, b+2496, b+504, b+488)
	a = m.M
	pR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	rP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cM = pR
	c3 = rP
c5:
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cM
	if cM&-129 != 67 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	ad = base.I32_trunc_sat_f64_u(c3)
	kq = *(*int32)(unsafe.Add(a, _consts[6]))
	if kq != ad {
		goto c6
	}
	kr = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = kr
c6:
	ks = *(*int32)(unsafe.Add(a, _consts[8]))
	if ks != ad {
		goto c7
	}
	kt = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = kt
c7:
	ku = *(*int32)(unsafe.Add(a, _consts[10]))
	if ku != ad {
		goto c8
	}
	kv = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = kv
c8:
	kw = *(*int32)(unsafe.Add(a, _consts[12]))
	if kw != ad {
		goto c9
	}
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = kx
c9:
	ky = *(*int32)(unsafe.Add(a, _consts[14]))
	if ky != ad {
		goto da
	}
	kz = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = kz
da:
	kA = *(*int32)(unsafe.Add(a, _consts[16]))
	if kA != ad {
		goto db
	}
	kB = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = kB
db:
	kC = *(*int32)(unsafe.Add(a, _consts[18]))
	if kC != ad {
		goto dc
	}
	kD = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = kD
dc:
	kE = *(*int32)(unsafe.Add(a, _consts[20]))
	if kE != ad {
		goto E
	}
	kF = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = kF
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pY
	Fn2110(m, b+2464, b+472, 86200, 1101240)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fj
	Fn2110(m, b+2448, b+456, 76880, 1101312)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cN
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	pZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3528)))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p1
	Fn2110(m, b+2432, b+440, 76752, 1101384)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if p2&4294967167 == 67 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p4
	Fn2110(m, b+3424, b+424, 76840, 1101456)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if p5&4294967167 != 67 {
		goto de
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	kK = 2
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ<<1)+uint32(_consts[23]))))
	b6 = dJ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[24])))
	kL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[25])))
	if uint32(kL) <= uint32(a8) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[24]))) = a8 + dK
	kM = *(*int32)(unsafe.Add(a, _consts[26]))
	kN = 72
	*(*uint8)(unsafe.Add(a, uint32(kM+int32(uint32(a8)>>4)))) = uint8(kN)
	ar = a8
dg:
	dL = 0
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = kP + ar
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = kK
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ar + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p7
	Fn2110(m, b+2416, b+408, 76752, 1101528)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fl
	Fn2077(m, ar, 0, b+392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p9
	Fn2110(m, b+2400, b+376, 76840, 1101600)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fn
	Fn2077(m, ar, 1, b+360)
	a = m.M
	cO = 72
	c5 = base.F64_convert_i32_u(ar)
dh:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = c5
	if pZ != 1 {
		goto di
	}
	dM = base.I32_wrap_i64(cN)
	switch dM + -72 {
	case 0:
		goto dj
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto dk
	case 9:
		goto dl
	default:
	}
	if dM == 0 {
		goto cj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qD
	Fn659(m, b+2352, b+200, b+184, b+168)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = qF
	az = d
	aA = c
	aB = e
	aC = f
	aD = b + 3392
F:
	qO = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = qP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qR
	Fn1309(m, b+2320, b+152)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = qT
	d = az
	c = aA
	e = aB
	f = aC
	h = u
	i = v
	k = w
	j = x
	goto ce
dm:
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e7
	e8 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e7
	Fn611(m, b+3344, b+936, b+920)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto cz
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = oU
	Fn1308(m, b+2752, b+952)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = e6
	oV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = oV
	if e6 != 1 {
		goto dm
	}
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o0
	Fn782(m, b+2688, b+904)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dt = b + 2688
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o3
	Fn782(m, b+2672, b+888)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	du = b + 2672
	goto cD
cE:
	if fd != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	Fn2001(m, 42, 72808)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto d
cH:
	if dv&255 == 1 {
		an = f7
		goto do
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if jE != 1 {
		goto dp
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pl
dq:
	rK = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	an = rK
do:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(aM, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	aq = k
	a2 = base.I32_trunc_sat_f64_u(aM)
dr:
	if base.F64_ne(aM, base.F64_convert_i32_u(a2)) != 0 {
		u = h
		v = i
		w = aq
		x = j
		goto e
	}
	rL = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	dx = Z + base.I32_trunc_sat_f64_u(rL)
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy != -1 {
		a6 = i
		dG = dy
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	po = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pp
	dz = b + 744
	jG = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	rM = *(*float64)(unsafe.Add(a, uint32(dz)))
	a3 = dA + base.I32_trunc_sat_f64_u(rM)
	jH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	dB = jH - a4 + dA
	jI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if jI&2147483647 == 2147483646 {
		dF = jG
		goto ac
	}
	bC = float64(0)
	a5 = *(*int32)(unsafe.Add(a, uint32(dB+-4)))
	if a5 < 0 {
		ak = bC
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if -1 < dC {
		b2 = dC
		goto ad
	}
	pq = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	av = base.I32_wrap_i64(pq)
	if 83 <= av {
		goto dt
	}
	aw = 1
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if -1 < b0 {
		goto du
	}
	if a5 < a4 {
		ak = bC
		goto i
	}
	bD = base.F64_floor(base.F64_div(base.F64_convert_i32_s(a5-a4), base.F64_convert_i32_u(aw)))
	if base.F64_gt(bD, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(bD, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	b1 = base.I32_trunc_sat_f64_s(bD)
dv:
	if b1 < 0 {
		ak = bC
		goto i
	}
	b2 = b1
ad:
	ak = base.F64_convert_i32_u(b2)
i:
	if base.F64_gt(ak, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(ak, float64(2.147483648e+09)) == 0 {
		goto af
	}
	b3 = base.I32_trunc_sat_f64_s(ak)
dw:
	a6 = b3
	dG = b3
ds:
	if uint32(dG) <= uint32(a2) {
		u = h
		v = a6
		w = aq
		x = j
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if base.F64_lt(base.F64_abs(an), float64(9.223372036854776e+18)) == 0 {
		goto dx
	}
	dH = h
	dI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
dy:
	*(*uint8)(unsafe.Add(a, uint32(Z+jL+a2)+4)) = uint8(dI)
	u = dH
	v = a6
	w = aq
	x = j
	goto e
cF:
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(aL, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	au = j
	a1 = base.I32_trunc_sat_f64_u(aL)
dz:
	if 2147483646 < uint32(a1) {
		goto ah
	}
	if base.F64_ne(aL, base.F64_convert_i32_u(a1)) != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = au
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pd
	Fn2077(m, base.I32_trunc_sat_f64_u(rJ), a1, b+680)
	a = m.M
	u = h
	v = i
	w = k
	x = au
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	if base.F64_gt(aL, float64(0)) != 0 {
		goto dA
	}
	bY = 0
dB:
	au = bY
	a1 = bY
	goto dz
dA:
	bY = -1
	goto dB
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = au
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pj
	Fn659(m, b+2624, b+728, b+712, b+696)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	u = h
	v = i
	w = k
	x = au
	goto e
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = pn
	Fn749(m, b+2608, b+760)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto dq
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	if base.F64_gt(aM, float64(0)) != 0 {
		goto dC
	}
	bZ = 0
dD:
	aq = bZ
	a2 = bZ
	goto dr
dC:
	bZ = -1
	goto dD
ac:
	b3 = dF
	goto dw
dt:
	if !(85 <= uint32(av)) {
		aw = 2
		goto G
	}
	if !(87 <= uint32(av)) {
		aw = 4
		goto G
	}
	if av == 90 {
		goto dE
	}
	dD = 8
dF:
	if av == 89 {
		goto dG
	}
	dE = dD
dH:
	aw = dE
	goto G
dE:
	dD = 4
	goto dF
dG:
	dE = 2
	goto dH
ae:
	jJ = Fn1990(m, bD)
	a = m.M
	b1 = jJ
	goto dv
du:
	if b0*aw+a4 <= a5 {
		b2 = b0
		goto ad
	}
	ak = bC
	goto i
af:
	jK = Fn1990(m, ak)
	a = m.M
	dF = jK
	goto ac
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	if 9218868437227405311 < base.I64_reinterpret_f64(an)&9223372036854775807 {
		b4 = 0
		goto dI
	}
	f8 = float64(4.294967296e+09)
	c1 = base.F64_copysign(base.F64_sub(an, base.F64_mul(base.F64_trunc(base.F64_mul(an, float64(2.3283064365386963e-10))), f8)), an)
	if base.F64_lt(c1, float64(0)) != 0 {
		goto dJ
	}
	f9 = c1
dK:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f9))
dI:
	dH = b4
	dI = b4
	goto dy
dJ:
	f9 = base.F64_add(c1, f8)
	goto dK
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = j
	px = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pC
	Fn659(m, b+2576, b+808, b+792, b+776)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = pE
	u = h
	v = i
	w = k
	x = j
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pV
	Fn856(m, b+2480, b+536, b+520)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	rR = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cM = pW
	c3 = rR
	goto c5
cI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aj
	if 1 < uint64(aj+-1) {
		goto dL
	}
	ga = float64(0)
	if base.F64_gt(ao, ga)|base.F64_lt(ao, ga) == 1 {
		goto cT
	}
	aI = aj
	bE = ao
	goto D
dL:
	if aj == 0 {
		goto h
	}
	goto cR
cS:
	c2 = *(*float64)(unsafe.Add(a, uint32(b5)))
	if cL&-129 == 67 {
		j5 = 0
		j6 = *(*int32)(unsafe.Add(a, _consts[0]))
		j7 = *(*int32)(unsafe.Add(a, uint32(j6+base.I32_trunc_sat_f64_u(c2))))
		a7 = base.B2i32(j7 != j5)
		goto C
	}
	if cL == 4 {
		a7 = base.F64_ne(c2, float64(0))
		goto C
	}
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(c2) != 0)
	goto C
cU:
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fg
	fh = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fg
	Fn856(m, b+2528, b+600, b+584)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	rO = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	aH = pM
	aN = rO
	goto cV
c4:
	if aI != 1 {
		goto h
	}
	if cK != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_add(bE, rQ)
	goto E
de:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	qa = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+944)))
	rS = *(*float64)(unsafe.Add(a, uint32(aV)+936))
	cO = qa
	c5 = rS
	goto dh
df:
	kO = Fn2003(m, dK, 72)
	a = m.M
	ar = kO
	goto dg
di:
	if base.I32_wrap_i64(cN) != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	Fn2001(m, 42, 72808)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto d
dl:
	if cO == 1 {
		ap = c5
		goto dN
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if kT != 1 {
		goto dO
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qq
dP:
	rT = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	ap = rT
dN:
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	bc = e
	bd = base.I32_trunc_sat_f64_u(Q)
dQ:
	if base.F64_ne(Q, base.F64_convert_i32_u(bd)) != 0 {
		ce = d
		cf = c
		goto aj
	}
	dN = Z + base.I32_trunc_sat_f64_u(c4)
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if dO != -1 {
		bh = d
		dW = dO
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qu
	dP = b + 280
	kV = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	rU = *(*float64)(unsafe.Add(a, uint32(dP)))
	be = dQ + base.I32_trunc_sat_f64_u(rU)
	kW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	dR = kW - bf + dQ
	kX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if kX&2147483647 == 2147483646 {
		dV = kV
		goto ak
	}
	bF = float64(0)
	bg = *(*int32)(unsafe.Add(a, uint32(dR+-4)))
	if bg < 0 {
		al = bF
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if -1 < dS {
		cb = dS
		goto al
	}
	qv = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	ax = base.I32_wrap_i64(qv)
	if 83 <= ax {
		goto dS
	}
	ay = 1
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if -1 < b9 {
		goto dT
	}
	if bg < bf {
		al = bF
		goto j
	}
	bG = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bg-bf), base.F64_convert_i32_u(ay)))
	if base.F64_gt(bG, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(bG, float64(2.147483648e+09)) == 0 {
		goto am
	}
	ca = base.I32_trunc_sat_f64_s(bG)
dU:
	if ca < 0 {
		al = bF
		goto j
	}
	cb = ca
al:
	al = base.F64_convert_i32_u(cb)
j:
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto an
	}
	cc = base.I32_trunc_sat_f64_s(al)
dV:
	bh = cc
	dW = cc
dR:
	if uint32(dW) <= uint32(bd) {
		ce = bh
		cf = c
		goto aj
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if base.F64_lt(base.F64_abs(ap), float64(9.223372036854776e+18)) == 0 {
		goto dW
	}
	dX = c
	dY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
dX:
	*(*uint8)(unsafe.Add(a, uint32(Z+k0+bd)+4)) = uint8(dY)
	ce = bh
	cf = dX
aj:
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = qx
	az = ce
	aA = cf
	aB = bc
	aC = f
	aD = b + 3392
	goto F
dj:
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	ba = f
	bb = base.I32_trunc_sat_f64_u(Q)
dY:
	if 2147483646 < uint32(bb) {
		goto ap
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(bb)) != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qc
	Fn2077(m, base.I32_trunc_sat_f64_u(c4), bb, b+216)
	a = m.M
	qd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = qe
dZ:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = qo
	az = d
	aA = c
	aB = e
	aC = ba
	aD = b + 3392
	goto F
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	if base.F64_gt(Q, float64(0)) != 0 {
		goto d0
	}
	b7 = 0
d1:
	ba = b7
	bb = b7
	goto dY
d0:
	b7 = -1
	goto d1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qk
	Fn659(m, b+2384, b+264, b+248, b+232)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = qm
	goto dZ
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qs
	Fn749(m, b+2368, b+296)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	goto dP
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	if base.F64_gt(Q, float64(0)) != 0 {
		goto d2
	}
	b8 = 0
d3:
	bc = b8
	bd = b8
	goto dQ
d2:
	b8 = -1
	goto d3
ak:
	cc = dV
	goto dV
dS:
	if !(85 <= uint32(ax)) {
		ay = 2
		goto H
	}
	if !(87 <= uint32(ax)) {
		ay = 4
		goto H
	}
	if ax == 90 {
		goto d4
	}
	dT = 8
d5:
	if ax == 89 {
		goto d6
	}
	dU = dT
d7:
	ay = dU
	goto H
d4:
	dT = 4
	goto d5
d6:
	dU = 2
	goto d7
am:
	kY = Fn1990(m, bG)
	a = m.M
	ca = kY
	goto dU
dT:
	if b9*ay+bf <= bg {
		cb = b9
		goto al
	}
	al = bF
	goto j
an:
	kZ = Fn1990(m, al)
	a = m.M
	dV = kZ
	goto ak
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	if 9218868437227405311 < base.I64_reinterpret_f64(ap)&9223372036854775807 {
		cd = 0
		goto d8
	}
	gd = float64(4.294967296e+09)
	c6 = base.F64_copysign(base.F64_sub(ap, base.F64_mul(base.F64_trunc(base.F64_mul(ap, float64(2.3283064365386963e-10))), gd)), ap)
	if base.F64_lt(c6, float64(0)) != 0 {
		goto d9
	}
	ge = c6
ea:
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ge))
d8:
	dX = cd
	dY = cd
	goto dX
d9:
	ge = base.F64_add(c6, gd)
	goto ea
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qL
	Fn659(m, b+2336, b+344, b+328, b+312)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = qN
	az = d
	aA = c
	aB = e
	aC = f
	aD = b + 3376
	goto F
a5:
	le = Fn2003(m, d1, 7)
	a = m.M
	bj = le
	goto a6
a7:
	d4 = d2
	goto a8
l:
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = rn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	eg = b + 2208
	me = 2
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[23]))))
	co = eh * 12
	bq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	mf = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[25])))
	if uint32(mf) <= uint32(bq) {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24]))) = bq + ei
	mg = *(*int32)(unsafe.Add(a, _consts[26]))
	mh = 7
	*(*uint8)(unsafe.Add(a, uint32(mg+int32(uint32(bq)>>4)))) = uint8(mh)
	br = bq
ec:
	*(*int64)(unsafe.Add(a, uint32(eg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eg))) = base.F64_convert_i32_u(br)
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = mk + br
	*(*uint16)(unsafe.Add(a, uint32(bs)+2)) = uint16(me)
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(mj)
	*(*int64)(unsafe.Add(a, uint32(bs)+4)) = 65536
	ej = br + 16
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto ed
	}
	el = ek
ee:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = el
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = fu
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = G
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ft
	Fn1300(m, b+2192, b+40, b+24, b+8)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
ef:
	gh = float64(0)
	if base.F64_gt(am, gh)|base.F64_lt(am, gh) != 1 {
		goto l
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = rb
	goto m
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = S
	if uint64(S+-1) < 2 {
		goto ef
	}
	if S == 0 {
		goto l
	}
	goto aM
aN:
	c7 = *(*float64)(unsafe.Add(a, uint32(ch)))
	if cP&-129 == 67 {
		lz = 0
		lA = *(*int32)(unsafe.Add(a, _consts[0]))
		lB = *(*int32)(unsafe.Add(a, uint32(lA+base.I32_trunc_sat_f64_u(c7))))
		bl = base.B2i32(lB != lz)
		goto k
	}
	if cP == 4 {
		bl = base.F64_ne(c7, float64(0))
		goto k
	}
	bl = base.B2i32(base.I32_trunc_sat_f64_u(c7) != 0)
	goto k
aV:
	lW = Fn2003(m, d7, 7)
	a = m.M
	bn = lW
	goto aW
aX:
	ea = d8
	goto aY
aZ:
	*(*uint16)(unsafe.Add(a, uint32(bp)+6)) = uint16(ec)
	goto a4
eb:
	mi = Fn2003(m, ei, 7)
	a = m.M
	br = mi
	goto ec
ed:
	el = ej
	goto ee
ay:
	em = int32(rq)
	m.G0 = b
	en = *(*int32)(unsafe.Add(a, uint32(em+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = b + 2140
	ep = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if ep == 0 {
		goto aq
	}
	if eo == 0 {
		goto aq
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if mn == eo {
		goto eg
	}
	cq = 0
eh:
	if cq != 0 {
		mo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		mp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		mq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		ms = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		mu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		mv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		c8 = cq
		l = mu
		n = mv
		o = mt
		p = ms
		q = mr
		r = mq
		s = mp
		t = mo
		c9 = en
		goto ar
	}
	Fn23(m, cp, en)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	cq = ep
	goto eh
}
func Fn995(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[69]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[69])) = 1
	e = 4678816700861251584
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn662(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4679434626396061696
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn958(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn996(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn724(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 62456
a:
	return 0
}
