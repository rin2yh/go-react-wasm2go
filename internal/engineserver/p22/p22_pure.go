package p22

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p21"
	"math"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cB, b, cC, cD, i, aJ, aK, V, E, cE, cF, cG, cH, g, cI, F int32
	var aL, aM, cJ, aN, cK, aO, aP, cL, n, v, cM, aQ, cN, aR, aS, cO int32
	var cP, W, cQ, cR, cS, G, w, cT, cU, c, aT, X, cV, cW, cX, aU int32
	var aV, aW, aX, Y, cY, Z, aa, cZ, c0, c1, c2, c3, c4, A, x, c5 int32
	var c6, d, aY, ab, c7, c8, c9, aZ, a0, a1, a2, ac, da, ad, ae, db int32
	var dc, B, dd, a3, de, df, af, dg, dh, a4, j, a5, di, dj, dk, dl int32
	var a6, ag, f, a7, dm, dn, a8, do, dp, ah, dq, dr, ds, a9, ai, dt int32
	var du, dv, H, k, I, dw, ba, dx, bb, bc, dy, dz, dA, bd, aj, dB int32
	var dC, dD, J, dE, dF, dG, dH, dI, ak, dJ, dK, dL, K, be, dM, dN int32
	var bf, bg, bh, al, L, dO, dP, dQ, dR, y, dS, bi, dT, bj, dU, bk int32
	var dV, bl, dW, bm, bn, bo, dX, bp, bq, am, dY, dZ, d0, C, d1, d2 int32
	var N, br, d3, bs, bt, an, O, d4, d5, d6, d7, P, d8, d9, Q, bu int32
	var bv, bw, z, ea, eb, bx, ec, ed, o, ee, D, ao, by, ap, ef, eg int32
	var eh, aq, ar, as, ei, ej, bz, bA, ek, el, em, en, h, bB, at, eo int32
	var ep, eq, er, es int32
	var e, bC, bD, et, eu, bE, ev, ew, au, ex, ey, bF, q, bG, bH, ez int64
	var eA, eB, eC, eD, bI, eE, eF, bJ, r, bK, bL, eG, eH, eI, eJ, eK int64
	var bM, eL, eM, eN, eO, R, bN, eP, eQ, eR, bO, bP, eS, eT, eU, eV int64
	var eW, eX, bQ, eY, eZ, e0, s, e1, av, bR, e2, e3, bS, e4, e5, aw int64
	var t, bT, bU, e6, e7, ax, p, e8, e9, bV, fa, fb, bW, fc, fd, ay int64
	var bX, bY, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, bZ, fo, fp, fq int64
	var fr, fs, ft, fu, b0, b1, fv, fw, fx, fy, az, fz, fA, aA, b2, fB int64
	var fC, fD, fE, fF, fG, fH, S, b3, fI, fJ, fK, fL, fM, b4, fN, fO int64
	var aB, fP, fQ, b5, b6, fR, b7, fS, fT, fU, T, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, b8, u, b9, f4, f5, f6, f7, f8, f9 int64
	var ga, ca, cb, cc, cd, aC, gb, gc, gd, ce, ge, gf, gg, cf, cg, gh float64
	var gi, gj, gk, ch, gl, ci, aD, gm, cj, ck, cl, cm, aE, l, gn, cn float64
	var co, cp, cq, aF, gp, aG, cr, cs, ct, aH, cu, gq, gr, cv, cw, cx float64
	var cy, cz, aI, cA, gs, U, gt, gu, gv float64
	_, _, _ = dg, em, er
	cB = m.G0
	b = cB - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cC-(b+1024)) < 131073 {
		goto x
	}
	Fn465(m, b+1024)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
x:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[3]))))
	V = aJ * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	cE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(cE) <= uint32(E) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = E + aK
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = 37
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(E)>>4)))) = uint8(cG)
	g = E
I:
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cI+g))) = l1
	F = g + 32
	aL = 0
J:
	aM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cJ + F
	*(*uint8)(unsafe.Add(a, uint32(aN+-16))) = uint8(aM)
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aN+-24))) = bC
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = cK + F
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(aO+-8))) = bC
	aP = aL + 2
	if 2 != aP {
		F = F + 32
		aL = aP
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cL+g)+4)) = 2
	n = i + g
	ga = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = ga
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(bD)
	v = base.I32_wrap_i64(bD)
	if uint32(v) < 3 {
		goto k
	}
	cM = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if aQ == cM {
		goto k
	}
	if uint32(g) < uint32(aQ) {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = int32(uint32(g) >> 5)
	aS = cN + aR&134217472 + aR&224
	et = *(*int64)(unsafe.Add(a, uint32(aS)))
	eu = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if et&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eu^-1) == 0 {
		goto k
	}
K:
	cO = *(*int32)(unsafe.Add(a, _consts[9]))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(g)>>9)))) = uint8(cP)
k:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bE+-1) {
		goto L
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto y
	}
l:
	if v != 33 {
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eF
	x = b + 832
	c5 = 0
	c6 = m.G0
	d = c6 - 48
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*float64)(unsafe.Add(a, uint32(b+656)))
	ab = aY + base.I32_trunc_sat_f64_u(ge)
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c7 == c5 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if c8 != 0 {
		goto O
	}
N:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bJ
c:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL
	eG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	aZ = base.I32_wrap_i64(bL)
	if aZ == 33 {
		goto P
	}
	if aZ != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
z:
	m.G0 = d + 48
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eK
	a0 = b + 640
	a1 = 7648
	a2 = 8
	bM = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if bM&-129 == 67 {
		goto R
	}
	B = 0
d:
	cg = base.F64_convert_i32_s(B)
S:
	if base.F64_eq(cg, float64(0)) != 0 {
		goto m
	}
T:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = i + dd
	gh = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = gh
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eR
	Fn1291(m, b+992, b+624, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if bP == 72 {
		goto U
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	Fn694(m, b+976, b+576)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	af = b + 560
	dg = 0
	dh = m.G0
	a4 = 48
	j = dh - a4
	m.G0 = j
	gi = *(*float64)(unsafe.Add(a, uint32(af)))
	eW = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eX
	a5 = base.I32_trunc_sat_f64_u(gi)
	Fn2059(m, a5, 4, j+16)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[12]))
	dj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_s(di - dj)
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bQ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bQ
	eY = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = eY
	Fn2059(m, a5, 5, j)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, _consts[10])) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, _consts[11])) = e0
	m.G0 = j + a4
U:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[14]))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a6 = base.I32_trunc_sat_f64_u(gj)
	ag = i + a6
	f = dk
b:
	if bP != 72 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 <= f {
		goto n
	}
	if uint32(a7) <= uint32(f) {
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dm) <= uint32(f) {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+dn+f<<3)))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto W
	}
	p = 1
	k = f + 1
	l = base.F64_reinterpret_i64(s)
f:
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = l
	I = base.I32_wrap_i64(p)
	if uint32(I) < 3 {
		goto o
	}
	dw = 0
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	if ba == dw {
		goto o
	}
	if uint32(g) < uint32(ba) {
		goto X
	}
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = int32(uint32(g) >> 5)
	bc = dx + bb&134217472 + bb&224
	e8 = *(*int64)(unsafe.Add(a, uint32(bc)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	if e8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(e9^-1) == 0 {
		goto o
	}
X:
	dy = *(*int32)(unsafe.Add(a, _consts[9]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(g)>>9)))) = uint8(dz)
o:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = i + dA
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	gn = *(*float64)(unsafe.Add(a, uint32(bd)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gn
	if bV != 6 {
		goto Y
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fb
	Fn572(m, b+768, b+400)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(bW+-1) {
		goto Z
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto A
	}
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	Fn1291(m, b+3072, b+288, b+272, b+256)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = az
	if 1 < uint64(az+-1) {
		goto aa
	}
	cr = float64(0)
	if base.F64_gt(aG, cr)|base.F64_lt(aG, cr) == 1 {
		f = k
		goto b
	}
D:
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	if p != 1 {
		goto ab
	}
	if b2 != 1 {
		goto g
	}
	if base.F64_eq(l, cu) != 0 {
		f = k
		goto b
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = i + dN
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fF
	gq = *(*float64)(unsafe.Add(a, uint32(bf)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = gq
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fH
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[3]))))
	al = bg * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	dO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	if uint32(dO) <= uint32(L) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4]))) = L + bh
	dP = *(*int32)(unsafe.Add(a, _consts[6]))
	dQ = 37
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(L)>>4)))) = uint8(dQ)
	y = L
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dS+y))) = g
	bi = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dT + y + bi
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+16)) = uint8(bi)
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dU+y)+4)) = 1
	bk = i + y
	*(*uint8)(unsafe.Add(a, uint32(bk)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(bk)+8)) = l
	dV = 0
	bl = Fn1963(m, dV, 6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = bl + dW
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bm))) = dl + 5
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = i + bn
	gr = *(*float64)(unsafe.Add(a, uint32(bo)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bn)
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	fI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fM
	Fn1298(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(b4+-1) {
		goto ae
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = float64(0)
	bp = base.F64_gt(cv, cw) | base.F64_lt(cv, cw)
	if bp != 0 {
		goto E
	}
	if bp != 0 {
		goto af
	}
	cx = float64(1)
ag:
	U = cx
	N = 2
p:
	br = b + 864
	d3 = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[3]))))
	an = bs * 12
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	d4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	if uint32(d4) <= uint32(O) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4]))) = O + bt
	d5 = *(*int32)(unsafe.Add(a, _consts[6]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(O)>>4)))) = uint8(d6)
	P = O
ai:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(P)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = d9 + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bu = P + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto aj
	}
	bw = bv
ak:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bw
	gt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	z = i + base.I32_trunc_sat_f64_u(gt)
	ea = 6
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = U
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = base.F64_convert_i32_u(bl)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eb)
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if bx != 0 {
		goto al
	}
	ec = 0
	ed = m.G0
	o = ed - 32
	m.G0 = o
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	ao = Fn2053(m, D, D)
	a = m.M
	by = D << 3
	if by == ec {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ef, ap+72312, by)
am:
	if D < 1 {
		goto an
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 72312
	ar = eg
	as = eh
ao:
	b5 = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if b5&-8796093022208 != -1618481116086272 {
		bz = as
		goto ap
	}
	ei = Fn2062(m, base.I32_wrap_i64(b5))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(ei)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b6
	fR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = fR
	Fn2059(m, ao, ar, o)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = ej
ap:
	bA = ar + 1
	if D != bA {
		aq = aq + 8
		ar = bA
		as = bz
		goto ao
	}
an:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ao)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	fS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	Fn994(m, b+3072, b+96, 1052136, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aq:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	fV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f2
	Fn1921(m, b+3072, b+64, b+48, b+32, b+16, b)
	a = m.M
	el = m.ExcPending
	if el == 0 {
		f = k
		goto b
	}
a:
	return
H:
	cH = Fn1985(m, aK, 37)
	a = m.M
	g = cH
	goto I
m:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	m.G0 = b + 3088
	return
y:
	if v != 33 {
		goto ar
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ey
	w = b + 848
	cT = 0
	cU = m.G0
	c = cU - 48
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(b+688)))
	X = aT + base.I32_trunc_sat_f64_u(gb)
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if cV == cT {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cW != 0 {
		goto at
	}
as:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
h:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	ez = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ez
	aU = base.I32_wrap_i64(bH)
	if aU == 33 {
		goto au
	}
	if aU != 6 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
F:
	m.G0 = c + 48
	eC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eD
	aV = b + 672
	aW = 7664
	aX = 6
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bI&-129 == 67 {
		goto aw
	}
	A = 0
i:
	ce = base.F64_convert_i32_s(A)
ax:
	if base.F64_ne(ce, float64(0)) != 0 {
		goto T
	}
	goto l
L:
	if bE == 0 {
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ew
	W = b + 704
	au = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if au != 1 {
		goto ay
	}
	cc = *(*float64)(unsafe.Add(a, uint32(W)))
	cd = float64(0)
	G = base.F64_gt(cc, cd) | base.F64_lt(cc, cd)
q:
	if G == 0 {
		goto l
	}
	goto y
ay:
	aC = *(*float64)(unsafe.Add(a, uint32(W)))
	if au&-129 == 67 {
		cQ = 0
		cR = *(*int32)(unsafe.Add(a, _consts[1]))
		cS = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(aC))))
		G = base.B2i32(cS != cQ)
		goto q
	}
	if au == 4 {
		G = base.F64_ne(aC, float64(0))
		goto q
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto q
ar:
	ce = base.F64_convert_i32_u(base.B2i32(2 < uint32(v&-5)) & base.B2i32(v&-129 != 67))
	goto ax
at:
	cX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aT+cX)))
	if q == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bG
		goto h
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto h
	}
	if q&4398046511104 != 0 {
		Fn1964(m, c+32, q)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
av:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto F
au:
	eA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eB
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	gc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto F
aw:
	gd = *(*float64)(unsafe.Add(a, uint32(aV)))
	Y = base.I32_trunc_sat_f64_u(gd)
	if aW == Y {
		A = 1
		goto i
	}
	cY = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + Y
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cZ != aX {
		goto az
	}
	if bI == 195 {
		goto aA
	}
	c0 = Fn2073(m, aW, Y, aX)
	a = m.M
	A = c0
	goto i
az:
	A = cY
	goto i
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aa+6)))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	A = base.B2i32(c1 == c2) & base.B2i32(c3 == c4)
	goto i
M:
	if v == 6 {
		goto aB
	}
	cf = float64(0)
aC:
	cg = cf
	goto S
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aY+c9)))
	if r == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bK
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
		goto c
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto c
	}
	if r&4398046511104 != 0 {
		Fn1964(m, d+32, r)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto z
P:
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eI
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	gf = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto z
R:
	gg = *(*float64)(unsafe.Add(a, uint32(a0)))
	ac = base.I32_trunc_sat_f64_u(gg)
	if a1 == ac {
		B = 1
		goto d
	}
	da = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + ac
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if db != a2 {
		goto aD
	}
	if bM == 195 {
		goto aE
	}
	dc = Fn2073(m, a1, ac, a2)
	a = m.M
	B = dc
	goto d
aD:
	B = da
	goto d
aE:
	eL = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	eN = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	B = base.B2i32(eL == eM) & base.B2i32(eN == eO)
	goto d
aB:
	cf = float64(1)
	goto aC
n:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if f3 != 0 {
		goto aF
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		goto m
	}
aF:
	em = 0
	en = m.G0
	h = en - 16
	m.G0 = h
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, _consts[11]))
	at = bB + base.I32_trunc_sat_f64_u(gv)
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(eo) < 5 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if 4 < uint32(ep) {
		goto aH
	}
aG:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(h))) = b8
j:
	er = 0
	f4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[10])) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[11])) = f5
	m.G0 = h + 16
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	Fn841(m, b+3072, b+512)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto m
V:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e5
	Fn1126(m, b+3072, b+544)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	gm = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = i + base.I32_trunc_sat_f64_u(gm)
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dq) < 3 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dr) <= 2 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+ds)+16))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
s:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(bU+-1) {
		goto aJ
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		p = aw
		k = f
		l = aD
		goto f
	}
	goto n
G:
	p = bS
	k = f + 1
	l = ci
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a6)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	Fn1086(m, b+3072, b+496, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bS = e3
	ci = gl
	goto G
W:
	if s&4398046511104 == 0 {
		goto aK
	}
	a8 = b + 3072
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = e1
	ch = gk
aL:
	if base.I32_wrap_i64(av) != 0 {
		bS = av
		ci = ch
		goto G
	}
	goto e
aK:
	av = int64(uint64(s)>>43) & 255
	ch = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aL
r:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	goto s
aI:
	if t&4398046511104 != 0 {
		a9 = b + 784
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
aJ:
	if bU == 0 {
		p = aw
		k = f
		l = aD
		goto f
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e7
	ai = b + 528
	ax = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if ax != 1 {
		goto aM
	}
	cl = *(*float64)(unsafe.Add(a, uint32(ai)))
	cm = float64(0)
	H = base.F64_gt(cl, cm) | base.F64_lt(cl, cm)
t:
	if H != 0 {
		goto n
	}
	p = aw
	k = f
	l = aD
	goto f
aM:
	aE = *(*float64)(unsafe.Add(a, uint32(ai)))
	if ax&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[1]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aE))))
		H = base.B2i32(dv != dt)
		goto t
	}
	if ax == 4 {
		H = base.F64_ne(aE, float64(0))
		goto t
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto t
Y:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	Fn2092(m, b+3072, b+480, 72288, 1249848)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gp
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	fo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fu
	Fn1298(m, b+3072, b+464, b+448, b+432, b+416)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto C
A:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	Fn2092(m, b+912, b+368, 72288, 1065024)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	Fn1298(m, b+3072, b+352, b+336, b+320, b+304)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto C
Z:
	if bW == 0 {
		goto B
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fd
	aj = b + 384
	ay = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if ay != 1 {
		goto aN
	}
	cp = *(*float64)(unsafe.Add(a, uint32(aj)))
	cq = float64(0)
	J = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
u:
	if J == 0 {
		goto B
	}
	goto A
aN:
	aF = *(*float64)(unsafe.Add(a, uint32(aj)))
	if ay&-129 == 67 {
		dB = 0
		dC = *(*int32)(unsafe.Add(a, _consts[1]))
		dD = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(aF))))
		J = base.B2i32(dD != dB)
		goto u
	}
	if ay == 4 {
		J = base.F64_ne(aF, float64(0))
		goto u
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto u
aa:
	if az == 0 {
		goto D
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	ak = b + 240
	aA = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if aA != 1 {
		goto aO
	}
	cs = *(*float64)(unsafe.Add(a, uint32(ak)))
	ct = float64(0)
	K = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
v:
	if K != 0 {
		f = k
		goto b
	}
	goto D
aO:
	aH = *(*float64)(unsafe.Add(a, uint32(ak)))
	if aA&-129 == 67 {
		dJ = 0
		dK = *(*int32)(unsafe.Add(a, _consts[1]))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(aH))))
		K = base.B2i32(dL != dJ)
		goto v
	}
	if aA == 4 {
		K = base.F64_ne(aH, float64(0))
		goto v
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto v
ab:
	be = base.I32_wrap_i64(b2)
	if I&-129 != 67 {
		goto aP
	}
	if be&-129 == 67 {
		goto aQ
	}
aP:
	if I != be {
		goto g
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(cu) {
		f = k
		goto b
	}
	goto g
aQ:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	dM = Fn2075(m, b+224, b+208)
	a = m.M
	if dM != 0 {
		f = k
		goto b
	}
	goto g
ac:
	dR = Fn1985(m, bh, 37)
	a = m.M
	y = dR
	goto ad
E:
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fQ
	Fn2092(m, b+3072, b+112, 6248, 1065096)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3080)))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	U = gs
	N = d2
	goto p
ae:
	bq = 2
	if base.B2i32(b4 == 0) == 0 {
		goto aR
	}
	U = float64(1)
	N = bq
	goto p
af:
	cx = float64(0)
	goto ag
aR:
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fO
	am = b + 128
	aB = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aB != 1 {
		goto aS
	}
	cy = *(*float64)(unsafe.Add(a, uint32(am)))
	cz = float64(0)
	C = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
w:
	if C != 0 {
		goto E
	}
	if C != 0 {
		goto aT
	}
	cA = float64(1)
aU:
	U = cA
	N = bq
	goto p
aS:
	aI = *(*float64)(unsafe.Add(a, uint32(am)))
	if aB&-129 == 67 {
		dY = 0
		dZ = *(*int32)(unsafe.Add(a, _consts[1]))
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(aI))))
		C = base.B2i32(d0 != dY)
		goto w
	}
	if aB == 4 {
		C = base.F64_ne(aI, float64(0))
		goto w
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto w
aT:
	cA = float64(0)
	goto aU
ah:
	d7 = Fn1985(m, bt, 7)
	a = m.M
	P = d7
	goto ai
aj:
	bw = bu
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bx)
	goto aq
aH:
	eq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bB+eq)+32))
	if u == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = b9
		*(*int64)(unsafe.Add(a, uint32(h))) = b9
		goto j
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = u
		goto j
	}
	if u&4398046511104 != 0 {
		Fn1964(m, h, u)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto j
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bm, b, bn, bo, j, d, A, B, bp, bq, br, n, C, bs, bt, bu int32
	var o, bv, bw, D, bx, by, bz, p, bA, bB, bC, E, bD, bE, bF, q int32
	var bG, bH, ah, bI, bJ, ai, bK, aj, ak, F, r, bL, bM, bN, bO, s int32
	var bP, bQ, t, al, am, an, f, bR, bS, ao, bT, bU, e, bV, k, G int32
	var ap, H, bW, bX, bY, I, J, K, bZ, b0, aq, ar, b1, b2, L, b3 int32
	var b4, b5, u, b6, b7, as, at, b8, b9, ca, cb, N, cc, cd, ce, v int32
	var au, cf, cg, ch, av, aw, O, w, ci, cj, ck, cl, l, cm, ax, x int32
	var ay, cn, co, cp, cq, cr, cs, ct int32
	var c, cu, cv, P, cw, g, cx, cy, cz, Q, cA, cB, cC, cD, cE, cF int64
	var az, cG, cH, R, cI, cJ, aA, cK, cL, cM, cN, cO, cP, cQ, aB, cR int64
	var cS, S, cT, cU, aC, aD, cV, cW, aE, cX, h, aF, cY, cZ, aG, aH int64
	var aI, aJ, c0, c1, c2, c3, aK, aL, c4, aM, c5, c6, c7, c8, c9, y int64
	var da, db, dc, dd, de, df, dg, dh, T, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, z, dx, dy, dz, U, aN, dA, aO int64
	var aP, dB, dC, aQ, aR, aS, aT, aU, aV, aW, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, aX, dQ, V, W, dR, dS, dT, dU, dV int64
	var dW, dX, dY, aY int64
	var X, aZ, Y, a0, a1, Z, dZ, aa, a2, a3, a4, a5, ab, d0, d1, a6 float64
	var a7, a8, a9, ac, d2, ba, bb, bc, bd, ad, i, d3, d4, d5, be, bf float64
	var bg, ae, d6, bh, bi, af, bj, bk, bl, ag, d7, d8 float64
	bm = m.G0
	b = bm - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+1072)) < 131073 {
		goto j
	}
	Fn465(m, b+1072)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(A) & 255
	aZ = base.F64_convert_i32_u(l1)
	if 1 < uint32((A+-1)&255) {
		goto u
	}
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	aa = Y
	g = 7
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	if 1 < uint64(g+-1) {
		goto v
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto m
	}
n:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	d8 = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	Fn2092(m, b+3120, b+64, 76240, 1134792)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	Fn1298(m, b+3120, b+48, b+32, b+16, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ct == 0 {
		goto w
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
x:
	m.G0 = b + 3136
	return
a:
	return
o:
	aa = float64(0)
	g = 7
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	dZ = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	aa = dZ
	g = cw
	goto l
u:
	if A&255 == 0 {
		goto o
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cv
	B = b + 768
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if P != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(B)))
	a1 = float64(0)
	n = base.F64_gt(a0, a1) | base.F64_lt(a0, a1)
d:
	if n == 0 {
		goto o
	}
	goto k
y:
	Z = *(*float64)(unsafe.Add(a, uint32(B)))
	if P&-129 == 67 {
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[1]))
		br = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(Z))))
		n = base.B2i32(br != bp)
		goto d
	}
	if P == 4 {
		n = base.F64_ne(Z, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto d
m:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	Fn2092(m, b+3120, b+736, 85840, 1134144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cC
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d0
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	Fn2092(m, b+3120, b+720, 85864, 1134216)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cF
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d1
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(az+-1) {
		goto z
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto p
	}
	goto b
v:
	if g == 0 {
		goto n
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	C = b + 752
	Q = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if Q != 1 {
		goto A
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(C)))
	a5 = float64(0)
	o = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
e:
	if o == 0 {
		goto n
	}
	goto m
A:
	ab = *(*float64)(unsafe.Add(a, uint32(C)))
	if Q&-129 == 67 {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[1]))
		bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(ab))))
		o = base.B2i32(bu != bs)
		goto e
	}
	if Q == 4 {
		o = base.F64_ne(ab, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto e
p:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	Fn2092(m, b+3120, b+688, 91304, 1134288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d2
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	Fn2092(m, b+960, b+672, 72264, 1255968)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	Fn1291(m, b+1040, b+656, b+640, b+624)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aB+-1) {
		goto B
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto q
	}
r:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aE
C:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cX
	h = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = base.I32_trunc_sat_f64_u(i)
	aF = h & 4294967295
	if aF != 7 {
		goto D
	}
	if ah == 0 {
		goto b
	}
D:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	Fn2092(m, b+3120, b+544, 91304, 1134432)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aI
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	Fn1294(m, b+3120, b+528, b+512, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	d3 = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d3
	d4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = b + 944
	bK = 3
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	F = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bL) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = r + ak
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(r)>>4)))) = uint8(bN)
	s = r
F:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_convert_i32_u(s)
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bQ + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	al = s + 16
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto G
	}
	an = am
H:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = j + base.I32_trunc_sat_f64_u(d5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c3)
	bR = 707
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bR)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4681036065081917440
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4607182418800017408
	bS = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bS)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if ao != 0 {
		goto I
	}
	bT = 0
	bU = m.G0
	e = bU - 32
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	G = Fn2053(m, k, k)
	a = m.M
	ap = k << 3
	if ap == bT {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bW, H+91704, ap)
J:
	if k < 1 {
		goto K
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 91704
	J = bX
	K = bY
L:
	aK = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aK&-8796093022208 != -1618481116086272 {
		aq = K
		goto M
	}
	bZ = Fn2062(m, base.I32_wrap_i64(aK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bZ)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c4
	Fn2059(m, G, J, e)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b0
M:
	ar = J + 1
	if k != ar {
		I = I + 8
		J = ar
		K = aq
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(G)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	Fn994(m, b+3120, b+480, 1056312, b+464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
N:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	da = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dd
	Fn1298(m, b+3120, b+448, b+432, b+416, b+400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l5))) = df
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	if 1 < uint64(h+-1) {
		goto O
	}
	be = float64(0)
	if base.F64_gt(i, be)|base.F64_lt(i, be) == 0 {
		af = i
		goto P
	}
Q:
	if aF != 72 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	as = 1
	bh = base.F64_convert_i32_u(b6)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	at = as & base.F64_eq(bh, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(at)
	if at != 1 {
		goto T
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	Fn156(m, b+928, b+352, b+336)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
T:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn2092(m, b+912, b+320, 91080, 1134504)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	Fn2092(m, b+896, b+304, 91336, 1134576)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	Fn1289(m, b+3120, b+288, b+272)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dx
	bi = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bi
	if 1 < uint64(z+-1) {
		goto U
	}
	af = bi
P:
	bj = float64(0)
	if base.F64_gt(af, bj)|base.F64_lt(af, bj) == 1 {
		goto s
	}
c:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[3]))))
	O = av * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(ci) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = w + aw
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(w)>>4)))) = uint8(ck)
	l = w
W:
	cm = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ax + l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ay = l + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, ax+ay, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dF
	Fn2092(m, b+928, b+160, 88456, 1134720)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	Fn1311(m, b+3120, b+144, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	Fn225(m, b+3120, l1, b+112, b+96)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dP
	Fn291(m, b+3120, l1, b+80)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
z:
	if az == 0 {
		goto b
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	D = b + 704
	R = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if R != 1 {
		goto X
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(D)))
	a9 = float64(0)
	p = base.F64_gt(a8, a9) | base.F64_lt(a8, a9)
f:
	if p == 0 {
		goto b
	}
	goto p
X:
	ac = *(*float64)(unsafe.Add(a, uint32(D)))
	if R&-129 == 67 {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[1]))
		bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ac))))
		p = base.B2i32(bz != bx)
		goto f
	}
	if R == 4 {
		p = base.F64_ne(ac, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto f
q:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	Fn2092(m, b+3120, b+592, 91304, 1134360)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	Fn1292(m, b+1024, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto C
B:
	if aB == 0 {
		goto r
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cS
	E = b + 608
	S = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if S != 1 {
		goto Y
	}
	bc = *(*float64)(unsafe.Add(a, uint32(E)))
	bd = float64(0)
	q = base.F64_gt(bc, bd) | base.F64_lt(bc, bd)
g:
	if q == 0 {
		goto r
	}
	goto q
Y:
	ad = *(*float64)(unsafe.Add(a, uint32(E)))
	if S&-129 == 67 {
		bD = 0
		bE = *(*int32)(unsafe.Add(a, _consts[1]))
		bF = *(*int32)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(ad))))
		q = base.B2i32(bF != bD)
		goto g
	}
	if S == 4 {
		q = base.F64_ne(ad, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto g
E:
	bO = Fn1985(m, ak, 7)
	a = m.M
	s = bO
	goto F
G:
	an = al
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ao)
	goto N
s:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dA
	au = base.I32_wrap_i64(aN)
	if au == 72 {
		goto Z
	}
	if au == 0 {
		goto aa
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dB
	Fn718(m, b+3120, b+192, 304, b+176, 1134648, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	goto c
t:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dz
	N = b + 256
	U = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if U != 1 {
		goto ab
	}
	bk = *(*float64)(unsafe.Add(a, uint32(N)))
	bl = float64(0)
	v = base.F64_gt(bk, bl) | base.F64_lt(bk, bl)
h:
	if v == 0 {
		goto c
	}
	goto s
U:
	if z == 0 {
		goto c
	}
	goto t
O:
	if h == 0 {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	L = b + 384
	T = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if T != 1 {
		goto ac
	}
	bf = *(*float64)(unsafe.Add(a, uint32(L)))
	bg = float64(0)
	u = base.F64_gt(bf, bg) | base.F64_lt(bf, bg)
i:
	if u != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	goto t
ac:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if T&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[1]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(ae))))
		u = base.B2i32(b5 != b3)
		goto i
	}
	if T == 4 {
		u = base.F64_ne(ae, float64(0))
		goto i
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto i
R:
	di = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	Fn1299(m, b+3120, b+368)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	as = base.B2i32(dk == 1)
	bh = d6
	goto S
ab:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if U&-129 == 67 {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[1]))
		ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(ag))))
		v = base.B2i32(ce != cc)
		goto h
	}
	if U == 4 {
		v = base.F64_ne(ag, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto h
aa:
	Fn1983(m, 42, 72808)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	dD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	Fn700(m, b+3120, b+240, b+224, b+208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	goto c
V:
	cl = Fn1985(m, aw, 72)
	a = m.M
	l = cl
	goto W
w:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto x
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, a2, b, aa, F, G, H, ab, a3, a4, a5, i, s, t, ac, a6 int32
	var ad, ae, a7, a8, af, I, J, p, ag, a9, ba, ah, bb, ai, bc, aj int32
	var ak, d, e, c, al, bd, be, bf, bg, bh, bi, bj, bk, bl, K, bm int32
	var bn, bo, u, bp, L, bq, br, bs, v, bt, bu, am, bv, an, ao, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, ap, bI, aq, ar, bJ int32
	var bK, bL, w, j, k, l, as, bM, x, y, z, A, B, n, bN, bO int32
	var at, au, bP, bQ, av, aw, N, ax, ay, bR, O, bS, bT, bU, bV int32
	var P, Q, C, f, az, aA, aB, aC, R, aD, aE, aF, aG, S, bW, bX float64
	var bY, T, bZ, b0, o, U, D, q, b1, b2, aH, b3, b4 float64
	var g, h, b5, b6, b7, b8, b9, ca, cb, cc, E, aI, aJ, cd, ce, cf int64
	var cg, ch, V, ci, cj, W, aK, aL, ck, cl, cm, cn, X, co, cp, cq int64
	var Y, aM, aN, cr, cs, ct, cu, aO, aP, aQ, aR, aS, cv, cw, cx, cy int64
	var cz, aT, cA, cB, aU, aV, cC, cD, aW, cE, cF, cG, cH, cI, Z, cJ int64
	var cK, cL, aX, aY, cM, cN, cO, cP, cQ, cR, aZ, a0, cS, cT, a1, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	_, _, _, _, _ = a6, a8, a9, bf, bh
	r = 0
	a2 = m.G0
	b = a2 - 3072
	m.G0 = b
	aa = -1
	F = r
	G = r
	H = r
	P = float64(0)
	ab = r
t:
	if aa == 1 {
		d = F
		e = G
		c = H
		f = P
		al = ab
		goto h
	}
	if 33030144 <= uint32(b+960) {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+960)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = P
	Fn465(m, b+960)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	i = a5 + l1
	s = i + 2800
	t = i + 2792
	Q = *(*float64)(unsafe.Add(a, uint32(i)+2792))
	C = base.F64_convert_i32_u(l1)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2800)))
	if ac != 0 {
		w = ac
		j = t
		k = s
		l = i
		o = C
		U = Q
		goto j
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Q
	x = t
	y = s
	z = i
	D = C
b:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	A = x
	B = y
	n = z
	q = D
v:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	Fn888(m, b+560, b+168, b+152)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = q
	if a1 != 1 {
		goto k
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(b1, b2)
	at = 1
w:
	aH = *(*float64)(unsafe.Add(a, uint32(n)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aH
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(au) & 255
	if at == 0 {
		goto l
	}
	if au&255 != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aH, b3)
x:
	m.G0 = b + 3072
	return
a:
	bQ = int32(m.ExcTag)
	c5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bQ == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
j:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(w) & 255
	as = w & 255
	if uint32(as) < 6 {
		x = j
		y = k
		z = l
		D = o
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(U) == 0)&base.B2i32(as == 7) != 0 {
		x = j
		y = k
		z = l
		D = o
		goto b
	}
	if (w|128)&255 == 195 {
		x = j
		y = k
		z = l
		D = o
		goto b
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	aY = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = o
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn651(m, b+592, b+200, b+184)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cP
	A = j
	B = k
	n = l
	q = o
	goto v
h:
	if al != 0 {
		goto A
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn742(m, b+816, b+72, b+56, b+40, b+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn1981(m, b+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a6 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = ae
	a7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if ad < a7 {
		ai = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = C
	a8 = 0
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	if af <= I {
		ag = I
		goto B
	}
	J = I
C:
	if J != 0 {
		goto D
	}
	p = 8
E:
	if p < af {
		J = p
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = p
	ag = p
B:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[25]))
	ah = Fn461(m, ba, ag*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = ah
	if ah != 0 {
		goto F
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = bc + ai*164 + -164
	ak = b + 540
	if ak == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	d = t
	e = s
	c = i
	f = C
	al = 0
	goto h
F:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = bb
	goto m
D:
	p = J << 1
	goto E
G:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b7 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b7
	bh = 8
	b8 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	Fn2092(m, b+912, b+520, 104120, 1192032)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	Fn1309(m, b+896, b+504)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	aI = 4681892584639954944
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	Fn686(m, b+880, b+488, b+472)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	Fn1317(m, b+928, b+456, b+440)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	if 1 < uint64(V+-1) {
		goto H
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto n
	}
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = co
	if 1 < uint64(X+-1) {
		goto I
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto d
	}
J:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d))) = bW
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto e
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bu = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	if am == bu {
		goto e
	}
	if uint32(l1) < uint32(am) {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	an = int32(uint32(l1) >> 5)
	ao = bv + an&134217472 + an&224
	cr = *(*int64)(unsafe.Add(a, uint32(ao)))
	cs = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if cr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cs^-1) == 0 {
		goto e
	}
L:
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(l1)>>9)))) = uint8(bx)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	ct = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	Fn2092(m, b+672, b+360, 104120, 1192104)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = 4681893684151582720
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn1305(m, b+656, b+344, b+328)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = -4616189618054758400
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aS
	cv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if cv != aS {
		goto M
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(bX, float64(-1)) != 0 {
		goto o
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	Fn2092(m, b+864, b+280, 104120, 1192176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = 4681896432930652160
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	Fn1305(m, b+624, b+264, b+248)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = -4616189618054758400
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aW
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if cE != aW {
		goto O
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(bY, float64(-1)) == 0 {
		goto p
	}
	T = float64(104200)
q:
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = T
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(c)+2808)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bH = 0
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap == bH {
		goto r
	}
	if uint32(l1) < uint32(ap) {
		goto Q
	}
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = int32(uint32(l1) >> 5)
	ar = bI + aq&134217472 + aq&224
	cK = *(*int64)(unsafe.Add(a, uint32(ar)))
	cL = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if cK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cL^-1) == 0 {
		goto r
	}
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(l1)>>9)))) = uint8(bK)
r:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b0 = *(*float64)(unsafe.Add(a, uint32(d)))
	w = bL
	j = d
	k = e
	l = c
	o = f
	U = b0
	goto j
n:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	ck = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	Fn1292(m, b+704, b+408, b+392)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	goto c
H:
	if V == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	K = b + 424
	W = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if W != 1 {
		goto R
	}
	aB = *(*float64)(unsafe.Add(a, uint32(K)))
	aC = float64(0)
	u = base.F64_gt(aB, aC) | base.F64_lt(aB, aC)
f:
	if u == 0 {
		goto c
	}
	goto n
R:
	R = *(*float64)(unsafe.Add(a, uint32(K)))
	if W&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[1]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(R))))
		u = base.B2i32(bo != bm)
		goto f
	}
	if W == 4 {
		u = base.F64_ne(R, float64(0))
		goto f
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto f
d:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aM
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	bt = 195
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bt)
	goto K
I:
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	L = b + 376
	Y = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if Y != 1 {
		goto S
	}
	aF = *(*float64)(unsafe.Add(a, uint32(L)))
	aG = float64(0)
	v = base.F64_gt(aF, aG) | base.F64_lt(aF, aG)
g:
	if v != 0 {
		goto J
	}
	goto d
S:
	S = *(*float64)(unsafe.Add(a, uint32(L)))
	if Y&-129 == 67 {
		bq = 0
		br = *(*int32)(unsafe.Add(a, _consts[1]))
		bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(S))))
		v = base.B2i32(bs != bq)
		goto g
	}
	if Y == 4 {
		v = base.F64_ne(S, float64(0))
		goto g
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto g
o:
	bC = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(bC)
	aT = 4681894783663210496
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	bA = Fn2087(m, b+312, b+296)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto N
	}
	goto o
p:
	T = float64(0)
	goto q
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	bF = Fn2087(m, b+232, b+216)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != -1 {
		goto p
	}
	T = float64(104200)
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	cW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	Fn602(m, b+848, b+136, b+120)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	at = base.B2i32(c0 == 1)
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	Fn602(m, l0, b+104, b+88)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto x
y:
	av = int32(c5)
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	N = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = b + 540
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ay == 0 {
		goto s
	}
	if ax == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if bR == ax {
		goto T
	}
	O = 0
U:
	if O != 0 {
		b4 = *(*float64)(unsafe.Add(a, uint32(b)+3064))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+3060))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+3056))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+3052))
		aa = O
		F = bT
		G = bU
		H = bS
		P = b4
		ab = aw
		goto t
	}
	Fn23(m, N, aw)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	O = ay
	goto U
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var cn, b, co, cp, ae, s, cq, cr, c, af, F, cs, ct, cu, ag, ah int32
	var ai, aj, G, cv, H, I, cw, cx, t, cy, cz, cA, cB, J, cC, cD int32
	var cE, w, cF, cG, cH, cI, ak, e, al, cJ, cK, cL, cM, am, an, ao int32
	var ap, aq, ar, K, x, cN, cO, cP, j, y, as, cQ, at, cR, L, au int32
	var av, cS, cT, aw, ax, cU, ay, cV, N, az, aA, cW, aB, aC, cX, aD int32
	var cY, O, aE, aF, cZ, aG, aH, c0, aI, c1, P, aJ, aK, c2, aL, aM int32
	var c3, aN, c4, Q, aO, aP, c5, aQ, c6, c7, c8, aR, c9, R, aS, aT int32
	var da, aU, db, S, aV, aW, dc, aX, dd, T, aY, aZ, de, a0, df, U int32
	var a1, a2, dg, a3, dh, V, a4, a5, di, dj, dk, dl, dm, dn, do, dp int32
	var d, dq, dr, a6, r, a7, a8, ds, dt, du, dv, dw, a9, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, W, dL, dM, X, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, z int64
	var d3, ba, bb, d4, d5, d6, d7, d8, d9, ea, bc, bd, be, eb, ec, bf int64
	var bg, bh, bi, bj, A, bk, ed, ee, bl, bm, bn, bo, bp, B, bq, ef int64
	var eg, br, bs, bt, bu, bv, C, bw, eh, ei, bx, by, bz, bA, bB, D int64
	var bC, ej, ek, bD, bE, bF, bG, bH, E, bI, bJ, el, em, en, eo, ep int64
	var bK, bL, bM, bN, Y, bO, bP, bQ, bR, bS, Z, bT, bU, bV, aa, bW int64
	var bX, bY, ab, bZ, b0, b1, ac, eq, er, es, et, eu, ev, u, v, ew int64
	var ex, ey, ez, b2, b3, b4, eA, eB, eC, eD, b5, b6, b7, eE, eF, eG int64
	var eH, b8, b9, ca, eI, eJ, eK, eL, cb, cc, cd, eM, eN, eO, eP, ce int64
	var cf, cg, eQ, eR, eS, eT int64
	var eU, eV, eW, ch, ci, eX, eY, cj, ck, cl, cm, ad, eZ, e0, e1, f float64
	var e2, g, h, i, k, l, n, o, p, q, e3, e4, e5, e6, e7 float64
	cn = m.G0
	b = cn - 5136
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(co-(b+992)) < 131073 {
		goto l
	}
	Fn465(m, b+992)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae != 33 {
		goto Q
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dr
	s = b + 848
	cq = 0
	cr = m.G0
	c = cr - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	eU = *(*float64)(unsafe.Add(a, uint32(b+680)))
	F = af + base.I32_trunc_sat_f64_u(eU)
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if cs == cq {
		goto R
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ct != 0 {
		goto S
	}
R:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a6
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	ds = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ds
	ag = base.I32_wrap_i64(a8)
	if ag == 33 {
		goto T
	}
	if ag != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665131079630323712
m:
	m.G0 = c + 48
	dv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dw
	ah = b + 664
	ai = 7648
	aj = 8
	a9 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if a9&-129 == 67 {
		goto V
	}
	t = 0
c:
	ci = base.F64_convert_i32_s(t)
W:
	if base.F64_eq(ci, float64(0)) != 0 {
		goto n
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dE
	Fn146(m, b+976, l1, b+648, b+632)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if cz != 7 {
		goto X
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto Y
	}
X:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dG
	Fn2092(m, b+960, b+616, 320, 1159056)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l9))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dK
	Fn2092(m, b+3088, b+600, 85776, 1159128)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = eY
	if 1 < uint64(W+-1) {
		goto Z
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto d
	}
o:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dQ
	Fn2092(m, b+928, b+568, 102784, 1159200)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	Fn2092(m, b+3088, b+552, 85760, 1159272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = dV
	*(*float64)(unsafe.Add(a, uint32(l7))) = eZ
	dW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dX
	Fn2092(m, b+912, b+536, 102800, 1159344)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l8))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	Fn2092(m, b+3088, b+520, 85752, 1159416)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e0
n:
	b2 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if b2 == 0 {
		goto p
	}
	if b2 != 7 {
		goto aa
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(e3) == 0 {
		goto p
	}
aa:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	eC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eD
	Fn223(m, b+3088, l1, b+232, b+216, b+200)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
p:
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if b5 == 0 {
		goto q
	}
	if b5 != 7 {
		goto ab
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(e4) == 0 {
		goto q
	}
ab:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	b7 = 4680711709151723520
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eH
	Fn223(m, b+3088, l1, b+184, b+168, b+152)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
q:
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if b8 == 0 {
		goto r
	}
	if b8 != 7 {
		goto ac
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(e5) == 0 {
		goto r
	}
ac:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	ca = 4681797476884152320
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	eK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	Fn223(m, b+3088, l1, b+136, b+120, b+104)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
r:
	cb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if cb == 0 {
		goto s
	}
	if cb != 7 {
		goto ad
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(e6) == 0 {
		goto s
	}
ad:
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	cd = 4681795277860896768
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	eO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	Fn223(m, b+3088, l1, b+88, b+72, b+56)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
s:
	ce = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if ce == 0 {
		goto t
	}
	if ce != 7 {
		goto ae
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(e7) == 0 {
		goto t
	}
ae:
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	cg = 4681796377372524544
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	eS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	Fn223(m, b+3088, l1, b+40, b+24, b+8)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
t:
	m.G0 = b + 5136
	return
a:
	return
Q:
	if ae == 6 {
		goto af
	}
	ch = float64(0)
ag:
	ci = ch
	goto W
S:
	cu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = *(*int64)(unsafe.Add(a, uint32(af+cu)))
	if r == 0 {
		a7 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a7
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a7
		goto b
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto b
	}
	if r&4398046511104 != 0 {
		Fn1964(m, c+32, r)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665148671816368128
	goto m
T:
	dt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = du
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	eV = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eV))
	goto m
V:
	eW = *(*float64)(unsafe.Add(a, uint32(ah)))
	G = base.I32_trunc_sat_f64_u(eW)
	if ai == G {
		t = 1
		goto c
	}
	cv = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + G
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if cw != aj {
		goto ah
	}
	if a9 == 195 {
		goto ai
	}
	cx = Fn2073(m, ai, G, aj)
	a = m.M
	t = cx
	goto c
ah:
	t = cv
	goto c
ai:
	dx = *(*int64)(unsafe.Add(a, uint32(I+4)))
	dy = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	dz = *(*int64)(unsafe.Add(a, uint32(I+4)))
	dA = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	t = base.B2i32(dx == dy) & base.B2i32(dz == dA)
	goto c
af:
	ch = float64(1)
	goto ag
u:
	Fn1983(m, 42, 73624)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = z
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	if z == 0 {
		goto u
	}
	if z != 7 {
		goto aj
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(e1) == 0 {
		goto u
	}
aj:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ak + l1
	f = *(*float64)(unsafe.Add(a, uint32(e)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+640)))
	ba = base.I64_extend_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4680711709151723520
	if 33030144 <= uint32(b+3088) {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cJ-(b+3088)) < 131073 {
		goto v
	}
	Fn465(m, b+3088)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
v:
	e2 = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = e2
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d4
	Fn2092(m, b+3056, b+504, 86240, 1089504)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	Fn1291(m, b+928, b+488, b+472, b+456)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+672)))
	g = *(*float64)(unsafe.Add(a, uint32(e)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = g
	bc = base.I64_extend_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bc
	h = *(*float64)(unsafe.Add(a, uint32(e)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	i = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+736)))
	bd = base.I64_extend_i32_u(an)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	be = base.I64_extend_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	if base.I32_wrap_i64(z) != 72 {
		goto ak
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aq = 72
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	K = ap * 12
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(cN) <= uint32(x) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = x + ar
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(x)>>4)))) = uint8(aq)
	j = x
am:
	y = ak + j
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ec
	as = b + 376
	k = *(*float64)(unsafe.Add(a, uint32(as)))
	bf = *(*int64)(unsafe.Add(a, uint32(as)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto e
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto an
	}
	bh = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bh) {
		goto ao
	}
	bi = bh
ap:
	A = bi
w:
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cT + j
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	if A == 0 {
		goto aq
	}
	bk = A
ar:
	*(*int64)(unsafe.Add(a, uint32(aw+cS)+16)) = bk
	ed = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ee
	ax = b + 360
	l = *(*float64)(unsafe.Add(a, uint32(ax)))
	bl = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto f
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto as
	}
	bn = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bn) {
		goto at
	}
	bo = bn
au:
	B = bo
x:
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cW + j
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	if B == 0 {
		goto av
	}
	bq = B
aw:
	*(*int64)(unsafe.Add(a, uint32(aB+8)+16)) = bq
	ef = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eg
	aC = b + 344
	n = *(*float64)(unsafe.Add(a, uint32(aC)))
	br = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	bs = br + -1
	if 3 < uint64(bs) {
		goto g
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ax
	}
	bt = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bt) {
		goto ay
	}
	bu = bt
az:
	C = bu
y:
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cZ + j
	*(*int32)(unsafe.Add(a, uint32(aG))) = 3
	if C == 0 {
		goto aA
	}
	bw = C
aB:
	*(*int64)(unsafe.Add(a, uint32(aG+16)+16)) = bw
	eh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ei
	aH = b + 328
	o = *(*float64)(unsafe.Add(a, uint32(aH)))
	bx = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	by = bx + -1
	if 3 < uint64(by) {
		goto h
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aC
	}
	bz = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bz) {
		goto aD
	}
	bA = bz
aE:
	D = bA
z:
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = c2 + j
	*(*int32)(unsafe.Add(a, uint32(aL))) = 4
	if D == 0 {
		goto aF
	}
	bC = D
aG:
	*(*int64)(unsafe.Add(a, uint32(aL+24)+16)) = bC
	ej = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ek
	aM = b + 312
	p = *(*float64)(unsafe.Add(a, uint32(aM)))
	bD = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	bE = bD + -1
	if 3 < uint64(bE) {
		goto i
	}
	switch base.I32_wrap_i64(bE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aH
	}
	bF = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bF) {
		goto aI
	}
	bG = bF
aJ:
	E = bG
A:
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = c5 + j
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 5
	if E == 0 {
		goto aK
	}
	bI = E
aL:
	*(*int64)(unsafe.Add(a, uint32(aQ+32)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(y))) = 5
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(j)
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = el
	Fn660(m, b+3088, b+296, b+280)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
aM:
	u = 7
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = v
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l6))) = v
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l7))) = v
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l9))) = v
	*(*int64)(unsafe.Add(a, uint32(l8))) = v
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = u
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ez
	Fn398(m, b+3088, l1, b+264, b+248)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto o
Z:
	if W == 0 {
		goto d
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dM
	J = b + 584
	X = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if X != 1 {
		goto aN
	}
	cl = *(*float64)(unsafe.Add(a, uint32(J)))
	cm = float64(0)
	w = base.F64_gt(cl, cm) | base.F64_lt(cl, cm)
j:
	if w != 0 {
		goto o
	}
	goto d
aN:
	ad = *(*float64)(unsafe.Add(a, uint32(J)))
	if X&-129 == 67 {
		cC = 0
		cD = *(*int32)(unsafe.Add(a, _consts[1]))
		cE = *(*int32)(unsafe.Add(a, uint32(cD+base.I32_trunc_sat_f64_u(ad))))
		w = base.B2i32(cE != cC)
		goto j
	}
	if X == 4 {
		w = base.F64_ne(ad, float64(0))
		goto j
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto j
ak:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	Fn2092(m, b+864, b+440, 108416, 1258920)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	switch al + -1 {
	case 0:
		goto aO
	default:
	case 3:
		goto aP
	}
aQ:
	Y = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
B:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	q = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto k
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aR
	}
	bQ = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bQ) {
		goto aS
	}
	bR = bQ
aT:
	Z = bR
C:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	switch am + -1 {
	case 0:
		goto aU
	default:
	case 3:
		goto aV
	}
aW:
	aa = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	switch an + -1 {
	case 0:
		goto aX
	default:
	case 3:
		goto aY
	}
aZ:
	ab = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	switch ao + -1 {
	case 0:
		goto a0
	default:
	case 3:
		goto a1
	}
a2:
	ac = be<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
F:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	er = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn1327(m, b+3088, b+424, b+408, b+392, 5, b+776)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aM
al:
	cP = Fn1985(m, ar, aq)
	a = m.M
	j = cP
	goto am
e:
	A = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
an:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
a3:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a4:
	A = base.I64_extend_i32_u(av) | -2212217395085312
	goto w
ao:
	bi = 9221120237041090560
	goto ap
G:
	cQ = 0
	at = Fn1963(m, cQ, 4)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	L = at + cR
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(k, float64(0))
	if uint64(bj) < 4294967296 {
		goto a5
	}
	au = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	av = at
	goto a4
a5:
	au = 1
	goto a6
aq:
	bk = -2243003720663040
	goto ar
f:
	B = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto x
as:
	if base.F64_ge(l, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
a7:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aA = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
a8:
	B = base.I64_extend_i32_u(aA) | -2212217395085312
	goto x
at:
	bo = 9221120237041090560
	goto au
H:
	cU = 0
	ay = Fn1963(m, cU, 4)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	N = ay + cV
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(l, float64(0))
	if uint64(bp) < 4294967296 {
		goto a9
	}
	az = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = az
	aA = ay
	goto a8
a9:
	az = 1
	goto ba
av:
	bq = -2243003720663040
	goto aw
g:
	C = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
ax:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
bb:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bc:
	C = base.I64_extend_i32_u(aF) | -2212217395085312
	goto y
ay:
	bu = 9221120237041090560
	goto az
I:
	cX = 0
	aD = Fn1963(m, cX, 4)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aD + cY
	bv = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(n, float64(0))
	if uint64(bv) < 4294967296 {
		goto bd
	}
	aE = 2
be:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aE
	aF = aD
	goto bc
bd:
	aE = 1
	goto be
aA:
	bw = -2243003720663040
	goto aB
h:
	D = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
aC:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
bf:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bg:
	D = base.I64_extend_i32_u(aK) | -2212217395085312
	goto z
aD:
	bA = 9221120237041090560
	goto aE
J:
	c0 = 0
	aI = Fn1963(m, c0, 4)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aI + c1
	bB = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(o, float64(0))
	if uint64(bB) < 4294967296 {
		goto bh
	}
	aJ = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aJ
	aK = aI
	goto bg
bh:
	aJ = 1
	goto bi
aF:
	bC = -2243003720663040
	goto aG
i:
	E = bD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto A
aH:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto i
	}
bj:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	aP = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bk:
	E = base.I64_extend_i32_u(aP) | -2212217395085312
	goto A
aI:
	bG = 9221120237041090560
	goto aJ
K:
	c3 = 0
	aN = Fn1963(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aN + c4
	bH = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(p, float64(0))
	if uint64(bH) < 4294967296 {
		goto bl
	}
	aO = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aO
	aP = aN
	goto bk
bl:
	aO = 1
	goto bm
aK:
	bI = -2243003720663040
	goto aL
aP:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto aQ
	}
bn:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	aT = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bo:
	Y = base.I64_extend_i32_u(aT) | -2212217395085312
	goto B
aO:
	bL = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bL) {
		goto bp
	}
	bM = bL
bq:
	Y = bM
	goto B
bp:
	bM = 9221120237041090560
	goto bq
L:
	c8 = 0
	aR = Fn1963(m, c8, 4)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aR + c9
	bN = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(f, float64(0))
	if uint64(bN) < 4294967296 {
		goto br
	}
	aS = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aS
	aT = aR
	goto bo
br:
	aS = 1
	goto bs
k:
	Z = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
aR:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
bt:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bu:
	Z = base.I64_extend_i32_u(aW) | -2212217395085312
	goto C
aS:
	bR = 9221120237041090560
	goto aT
M:
	da = 0
	aU = Fn1963(m, da, 4)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aU + db
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(q, float64(0))
	if uint64(bS) < 4294967296 {
		goto bv
	}
	aV = 2
bw:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aV
	aW = aU
	goto bu
bv:
	aV = 1
	goto bw
aV:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aW
	}
bx:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
by:
	aa = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto D
aU:
	bT = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bT) {
		goto bz
	}
	bU = bT
bA:
	aa = bU
	goto D
bz:
	bU = 9221120237041090560
	goto bA
N:
	dc = 0
	aX = Fn1963(m, dc, 4)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aX + dd
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(g, float64(0))
	if uint64(bV) < 4294967296 {
		goto bB
	}
	aY = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aY
	aZ = aX
	goto by
bB:
	aY = 1
	goto bC
aY:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto aZ
	}
bD:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bE:
	ab = base.I64_extend_i32_u(a2) | -2212217395085312
	goto E
aX:
	bW = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bW) {
		goto bF
	}
	bX = bW
bG:
	ab = bX
	goto E
bF:
	bX = 9221120237041090560
	goto bG
O:
	de = 0
	a0 = Fn1963(m, de, 4)
	a = m.M
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	U = a0 + df
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(h, float64(0))
	if uint64(bY) < 4294967296 {
		goto bH
	}
	a1 = 2
bI:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a1
	a2 = a0
	goto bE
bH:
	a1 = 1
	goto bI
a1:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bJ
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto a2
	}
bJ:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	a5 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bK:
	ac = base.I64_extend_i32_u(a5) | -2212217395085312
	goto F
a0:
	bZ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bZ) {
		goto bL
	}
	b0 = bZ
bM:
	ac = b0
	goto F
bL:
	b0 = 9221120237041090560
	goto bM
P:
	dg = 0
	a3 = Fn1963(m, dg, 4)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	V = a3 + dh
	b1 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(i, float64(0))
	if uint64(b1) < 4294967296 {
		goto bN
	}
	a4 = 2
bO:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a4
	a5 = a3
	goto bK
bN:
	a4 = 1
	goto bO
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, I, J, z, p, bp, bq, br, bs, l, bt, K, q, L, bu, bv int32
	var bw, bx, N, O, A, r, by, bz, bA, bB, f, P, bC, s, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, Q, bN, bO, bP, bQ, B, bR, bS int32
	var bT, bU, R, S, T, C, t, bV, bW, bX, n, u, U, bY, V, bZ int32
	var D, W, X, b0, b1, Y, b2, b3, b4, b5, Z, aa, ab, E, v, b6 int32
	var b7, b8, o, w, ac, b9, ad, ca, F, ae, af, cb, cc, ag, cd, ce int32
	var cf int32
	var c, ah, ai, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aj, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, G, ak, cB, cC, H, al, cD int64
	var cE, am, an, cF, cG, ao, ap, cH, cI, aq, ar, cJ, cK, cL, cM, as int64
	var at, cN, cO, cP, cQ, cR, cS, au, av, cT, cU, cV, cW, aw, ax, cX int64
	var cY, ay, az, cZ, c0, c1, c2, aA, aB, c3, c4, c5, c6, i, c7, c8 int64
	var c9, da, db, dc, dd, de, aC, aD, df, dg, dh, di, dj, dk, dl, dm int64
	var aE, aF, aG, aH, dn, do, dp, dq, aI, aJ, aK, aL, aM, aN, aO, x int64
	var aP, j, aQ, aR, aS, dr, aT, aU, d, ds, dt, aV, aW, aX, aY, aZ int64
	var a0, a1, y, a2, k, a3, a4, a5, du, a6, a7, e, dv, dw int64
	var a8, dx, dy, dz, g, h float64
	a9 = m.G0
	b = a9 - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+1632)) < 131073 {
		goto d
	}
	Fn465(m, b+1632)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bc == 0 {
		goto j
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ah
	ai = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	Fn718(m, b+1616, b+1008, 73776, b+992, 1108080, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	Fn2092(m, b+1600, b+976, 88576, 1108152)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bf != 1 {
		goto k
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cn
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_add(a8, float64(1))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cq
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	if base.I32_wrap_i64(aj) == 0 {
		goto m
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	Fn718(m, b+1472, b+944, 88576, b+928, 1108224, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a8
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bi == 0 {
		goto n
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	Fn718(m, b+1568, b+912, 89560, b+896, 1108296, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	Fn2092(m, b+1472, b+880, 89584, 1108368)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ak
	if base.I32_wrap_i64(G) != 7 {
		goto o
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto p
	}
o:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cC
	Fn2092(m, b+1472, b+864, 89600, 1108440)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = H
	al = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = al
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	if base.I32_wrap_i64(H) != 7 {
		goto q
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto r
	}
q:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cE
	Fn2092(m, b+1472, b+848, 89624, 1108512)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = am
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	z = I * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(bp) <= uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = p + J
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(p)>>4)))) = uint8(br)
	l = p
t:
	bt = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	q = K + l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	L = l + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(bo+l))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(l)
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	Fn2092(m, b+1472, b+832, 89640, 1108584)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	Fn1289(m, b+1520, b+816, b+800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bw != 0 {
		goto e
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(dz) != 0 {
		goto e
	}
	bx = 6
	N = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	A = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	by = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(by) <= uint32(r) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = r + O
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	bA = 72
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(r)>>4)))) = uint8(bA)
	f = r
v:
	P = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	s = bC + f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	Fn1292(m, b+1168, b+672, b+656)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	Fn2059(m, f, 0, b+640)
	a = m.M
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	at = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	Fn1292(m, b+1136, b+624, b+608)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cQ
	Fn2059(m, f, 1, b+592)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	Fn2059(m, f, 2, b+576)
	a = m.M
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	Fn2059(m, f, 3, b+560)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cU
	Fn2059(m, f, 4, b+544)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	Fn2092(m, b+1472, b+528, 89560, 1108656)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	Fn2059(m, f, 5, b+512)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(f)
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cY
	Fn2092(m, b+1472, b+496, 89640, 1108728)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c2
	Fn1296(m, b+1472, b+480, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	Fn1292(m, b+1472, b+432, b+416)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c6
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[14]))
	bL = Fn1963(m, bJ, 6)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bL + bM
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK + 335
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	Fn264(m, b+1472, b+400, l1, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	B = l4
w:
	dp = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
	m.G0 = b + 3680
	return
a:
	return
r:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	E = aa * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(b6) <= uint32(v) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = v + ab
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(v)>>4)))) = uint8(Z)
	o = v
y:
	w = b5 + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aV = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	ac = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(ac)))
	aX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto b
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto z
	}
	aZ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aZ) {
		goto A
	}
	a0 = aZ
B:
	y = a0
f:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = cc + o
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if y == 0 {
		goto C
	}
	a2 = y
D:
	*(*int64)(unsafe.Add(a, uint32(ag+cb)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = k
	a3 = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(o)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	Fn232(m, b+1472, b+288, b+272, b+256, b+240)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a7
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	Fn742(m, b+1232, b+224, b+208, b+192, b+176)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	Fn1981(m, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	R = 72
	S = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	C = S * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bV) <= uint32(t) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = t + T
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(t)>>4)))) = uint8(R)
	n = t
F:
	u = bU + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aI = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	U = b + 144
	g = *(*float64)(unsafe.Add(a, uint32(U)))
	aK = *(*int64)(unsafe.Add(a, uint32(U)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto c
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	aM = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aM) {
		goto H
	}
	aN = aM
I:
	x = aN
g:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = b1 + n
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if x == 0 {
		goto J
	}
	aP = x
K:
	*(*int64)(unsafe.Add(a, uint32(Y+b0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j
	aQ = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(n)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	Fn232(m, b+1472, b+128, b+112, b+96, b+80)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aU
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn742(m, b+1376, b+64, b+48, b+32, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	Fn1981(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1983(m, 42, 72808)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1983(m, 42, 72808)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1983(m, 42, 72808)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	Fn740(m, b+1472, b+960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto l
s:
	bs = Fn1985(m, J, 72)
	a = m.M
	l = bs
	goto t
e:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	aD = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aD
	df = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	Fn1294(m, b+1472, b+784, b+768, b+752)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	Fn2092(m, b+1472, b+736, 89560, 1108944)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aF
	aG = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	Fn1294(m, b+1472, b+720, b+704, b+688)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = b + 1520
	goto w
u:
	bB = Fn1985(m, O, 72)
	a = m.M
	f = bB
	goto v
E:
	bX = Fn1985(m, T, R)
	a = m.M
	n = bX
	goto F
c:
	x = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
G:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
M:
	x = base.I64_extend_i32_u(X) | -2212217395085312
	goto g
H:
	aN = 9221120237041090560
	goto I
h:
	bY = 0
	V = Fn1963(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = V + bZ
	aO = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(aO) < 4294967296 {
		goto N
	}
	W = 2
O:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	X = V
	goto M
N:
	W = 1
	goto O
J:
	aP = -2243003720663040
	goto K
x:
	b8 = Fn1985(m, ab, Z)
	a = m.M
	o = b8
	goto y
b:
	y = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto f
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
P:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
Q:
	y = base.I64_extend_i32_u(af) | -2212217395085312
	goto f
A:
	a0 = 9221120237041090560
	goto B
i:
	b9 = 0
	ad = Fn1963(m, b9, 4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ad + ca
	a1 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(h, float64(0))
	if uint64(a1) < 4294967296 {
		goto R
	}
	ae = 2
S:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	af = ad
	goto Q
R:
	ae = 1
	goto S
C:
	a2 = -2243003720663040
	goto D
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, k, az, aA, aB, s, A, aC, aD, aE, t, aF, aG int32
	var aH, n, aI, B, aJ, aK, aL, aM, C, aN, aO, aP, l, aQ, D, E int32
	var F, aR, G, aS, aT, aU, aV, aW, aX, H, I, aY, e, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, f, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var c, J, K, bx, by, L, N, bz, bA, bB, bC, O, P, bD, bE, Q int64
	var bF, bG, bH, bI, R, S, T, bJ, bK, bL, bM, bN, bO, bP, u, bQ int64
	var bR, bS, v, U, bT, bU, V, W, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, g, ca, X, Y, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, Z, aa, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var ab, cu, ac, cv, cw, ad, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ae, af, w, cS, cT int64
	var cU, cV, cW, ag, ah, o, h, cX, cY, cZ, c0, c1, c2, ai, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, aj, ak, al, am, x, dh, di, dj, y, dk, an, ao, j float64
	var d, p, q, ap, aq, dl, dm, dn, ar, do, dp, as, at, z, dq, au float64
	var av, r, i, dr float64
	_, _ = aQ, aR
	aw = m.G0
	b = aw - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+896)) < 131073 {
		goto l
	}
	Fn465(m, b+896)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 4 < uint32(k) {
		goto m
	}
	if int32(1)<<(uint(k)%32)&22 == 0 {
		goto m
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	Fn888(m, l0, b+656, b+640)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
A:
	m.G0 = b + 2944
	return
a:
	return
m:
	if k < 6 {
		goto f
	}
	if k != 7 {
		goto B
	}
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(de) == 0 {
		goto f
	}
B:
	if k|128 == 195 {
		goto f
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	N = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	Fn651(m, b+880, b+624, b+608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
C:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	Fn888(m, l2, b+592, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	A = s + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(A)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	df = *(*float64)(unsafe.Add(a, uint32(A)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = df
	if Q != 9 {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	Fn1106(m, b+832, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
E:
	u = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bQ
	if 1 < uint64(u+-1) {
		goto F
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto n
	}
g:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
	goto A
f:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bC
	goto C
D:
	R = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	Fn2092(m, b+800, b+560, 30832, 1251432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dg
	T = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn1291(m, b+800, b+544, b+528, b+512)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	goto E
n:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 195
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	Fn2092(m, b+688, b+448, 30944, 1089576)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
G:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bW
	if B != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(dh))))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aJ)
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bZ != 1 {
		goto o
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if b0 != 1 {
		goto o
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+800))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_lt(di, dj) != 0 {
		goto p
	}
J:
	as = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+808))
	at = *(*float64)(unsafe.Add(a, uint32(b)+800))
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if af != 1 {
		goto K
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	z = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if ae != 1 {
		h = w
		i = z
		goto c
	}
	if base.F64_ne(as, at) != 0 {
		h = w
		i = z
		goto c
	}
	o = w
	r = z
q:
	if o&-129 != 67 {
		goto r
	}
	e = base.I32_trunc_sat_f64_u(r)
	aZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if aZ != e {
		goto L
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = a0
L:
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a1 != e {
		goto M
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = a2
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a3 != e {
		goto N
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = a4
N:
	a5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a5 != e {
		goto O
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = a6
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[39]))
	if a7 != e {
		goto P
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = a8
P:
	a9 = *(*int32)(unsafe.Add(a, _consts[41]))
	if a9 != e {
		goto Q
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ba
Q:
	bb = *(*int32)(unsafe.Add(a, _consts[43]))
	if bb != e {
		goto R
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = bc
R:
	bd = *(*int32)(unsafe.Add(a, _consts[45]))
	if bd != e {
		goto r
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = be
r:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = r
s:
	da = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l2))) = db
	goto g
F:
	if u == 0 {
		goto g
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bS
	t = b + 464
	v = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if v != 1 {
		goto S
	}
	al = *(*float64)(unsafe.Add(a, uint32(t)))
	am = float64(0)
	n = base.F64_gt(al, am) | base.F64_lt(al, am)
h:
	if n == 0 {
		goto g
	}
	goto n
S:
	x = *(*float64)(unsafe.Add(a, uint32(t)))
	if v&-129 == 67 {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[1]))
		aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(x))))
		n = base.B2i32(aH != aF)
		goto h
	}
	if v == 4 {
		n = base.F64_ne(x, float64(0))
		goto h
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto h
H:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	Fn1299(m, b+848, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto I
p:
	if B != 195 {
		goto d
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b5 != 1 {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ge(y, float64(0)) == 0 {
		goto d
	}
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = s + base.I32_trunc_sat_f64_u(dk)
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(y, base.F64_convert_i32_s(aN)) == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	an = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = an
	j = an
T:
	if base.F64_ne(j, float64(34)) != 0 {
		goto U
	}
	d = float64(87408)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d
	p = *(*float64)(unsafe.Add(a, uint32(b)+784))
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	q = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if Y != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	D = base.B2i32(X != 1) | base.F64_ne(p, q)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(D)
	if D != 0 {
		goto e
	}
i:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if cu != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	do = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(do, float64(1))
X:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cx&4294967167 != 67 {
		goto Y
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	Fn2068(m, b+688, b+32, b+16)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
Z:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cL
j:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aW == 1 {
		goto aa
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn773(m, b+688, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cP
aa:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	dp = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(dp, float64(1))
	goto G
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b4
	aL = Fn2087(m, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto J
	}
	goto p
t:
	d = float64(87464)
	goto b
u:
	if base.I32_wrap_i64(g) != 1 {
		goto j
	}
	if l != 62 {
		goto j
	}
	goto t
ab:
	if base.F64_eq(j, float64(62)) != 0 {
		goto t
	}
	goto j
v:
	if base.I32_wrap_i64(g) != 1 {
		goto u
	}
	if l != 60 {
		goto u
	}
	d = float64(87456)
	goto b
ac:
	if base.F64_ne(j, float64(60)) != 0 {
		goto ab
	}
	d = float64(87456)
	goto b
w:
	if base.I32_wrap_i64(g) != 1 {
		goto v
	}
	if l != 39 {
		goto v
	}
	d = float64(87440)
	goto b
ad:
	if base.F64_ne(j, float64(39)) != 0 {
		goto ac
	}
	d = float64(87440)
	goto b
x:
	if base.I32_wrap_i64(g) != 1 {
		goto w
	}
	if l != 38 {
		goto w
	}
	d = float64(87424)
	goto b
U:
	if base.F64_ne(j, float64(38)) != 0 {
		goto ad
	}
	d = float64(87424)
	goto b
ae:
	l = base.I32_trunc_sat_f64_u(ao)
	aQ = base.B2i32(base.I32_wrap_i64(g) != 1)
	if base.I32_wrap_i64(g) != 1 {
		goto x
	}
	if l != 34 {
		goto x
	}
	d = float64(87408)
	goto b
d:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	Fn1307(m, b+688, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ca
	ao = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if g != 1 {
		goto ae
	}
	j = ao
	goto T
e:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	Fn1308(m, b+768, b+208, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+776))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if aa&4294967167 != 67 {
		goto af
	}
	if Z&4294967167 != 67 {
		goto k
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	Fn2068(m, b+688, b+128, b+112)
	a = m.M
ag:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+696))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ab = ct
	ar = dn
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	goto i
V:
	E = base.I32_wrap_i64(X)
	F = base.I32_wrap_i64(Y)
	if F&-129 != 67 {
		goto ai
	}
	if E&-129 == 67 {
		goto aj
	}
ai:
	if F == E {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4607182418800017408
	goto e
aj:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	G = Fn2075(m, b+240, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	if G != 0 {
		goto al
	}
	aq = float64(1)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aq
	if G != 0 {
		goto i
	}
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	aR = base.B2i32(base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(q))
	if base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(q) {
		goto an
	}
	ap = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ap
	if base.I32_trunc_sat_f64_u(p) != base.I32_trunc_sat_f64_u(q) {
		goto e
	}
	goto i
an:
	ap = float64(1)
	goto ao
al:
	aq = float64(0)
	goto am
k:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	Fn847(m, b+688, b+160, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto ag
af:
	if aa != 1 {
		goto k
	}
	if Z != 1 {
		goto k
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ab = 1
	ar = base.F64_add(dl, dm)
	goto ah
W:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn602(m, b+784, b+96, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto X
Y:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	Fn847(m, b+688, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	goto Z
c:
	if h&-129 != 67 {
		goto y
	}
	f = base.I32_trunc_sat_f64_u(i)
	bf = *(*int32)(unsafe.Add(a, _consts[31]))
	if bf != f {
		goto ap
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bg
ap:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	if bh != f {
		goto aq
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = bi
aq:
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	if bj != f {
		goto ar
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bk
ar:
	bl = *(*int32)(unsafe.Add(a, _consts[37]))
	if bl != f {
		goto as
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = bm
as:
	bn = *(*int32)(unsafe.Add(a, _consts[39]))
	if bn != f {
		goto at
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bo
at:
	bp = *(*int32)(unsafe.Add(a, _consts[41]))
	if bp != f {
		goto au
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = bq
au:
	br = *(*int32)(unsafe.Add(a, _consts[43]))
	if br != f {
		goto av
	}
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = bs
av:
	bt = *(*int32)(unsafe.Add(a, _consts[45]))
	if bt != f {
		goto y
	}
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bu
y:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	Fn1308(m, b+688, b+352, b+336, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c3
	if h != 1 {
		goto z
	}
	if ai != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	dr = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(i, dr)
	goto s
K:
	H = base.I32_wrap_i64(ae)
	I = base.I32_wrap_i64(af)
	if I&-129 != 67 {
		goto aw
	}
	if H&-129 == 67 {
		goto ax
	}
aw:
	if I != H {
		cS = *(*int64)(unsafe.Add(a, uint32(b)+824))
		dq = *(*float64)(unsafe.Add(a, uint32(b)+816))
		h = cS
		i = dq
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+824))
	av = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(as) != base.I32_trunc_sat_f64_u(at) {
		h = ah
		i = av
		goto c
	}
	o = ah
	r = av
	goto q
ax:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	aY = Fn2075(m, b+384, b+368)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+824))
	au = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if aY != 0 {
		o = ag
		r = au
		goto q
	}
	h = ag
	i = au
	goto c
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	Fn602(m, b+688, b+304, b+288)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	goto s
}
func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, L, N, x, o, bN, bO, bP, bQ, c, bR, p, O int32
	var P, bS, Q, bT, R, y, bU, bV, S, bW, T, d, U, bX, V, bY int32
	var k, e, bZ, W, b0, X, Y, b1, b2, b3, Z, b4, aa, b5, b6, ab int32
	var b7, ac, ad, b8, b9, ca, ae, cb, af, ag, cc, ah, cd, ai, ce, aj int32
	var ak, cf, al, am, z, q, cg, ch, ci, cj, r, ck, cl, s, an, ao int32
	var ap, f, cm, cn, aq, co, cp, h, cq, l, A, ar, B, cr, cs, ct int32
	var C, D, E, cu, cv, as, at, cw, au, cx, av, aw, F, t, cy, cz int32
	var cA, cB, u, cC, cD, v, ax, ay, az, j, cE, cF, aA, cG, cH, i int32
	var cI, n, G, aB, H, cJ, cK, cL, I, J, K, cM, cN, aC, aD, cO int32
	var cP, aE, cQ, aF, aG, cR, cS, cT, cU, aH, cV, aI, aJ, cW, cX, cY int32
	var cZ, aK, c0, aL, aM, c1, c2, c3, c4, aN, c5, aO, aP, c6, c7, c8 int32
	var c9, aQ, da, aR, aS, db, dc, dd, de, df, aT, dg, aU, dh, di, dj int32
	var aV, dk, aW, dl, dm, dn, aX, do, aY, dp, dq, dr, aZ, ds, a0, dt int32
	var du, dv, a1, dw, a2, dx, dy, dz, a3, dA, a4, dB, dC, dD, a5, dE int32
	var a6, dF, dG, dH, a7, dI, a8, dJ, dK, dL, a9, dM, ba, dN, dO, dP int32
	var bb, dQ, bc, dR, dS, bd, be, dT, bf, dU, dV, dW, bg, dX, bh, dY int32
	var dZ, d0, bi, d1, bj, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei int32
	var bk, bl, ej, ek, el, em, w, bm, en, bn, bo, eo, bp, ep, eq, er int64
	var es, bq, br, bs, et, bt, eu, ev, ew, bu, ex, ey, bv, bw, bx, ez int64
	var eA, by, bz, bA, eB, eC, bB, bC, bD, eD, eE, eF, eG, bE, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, bF, bG, f3, f4, bH int64
	var f5, g, bI, bJ, f6, f7, f8, f9, ga, gb float64
	bK = m.G0
	b = bK - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bL-(b+848)) < 131073 {
		goto g
	}
	Fn465(m, b+848)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	L = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[3]))))
	x = L * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(bN) <= uint32(o) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = o + N
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = 37
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(o)>>4)))) = uint8(bP)
	c = o
k:
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bR+c))) = l1
	p = c + 32
	O = 0
l:
	P = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bS + p
	*(*uint8)(unsafe.Add(a, uint32(Q+-16))) = uint8(P)
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(Q+-24))) = bl
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bT + p
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(R+-8))) = bl
	y = O + 2
	if 6 != y {
		p = p + 32
		O = y
		goto l
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bV + c + y<<4
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(bU)
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bW+c)+4)) = 7
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	U = Fn1963(m, T, 6)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + bX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 78
	bY = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + k
	bZ = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bZ)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(U)
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	if W == bY {
		goto h
	}
	if uint32(c) < uint32(W) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	X = int32(uint32(c) >> 5)
	Y = b0 + X&134217472 + X&224
	ej = *(*int64)(unsafe.Add(a, uint32(Y)))
	ek = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if ej&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ek^-1) == 0 {
		goto h
	}
m:
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>9)))) = uint8(b2)
h:
	b3 = 0
	Z = Fn1963(m, b3, 6)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + b4
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = d + 81
	b5 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(Z)
	b6 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == b6 {
		goto i
	}
	if uint32(c) < uint32(ab) {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = int32(uint32(c) >> 5)
	ad = b7 + ac&134217472 + ac&224
	el = *(*int64)(unsafe.Add(a, uint32(ad)))
	em = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(em^-1) == 0 {
		goto i
	}
n:
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(c)>>9)))) = uint8(b9)
i:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = k + ca
	f5 = *(*float64)(unsafe.Add(a, uint32(ae)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = f5
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = en
	Fn1302(m, b+832, b+624, b+608)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = 0
	ag = Fn1963(m, af, 6)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + cc
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah))) = d + 79
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	g = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = g
	cd = 0
	ai = Fn1963(m, cd, 6)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = ai + ce
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aj))) = d + 80
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	bI = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bI
	ak = b + 784
	cf = 16
	al = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	z = al * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(cg) <= uint32(q) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = q + am
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(q)>>4)))) = uint8(ci)
	r = q
p:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(r)
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	s = cl + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	an = r + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto q
	}
	ap = ao
r:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ap
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = k + base.I32_trunc_sat_f64_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	cm = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(cm)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bI
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = g
	cn = 9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cn)
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	if aq != 0 {
		goto s
	}
	co = 0
	cp = m.G0
	h = cp - 32
	m.G0 = h
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[50])))
	A = Fn2053(m, l, l)
	a = m.M
	ar = l << 3
	if ar == co {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+cr, B+76264, ar)
t:
	if l < 1 {
		goto u
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 76264
	D = cs
	E = ct
v:
	bn = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if bn&-8796093022208 != -1618481116086272 {
		as = E
		goto w
	}
	cu = Fn2062(m, base.I32_wrap_i64(bn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cu)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bo
	eo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = eo
	Fn2059(m, A, D, h)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	as = cv
w:
	at = D + 1
	if l != at {
		C = C + 8
		D = at
		E = as
		goto v
	}
u:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	ep = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	Fn994(m, b+720, b+592, 1054080, b+576)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
x:
	es = *(*int64)(unsafe.Add(a, uint32(b)+792))
	au = b + 768
	cx = 3
	av = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[3]))))
	F = av * 12
	t = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(cy) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = t + aw
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(t)>>4)))) = uint8(cA)
	u = t
z:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(u)
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	v = cD + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ax = u + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto A
	}
	az = ay
B:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = az
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = k + base.I32_trunc_sat_f64_u(f6)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(es)
	cE = 1793
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(cE)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bJ
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bq
	cF = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	if aA != 0 {
		goto C
	}
	cG = 0
	cH = m.G0
	i = cH - 32
	m.G0 = i
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[52])))
	G = Fn2053(m, n, n)
	a = m.M
	aB = n << 3
	if aB == cG {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+cJ, H+76384, aB)
D:
	if n < 1 {
		goto E
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 76384
	J = cK
	K = cL
F:
	br = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if br&-8796093022208 != -1618481116086272 {
		aC = K
		goto G
	}
	cM = Fn2062(m, base.I32_wrap_i64(br))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(cM)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bs
	et = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	Fn2059(m, G, J, i)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cN
G:
	aD = J + 1
	if n != aD {
		I = I + 8
		J = aD
		K = aC
		goto F
	}
E:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(G)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	eu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ew
	Fn994(m, b+720, b+560, 1054152, b+544)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = f7
	if uint32(base.I32_wrap_i64(bu)) < 3 {
		goto b
	}
	cP = 0
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	if aE == cP {
		goto b
	}
	if uint32(c) < uint32(aE) {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = int32(uint32(c) >> 5)
	aG = cQ + aF&134217472 + aF&224
	ex = *(*int64)(unsafe.Add(a, uint32(aG)))
	ey = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if ex&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ey^-1) == 0 {
		goto b
	}
I:
	cR = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(c)>>9)))) = uint8(cS)
b:
	bv = 4679710603814633472
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	Fn831(m, b+720, b+528)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = f8
	if uint32(base.I32_wrap_i64(bx)) < 3 {
		goto c
	}
	cU = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	if aH == cU {
		goto c
	}
	if uint32(c) < uint32(aH) {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = int32(uint32(c) >> 5)
	aJ = cV + aI&134217472 + aI&224
	ez = *(*int64)(unsafe.Add(a, uint32(aJ)))
	eA = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if ez&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eA^-1) == 0 {
		goto c
	}
J:
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
c:
	by = 4679987130989019136
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn831(m, b+720, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = f9
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto d
	}
	cZ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	if aK == cZ {
		goto d
	}
	if uint32(c) < uint32(aK) {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = int32(uint32(c) >> 5)
	aM = c0 + aL&134217472 + aL&224
	eB = *(*int64)(unsafe.Add(a, uint32(aM)))
	eC = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eC^-1) == 0 {
		goto d
	}
K:
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(c)>>9)))) = uint8(c2)
d:
	bB = 4679988780256460800
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	Fn831(m, b+720, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ga
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto e
	}
	c4 = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	if aN == c4 {
		goto e
	}
	if uint32(c) < uint32(aN) {
		goto L
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = int32(uint32(c) >> 5)
	aP = c5 + aO&134217472 + aO&224
	eD = *(*int64)(unsafe.Add(a, uint32(aP)))
	eE = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if eD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eE^-1) == 0 {
		goto e
	}
L:
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(c)>>9)))) = uint8(c7)
e:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eG
	Fn2092(m, b+816, b+480, 74416, 1079568)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = gb
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto f
	}
	c9 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if aQ == c9 {
		goto f
	}
	if uint32(c) < uint32(aQ) {
		goto M
	}
	da = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = int32(uint32(c) >> 5)
	aS = da + aR&134217472 + aR&224
	eH = *(*int64)(unsafe.Add(a, uint32(aS)))
	eI = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eI^-1) == 0 {
		goto f
	}
M:
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(c)>>9)))) = uint8(dc)
f:
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd == 0 {
		goto N
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	Fn718(m, b+720, b+464, 76456, b+448, 1079640, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eO
	df = 0
	aT = Fn1963(m, df, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = aT + dg
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 83
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aT)
	dh = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dh == 0 {
		goto O
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eS
	Fn718(m, b+720, b+432, 76520, b+416, 1079712, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	dj = 0
	aV = Fn1963(m, dj, 6)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + dk
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + 84
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aV)
	dl = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dl == 0 {
		goto P
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	Fn718(m, b+720, b+400, 76584, b+384, 1080000, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e0
	dn = 0
	aX = Fn1963(m, dn, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + do
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = d + 85
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aX)
	dp = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dp == 0 {
		goto Q
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e4
	Fn718(m, b+720, b+368, 76720, b+352, 1080648, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e6
	dr = 0
	aZ = Fn1963(m, dr, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = aZ + ds
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a0))) = d + 86
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aZ)
	dt = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dt == 0 {
		goto R
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fa
	Fn718(m, b+720, b+336, 76736, b+320, 1080936, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fc
	dv = 0
	a1 = Fn1963(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + dw
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a2))) = d + 87
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a1)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dx == 0 {
		goto S
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fg
	Fn718(m, b+720, b+304, 76792, b+288, 1081152, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fi
	dz = 0
	a3 = Fn1963(m, dz, 6)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = a3 + dA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a4))) = d + 88
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a3)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dB == 0 {
		goto T
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	Fn718(m, b+720, b+272, 76808, b+256, 1082304, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fo
	dD = 0
	a5 = Fn1963(m, dD, 6)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = a5 + dE
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a6))) = d + 89
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a5)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dF == 0 {
		goto U
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fs
	Fn718(m, b+720, b+240, 77032, b+224, 1083384, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	dH = 0
	a7 = Fn1963(m, dH, 6)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + dI
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a8))) = d + 90
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a7)
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dJ == 0 {
		goto V
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fy
	Fn718(m, b+720, b+208, 77104, b+192, 1084968, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fA
	dL = 0
	a9 = Fn1963(m, dL, 6)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + dM
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ba))) = d + 91
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a9)
	dN = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dN == 0 {
		goto W
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fE
	Fn718(m, b+720, b+176, 77280, b+160, 1086120, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	dP = 0
	bb = Fn1963(m, dP, 6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + dQ
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bc))) = d + 92
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bb)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dR == 0 {
		goto X
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fK
	Fn718(m, b+720, b+144, 77360, b+128, 1086336, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fM
	bd = 0
	be = Fn1963(m, bd, 6)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + dT
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf))) = d + 93
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(be)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dU == 0 {
		goto Y
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	Fn718(m, b+720, b+112, 77384, b+96, 1086408, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fS
	dW = 0
	bg = Fn1963(m, dW, 6)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = bg + dX
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bh))) = d + 94
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bg)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dY == 0 {
		goto Z
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	Fn718(m, b+720, b+80, 77416, b+64, 1086624, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	d0 = 0
	bi = Fn1963(m, d0, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + d1
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bj))) = d + 95
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bi)
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if d2 == 0 {
		goto aa
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
	Fn718(m, b+720, b+48, 77432, b+32, 1086840, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bF
	bG = 4679945899302977536
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	Fn718(m, b+720, b+16, 75792, b, 1086912, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
		*(*int64)(unsafe.Add(a, uint32(l0))) = bH
		m.G0 = b + 2896
		return
	}
a:
	return
j:
	bQ = Fn1985(m, N, 37)
	a = m.M
	c = bQ
	goto k
o:
	cj = Fn1985(m, am, 7)
	a = m.M
	r = cj
	goto p
q:
	ap = an
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aq)
	goto x
y:
	cB = Fn1985(m, aw, 7)
	a = m.M
	u = cB
	goto z
A:
	az = ax
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aA)
	goto H
aa:
	Fn1983(m, 42, 72808)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1983(m, 42, 72808)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1983(m, 42, 72808)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1983(m, 42, 72808)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1983(m, 42, 72808)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1983(m, 42, 72808)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1983(m, 42, 72808)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1983(m, 42, 72808)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1983(m, 42, 72808)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1983(m, 42, 72808)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1983(m, 42, 72808)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1983(m, 42, 72808)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn1983(m, 42, 72808)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1983(m, 42, 72808)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cw, b, cx, cy, cz, cA, ai, aj, ak, cB, cC, cD, al, am, an, cE int32
	var cF, cG, cH, N, cI, cJ, cK, v, cL, O, cM, cN, cO, w, cP, x int32
	var ao, cQ, ap, aq, ar, P, y, cR, cS, cT, u, z, as, cU, at, cV int32
	var Q, au, av, cW, cX, aw, cY, cZ, o, ax, ay, az, R, A, c0, c1 int32
	var c2, n, B, aA, c3, aB, c4, S, aC, aD, c5, c6, aE, aF, c7, aG int32
	var c8, T, aH, aI, c9, aJ, aK, da, aL, db, U, aM, aN, dc, aO, dd int32
	var de, df, dg, dh, di, dj, dk, p, dl, dm, dn, do, aP, q, aQ, aR int32
	var aS, V, C, dp, dq, dr, l, D, aT, ds, aU, dt, W, aV, aW, du int32
	var dv, aX, aY, dw, aZ, dx, X, a0, a1, dy, a2, a3, dz, a4, dA, Y int32
	var a5, a6, dB, a7, a8, dC, a9, dD, Z, ba, bb, dE, bc, dF, dG, dH int32
	var dI, r, dJ int32
	var c, dK, dL, dM, dN, dO, bd, be, dP, dQ, dR, dS, dT, bf, dU, dV int64
	var dW, dX, dY, bg, bh, dZ, d0, bi, bj, d1, d2, aa, d3, d4, d5, ab int64
	var d6, d7, ac, d8, d9, ea, ad, eb, ec, ed, ee, bk, bl, bm, bn, bo int64
	var E, bp, bq, ef, eg, eh, ei, ej, ek, el, em, en, eo, br, ep, eq int64
	var bs, bt, bu, bv, bw, F, bx, er, es, by, bz, bA, bB, bC, G, bD int64
	var et, eu, bE, bF, bG, bH, bI, H, bJ, bK, ev, ew, ex, ey, ez, bL int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, bM, bN, bO, bP, bQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, bR, bS, bT, bU, bV, I, bW, e3, e4, bX, bY, bZ, b0, b1 int64
	var J, b2, e5, e6, b3, b4, b5, b6, b7, K, b8, e7, e8, b9, ca, cb int64
	var cc, cd, L, ce, cf, e9, fa, fb, fc, fd, fe, ff, cg, ch, ci, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, cj int64
	var s, ck, ae, cl, t, cm, af, cn, co, cp, cq, cr, ag, cs, ct, cu float64
	var cv, ah, fp, d, fq, fr, fs, e, f, g, ft, fu, fv, fw, fx, fy float64
	var fz, h, i, j, k, fA, fB, fC float64
	cw = m.G0
	b = cw - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cx-(b+1184)) < 131073 {
		goto p
	}
	Fn465(m, b+1184)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	Fn2092(m, b+1168, b+832, 88488, 1159488)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if dM == 1 {
		ai = b + 1168
		goto G
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dO
	Fn773(m, b+928, b+816)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ai = b + 928
G:
	s = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
I:
	if ak&16 != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto J
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	be = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = be
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bd
	Fn662(m, b+1104, b+800, b+784, 2012170045)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if dR == 1 {
		al = b + 1104
		goto K
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dT
	Fn773(m, b+928, b+768)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	al = b + 928
K:
	t = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
M:
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(an | 16)
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bf
	Fn718(m, b+1152, b+752, 88488, b+736, 1159560, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dY
	Fn2092(m, b+928, b+720, 88112, 1159632)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d0
	Fn2092(m, b+928, b+704, 89920, 1159704)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bi
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d2
	Fn2092(m, b+928, b+688, 88128, 1159776)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d3
	if 1 < uint64(aa+-1) {
		goto N
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		goto d
	}
e:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if cP != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ao = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(fp))))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(ao)
	if ao != 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	Fn2092(m, b+1072, b+400, 89864, 1159920)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aq = 72
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	P = ap * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(cR) <= uint32(y) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = y + ar
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(y)>>4)))) = uint8(aq)
	u = y
Q:
	z = x + u
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	as = b + 384
	d = *(*float64)(unsafe.Add(a, uint32(as)))
	bk = *(*int64)(unsafe.Add(a, uint32(as)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto f
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	bm = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bm) {
		goto S
	}
	bn = bm
T:
	E = bn
q:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cX + u
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	if E == 0 {
		goto U
	}
	bp = E
V:
	*(*int64)(unsafe.Add(a, uint32(aw+cW)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(u)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eh
	Fn660(m, b+1088, b+368, b+352)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	Fn218(m, b+928, l1, b+336, b+320)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	o = x + l1
	em = int64(*(*uint8)(unsafe.Add(a, uint32(o)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = em
	fq = *(*float64)(unsafe.Add(a, uint32(o)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = fq
	en = int64(*(*uint8)(unsafe.Add(a, uint32(o)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = en
	fr = *(*float64)(unsafe.Add(a, uint32(o)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fr
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(o)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eo
	fs = *(*float64)(unsafe.Add(a, uint32(o)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = fs
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[3]))))
	R = ax * 12
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(c0) <= uint32(A) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = A + az
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(A)>>4)))) = uint8(ay)
	n = A
X:
	B = x + n
	br = 3
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	aA = b + 304
	e = *(*float64)(unsafe.Add(a, uint32(aA)))
	bs = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	bt = bs + -1
	if uint64(br) < uint64(bt) {
		goto g
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Y
	}
	bu = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bu) {
		goto Z
	}
	bv = bu
aa:
	F = bv
r:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = c6 + n
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	if F == 0 {
		goto ab
	}
	bx = F
ac:
	*(*int64)(unsafe.Add(a, uint32(aE+c5)+16)) = bx
	er = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	aF = b + 288
	f = *(*float64)(unsafe.Add(a, uint32(aF)))
	by = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	bz = by + -1
	if 3 < uint64(bz) {
		goto h
	}
	switch base.I32_wrap_i64(bz) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ad
	}
	bA = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bA) {
		goto ae
	}
	bB = bA
af:
	G = bB
s:
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = c9 + n
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 2
	if G == 0 {
		goto ag
	}
	bD = G
ah:
	*(*int64)(unsafe.Add(a, uint32(aJ+8)+16)) = bD
	et = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	aK = b + 272
	g = *(*float64)(unsafe.Add(a, uint32(aK)))
	bE = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto i
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ai
	}
	bG = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bG) {
		goto aj
	}
	bH = bG
ak:
	H = bH
t:
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = dc + n
	*(*int32)(unsafe.Add(a, uint32(aO))) = 3
	if H == 0 {
		goto al
	}
	bJ = H
am:
	*(*int64)(unsafe.Add(a, uint32(aO+16)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(n)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ex
	Fn660(m, b+928, b+256, b+240)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
c:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	m.G0 = b + 3232
	return
a:
	return
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aj = 0
		goto an
	}
	ck = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), ck)), s)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto ao
	}
	cl = ae
ap:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
an:
	ak = aj
	goto I
ao:
	cl = base.F64_add(ae, ck)
	goto ap
b:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if dn != 72 {
		goto aq
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	Fn2092(m, b+1072, b+96, 89864, 1160208)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aP + l1
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(q)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	fx = *(*float64)(unsafe.Add(a, uint32(q)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = fx
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(q)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eZ
	fy = *(*float64)(unsafe.Add(a, uint32(q)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fy
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e0
	fz = *(*float64)(unsafe.Add(a, uint32(q)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = fz
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aR = 72
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	V = aQ * 12
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	dp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(dp) <= uint32(C) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = C + aS
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(C)>>4)))) = uint8(aR)
	l = C
as:
	D = aP + l
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	aT = b + 80
	h = *(*float64)(unsafe.Add(a, uint32(aT)))
	bR = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto j
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto at
	}
	bT = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bT) {
		goto au
	}
	bU = bT
av:
	I = bU
u:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = dv + l
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	if I == 0 {
		goto aw
	}
	bW = I
ax:
	*(*int64)(unsafe.Add(a, uint32(aX+du)+16)) = bW
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	aY = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(aY)))
	bX = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	bY = bX + -1
	if 3 < uint64(bY) {
		goto k
	}
	switch base.I32_wrap_i64(bY) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ay
	}
	bZ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bZ) {
		goto az
	}
	b0 = bZ
aA:
	J = b0
v:
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = dy + l
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	if J == 0 {
		goto aB
	}
	b2 = J
aC:
	*(*int64)(unsafe.Add(a, uint32(a2+8)+16)) = b2
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e6
	a3 = b + 48
	j = *(*float64)(unsafe.Add(a, uint32(a3)))
	b3 = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto l
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aD
	}
	b5 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(b5) {
		goto aE
	}
	b6 = b5
aF:
	K = b6
w:
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = dB + l
	*(*int32)(unsafe.Add(a, uint32(a7))) = 3
	if K == 0 {
		goto aG
	}
	b8 = K
aH:
	*(*int64)(unsafe.Add(a, uint32(a7+16)+16)) = b8
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
	a8 = b + 32
	k = *(*float64)(unsafe.Add(a, uint32(a8)))
	b9 = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	ca = b9 + -1
	if 3 < uint64(ca) {
		goto m
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aI
	}
	cb = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cb) {
		goto aJ
	}
	cc = cb
aK:
	L = cc
x:
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = dE + l
	*(*int32)(unsafe.Add(a, uint32(bc))) = 4
	if L == 0 {
		goto aL
	}
	ce = L
aM:
	*(*int64)(unsafe.Add(a, uint32(bc+24)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(D))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = fb
	Fn583(m, b+1088, b+16, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto c
J:
	Fn1983(m, 42, 72808)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		am = 0
		goto aN
	}
	cm = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cm)), t)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aO
	}
	cn = af
aP:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aN:
	an = am
	goto M
aO:
	cn = base.F64_add(af, cm)
	goto aP
d:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d7
	Fn2092(m, b+928, b+656, 88144, 1159848)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ac
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	if 1 < uint64(ac+-1) {
		goto aQ
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto e
	}
	goto b
N:
	if aa == 0 {
		goto d
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d5
	N = b + 672
	ab = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ab != 1 {
		goto aR
	}
	cq = *(*float64)(unsafe.Add(a, uint32(N)))
	cr = float64(0)
	v = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
n:
	if v != 0 {
		goto e
	}
	goto d
aR:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if ab&-129 == 67 {
		cI = 0
		cJ = *(*int32)(unsafe.Add(a, _consts[1]))
		cK = *(*int32)(unsafe.Add(a, uint32(cJ+base.I32_trunc_sat_f64_u(ag))))
		v = base.B2i32(cK != cI)
		goto n
	}
	if ab == 4 {
		v = base.F64_ne(ag, float64(0))
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto n
aQ:
	if ac == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ea
	O = b + 640
	ad = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ad != 1 {
		goto aS
	}
	cu = *(*float64)(unsafe.Add(a, uint32(O)))
	cv = float64(0)
	w = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
o:
	if w == 0 {
		goto b
	}
	goto e
aS:
	ah = *(*float64)(unsafe.Add(a, uint32(O)))
	if ad&-129 == 67 {
		cM = 0
		cN = *(*int32)(unsafe.Add(a, _consts[1]))
		cO = *(*int32)(unsafe.Add(a, uint32(cN+base.I32_trunc_sat_f64_u(ah))))
		w = base.B2i32(cO != cM)
		goto o
	}
	if ad == 4 {
		w = base.F64_ne(ah, float64(0))
		goto o
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0)
	goto o
O:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	Fn1299(m, b+928, b+624)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bL
	eA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eA
	if bL != 1 {
		goto b
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ne(ft, float64(0)) != 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eC
	Fn2092(m, b+1056, b+608, 108416, 1258992)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eE
	Fn2092(m, b+1040, b+592, 89864, 1259064)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eK
	Fn1291(m, b+1088, b+576, b+560, b+544)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eO
	Fn218(m, b+928, l1, b+528, b+512)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eQ
	Fn2092(m, b+928, b+496, 108416, 1259208)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	p = dk + l1
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(p)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	fu = *(*float64)(unsafe.Add(a, uint32(p)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = fu
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(p)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	fv = *(*float64)(unsafe.Add(a, uint32(p)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fv
	fw = *(*float64)(unsafe.Add(a, uint32(p)+344))
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(p)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	eU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	eV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eV
	Fn1921(m, b+1072, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto c
P:
	cT = Fn1985(m, ar, aq)
	a = m.M
	u = cT
	goto Q
f:
	E = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto q
R:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
aT:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aU:
	E = base.I64_extend_i32_u(av) | -2212217395085312
	goto q
S:
	bn = 9221120237041090560
	goto T
y:
	cU = 0
	at = Fn1963(m, cU, 4)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = at + cV
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(d, float64(0))
	if uint64(bo) < 4294967296 {
		goto aV
	}
	au = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = au
	av = at
	goto aU
aV:
	au = 1
	goto aW
U:
	bp = -2243003720663040
	goto V
W:
	c2 = Fn1985(m, az, ay)
	a = m.M
	n = c2
	goto X
g:
	F = bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
Y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
aX:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aY:
	F = base.I64_extend_i32_u(aD) | -2212217395085312
	goto r
Z:
	bv = 9221120237041090560
	goto aa
z:
	c3 = 0
	aB = Fn1963(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aB + c4
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(e, float64(0))
	if uint64(bw) < 4294967296 {
		goto aZ
	}
	aC = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aC
	aD = aB
	goto aY
aZ:
	aC = 1
	goto a0
ab:
	bx = -2243003720663040
	goto ac
h:
	G = by<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
ad:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
a1:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a2:
	G = base.I64_extend_i32_u(aI) | -2212217395085312
	goto s
ae:
	bB = 9221120237041090560
	goto af
A:
	c7 = 0
	aG = Fn1963(m, c7, 4)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aG + c8
	bC = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(f, float64(0))
	if uint64(bC) < 4294967296 {
		goto a3
	}
	aH = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aH
	aI = aG
	goto a2
a3:
	aH = 1
	goto a4
ag:
	bD = -2243003720663040
	goto ah
i:
	H = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ai:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
a5:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a6:
	H = base.I64_extend_i32_u(aN) | -2212217395085312
	goto t
aj:
	bH = 9221120237041090560
	goto ak
B:
	da = 0
	aL = Fn1963(m, da, 4)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aL + db
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(g, float64(0))
	if uint64(bI) < 4294967296 {
		goto a7
	}
	aM = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aM
	aN = aL
	goto a6
a7:
	aM = 1
	goto a8
al:
	bJ = -2243003720663040
	goto am
aq:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fd
	Fn2092(m, b+1056, b+224, 108472, 1259280)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ff
	Fn2092(m, b+1040, b+208, 89864, 1259352)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	r = dI + l1
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(r)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	fA = *(*float64)(unsafe.Add(a, uint32(r)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = fA
	fB = *(*float64)(unsafe.Add(a, uint32(r)+344))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(r)+352)))
	fC = *(*float64)(unsafe.Add(a, uint32(r)+776))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(r)+784)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fB
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	fn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	fo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fo
	Fn1922(m, b+1088, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto c
ar:
	dr = Fn1985(m, aS, aR)
	a = m.M
	l = dr
	goto as
j:
	I = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
at:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
a9:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ba:
	I = base.I64_extend_i32_u(aW) | -2212217395085312
	goto u
au:
	bU = 9221120237041090560
	goto av
C:
	ds = 0
	aU = Fn1963(m, ds, 4)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aU + dt
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(h, float64(0))
	if uint64(bV) < 4294967296 {
		goto bb
	}
	aV = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aV
	aW = aU
	goto ba
bb:
	aV = 1
	goto bc
aw:
	bW = -2243003720663040
	goto ax
k:
	J = bX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ay:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
bd:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	a1 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
be:
	J = base.I64_extend_i32_u(a1) | -2212217395085312
	goto v
az:
	b0 = 9221120237041090560
	goto aA
D:
	dw = 0
	aZ = Fn1963(m, dw, 4)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aZ + dx
	b1 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(i, float64(0))
	if uint64(b1) < 4294967296 {
		goto bf
	}
	a0 = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a0
	a1 = aZ
	goto be
bf:
	a0 = 1
	goto bg
aB:
	b2 = -2243003720663040
	goto aC
l:
	K = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
aD:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
bh:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bi:
	K = base.I64_extend_i32_u(a6) | -2212217395085312
	goto w
aE:
	b6 = 9221120237041090560
	goto aF
E:
	dz = 0
	a4 = Fn1963(m, dz, 4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = a4 + dA
	b7 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(j, float64(0))
	if uint64(b7) < 4294967296 {
		goto bj
	}
	a5 = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a5
	a6 = a4
	goto bi
bj:
	a5 = 1
	goto bk
aG:
	b8 = -2243003720663040
	goto aH
m:
	L = b9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
aI:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto m
	}
bl:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bm:
	L = base.I64_extend_i32_u(bb) | -2212217395085312
	goto x
aJ:
	cc = 9221120237041090560
	goto aK
F:
	dC = 0
	a9 = Fn1963(m, dC, 4)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = a9 + dD
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(k, float64(0))
	if uint64(cd) < 4294967296 {
		goto bn
	}
	ba = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ba
	bb = a9
	goto bm
bn:
	ba = 1
	goto bo
aL:
	ce = -2243003720663040
	goto aM
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, J, j, a8, a9, ba, bb, ah, ai, bc, bd, be, bf, aj, bg, bh int64
	var bi, bj, bk, bl, bm, bn, ak, l, bo, bp, bq, br, al, bs, bt, bu int64
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, am, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV, bW, L int64
	var bX, bY, bZ, ao, ap, b0, b1, b2, b3, aq, b4, b5, b6, b7, b8 int64
	var b9, b, N, ca, cb, cc, cd, ce, cf, cg, ch, ci, k, c, cj, x int32
	var ar, as, O, at, au, P, Q, ck, o, cl, cm, av, R, aw, cn, ax int32
	var ay, az, co, aA, aB, S, cp, aC, aD, cq, aE, aF, cr, cs, ct, aG int32
	var cu, cv, T, cw, cx, cy, U, cz, cA, aH, cB, cC, cD, aI, p, y int32
	var V, W, X, aJ, aK, cE, cF, Y, q, aL, aM, z, cG, cH, cI, aN int32
	var r, cJ, cK, cL, aO, cM, cN, cO, aP, A, cP, aQ, B, cQ, aR, s int32
	var C, Z, aa, ab, aS, aT, cR, cS, ac, cT, cU, cV, cW, cX int32
	var cY, n, cZ, c0, t, ad, aU, aV, D, E, aW, g, c1, c2, u, ae float64
	var aX, aY, F, G, aZ, e, af, a0, h, c3, c4, H, v, i, f, c5 float64
	var a1, a2, a3, w, ag, I, c6, a4, a5, a6, a7 float64
	d = 0
	b9 = m.G0
	b = b9 - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == d {
		goto k
	}
	if J != 7 {
		goto F
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto k
	}
F:
	N = base.I32_wrap_i64(J)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto G
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn1124(m, b+496, b+480, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
H:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	Fn695(m, b+656, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+656))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto I
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = cZ
J:
	ad = float64(0)
	if base.F64_gt(t, ad)|base.F64_lt(t, ad) != 1 {
		E = ad
		goto m
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = t
		goto K
	}
	aU = float64(0)
	aV = base.F64_trunc(t)
	if base.F64_eq(aV, aU) != 0 {
		E = aU
		goto m
	}
	D = aV
K:
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	E = D
m:
	if base.F64_gt(E, n) == 0 {
		g = E
		goto e
	}
	g = n
e:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf != 1 {
		goto N
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = c1
O:
	ae = float64(0)
	if base.F64_gt(u, ae)|base.F64_lt(u, ae) != 1 {
		G = ae
		goto n
	}
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = u
		goto P
	}
	aX = float64(0)
	aY = base.F64_trunc(u)
	if base.F64_eq(aY, aX) != 0 {
		G = aX
		goto n
	}
	F = aY
P:
	if base.F64_lt(F, float64(0)) != 0 {
		goto Q
	}
	G = F
n:
	if base.F64_gt(G, n) == 0 {
		e = G
		goto f
	}
M:
	e = n
f:
	af = float64(0)
	a0 = base.F64_sub(e, g)
	if base.F64_lt(a0, af) != 0 {
		goto R
	}
	h = a0
S:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn795(m, b+592, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ci != 72 {
		goto g
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if bj != 72 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = base.I32_trunc_sat_f64_u(c3)
	cj = *(*int32)(unsafe.Add(a, uint32(k+c)+12))
	if cj != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = base.I32_trunc_sat_f64_u(c4)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	H = base.F64_convert_i32_u(c)
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	O = base.I32_trunc_sat_f64_s(g)
T:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(e)
U:
	if P <= O {
		goto V
	}
	Q = k + x
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = O
W:
	if uint32(ck) <= uint32(o) {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cl) <= uint32(o) {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(k+cm+o<<3)))
	if bk == 0 {
		goto c
	}
	av = o + 1
	if av < o {
		goto X
	}
	R = av
Y:
	if R < P {
		o = R
		goto W
	}
V:
	aw = 0
	cn = Fn2058(m, x, aw)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == aw {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_s(h)
Z:
	co = Fn2058(m, c, az)
	a = m.M
	v = base.F64_mul(h, float64(8))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(v)
aa:
	if S == 0 {
		goto ab
	}
	base.MemoryCopy(m, k+co, k+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(g, float64(8)), base.F64_convert_i32_u(cn))), S)
ab:
	if c == 0 {
		goto b
	}
	cp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	if aC == cp {
		goto b
	}
	aD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aC) {
		goto ac
	}
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = int32(uint32(c) >> 5)
	aF = cq + aE&134217472 + aE&224
	bl = *(*int64)(unsafe.Add(a, uint32(aF)))
	bm = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(aD))%64))&(bm^-1) == 0 {
		goto ad
	}
ac:
	cr = *(*int32)(unsafe.Add(a, _consts[9]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(c)>>9)))) = uint8(cs)
ad:
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aD))))
	if aG == 72 {
		goto b
	}
	if aG == 246 {
		goto b
	}
	cu = 72
	cv = *(*int32)(unsafe.Add(a, _consts[53]))
	T = int32(uint32(c) >> 13)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+T))))
	switch cw + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(h)
ag:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	V = y + c
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(p) {
		Y = y
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(p) {
		Y = y
		goto t
	}
	if uint32(W) < uint32(X) {
		goto ah
	}
	aJ = X
ai:
	aK = (aJ - p) << 3
	if aK == 0 {
		goto aj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, y+cE+p<<3, int32(0), aK)
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = cF
t:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
u:
	m.G0 = b + 672
	return
g:
	if base.F64_lt(g, e) == 0 {
		a7 = af
		goto ak
	}
	ag = float64(0)
	I = g
al:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn698(m, b+656, b+352, b+336)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c6, float64(0)) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	Fn648(m, b+656, b+320, b+304)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn649(m, b+656, b+288, b+272, b+256)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
am:
	a4 = float64(1)
	a5 = base.F64_add(ag, a4)
	a6 = base.F64_add(I, a4)
	if base.F64_lt(a6, e) != 0 {
		ag = a5
		I = a6
		goto al
	}
	a7 = a5
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn578(m, b+656, b+240, b+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto u
k:
	Fn1983(m, 42, 5024)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	goto H
a:
	return
I:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn740(m, b+656, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = c0
	goto J
L:
	aW = base.F64_add(n, D)
	if base.F64_lt(aW, float64(0)) == 0 {
		g = aW
		goto e
	}
	g = float64(0)
	goto e
Q:
	aZ = base.F64_add(n, F)
	if base.F64_lt(aZ, float64(0)) == 0 {
		e = aZ
		goto f
	}
	e = float64(0)
	goto f
N:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn740(m, b+656, b+400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = c2
	goto O
R:
	h = af
	goto S
c:
	if base.F64_lt(g, e) == 0 {
		w = float64(0)
		goto an
	}
	q = k + x
	i = float64(0)
	f = g
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_s(f)
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cG) <= uint32(z) {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cH) <= uint32(z) {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(k+cI+z<<3)))
	if bn == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	r = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cJ) <= uint32(r) {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cK) <= uint32(r) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+cL+r<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
as:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	B = base.I32_trunc_sat_f64_u(i)
at:
	if 2147483646 < uint32(B) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(B)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn2059(m, c, B, b+128)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
d:
	a1 = float64(1)
	a2 = base.F64_add(i, a1)
	a3 = base.F64_add(f, a1)
	if base.F64_lt(a3, e) != 0 {
		i = a2
		f = a3
		goto ao
	}
	w = a2
an:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto A
	}
	s = base.I32_trunc_sat_f64_u(w)
au:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = C + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(s) {
		ac = C
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(s) {
		ac = C
		goto B
	}
	if uint32(aa) < uint32(ab) {
		goto av
	}
	aS = ab
aw:
	aT = (aS - s) << 3
	if aT == 0 {
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryFill(m, C+cR+s<<3, int32(0), aT)
ax:
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = cS
B:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto u
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ay
	}
	ar = 2147483647
az:
	if base.F64_ne(g, g) != 0 {
		goto aA
	}
	as = ar
aB:
	O = as
	goto T
ay:
	ar = -2147483648
	goto az
aA:
	as = 0
	goto aB
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aC
	}
	at = 2147483647
aD:
	if base.F64_ne(e, e) != 0 {
		goto aE
	}
	au = at
aF:
	P = au
	goto U
aC:
	at = -2147483648
	goto aD
aE:
	au = 0
	goto aF
X:
	R = 2147483647
	goto Y
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aG
	}
	ax = 2147483647
aH:
	if base.F64_ne(h, h) != 0 {
		goto aI
	}
	ay = ax
aJ:
	az = ay
	goto Z
aG:
	ax = -2147483648
	goto aH
aI:
	ay = 0
	goto aJ
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aK
	}
	aA = 2147483647
aL:
	if base.F64_ne(v, v) != 0 {
		goto aM
	}
	aB = aA
aN:
	S = aB
	goto aa
aK:
	aA = -2147483648
	goto aL
aM:
	aB = 0
	goto aN
C:
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(c)>>4)))) = uint8(cu)
	goto b
af:
	if c&8191 != 0 {
		goto b
	}
	goto C
ae:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[54]))
	U = cy + T*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cz&8 == cx {
		aH = T
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aH = cA
aO:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	cC = base.I32_rem_u_s(c-aH<<13, cB)
	if cC == 0 {
		goto C
	}
	goto b
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aP
	}
	aI = 0
aQ:
	p = aI
	goto ag
aP:
	aI = -1
	goto aQ
ah:
	aJ = W
	goto ai
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aR
	}
	aL = 2147483647
aS:
	if base.F64_ne(f, f) != 0 {
		goto aT
	}
	aM = aL
aU:
	z = aM
	goto ap
aR:
	aL = -2147483648
	goto aS
aT:
	aM = 0
	goto aU
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn698(m, b+656, b+112, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c5, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	Fn647(m, b+656, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	if base.F64_gt(i, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto D
	}
	A = base.I32_trunc_sat_f64_u(i)
aV:
	if 2147483646 < uint32(A) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn2059(m, c, A, b)
	a = m.M
	goto d
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	r = aN
	goto aq
aW:
	aN = -1
	goto aX
x:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn647(m, b+528, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto as
ar:
	if l&4398046511104 != 0 {
		aO = b + 656
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
D:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aY
	}
	aP = 0
aZ:
	A = aP
	goto aV
aY:
	aP = -1
	goto aZ
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn650(m, b+656, b+48, b+32, b+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a0
	}
	aQ = 0
a1:
	B = aQ
	goto at
a0:
	aQ = -1
	goto a1
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn650(m, b+512, b+176, b+160, b+144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto d
A:
	if base.F64_gt(w, float64(0)) != 0 {
		goto a2
	}
	aR = 0
a3:
	s = aR
	goto au
a2:
	aR = -1
	goto a3
av:
	aS = aa
	goto aw
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bH, b, bI, bJ, bK, c, v, K, an, i, L, ao, ap, aq, ar, as int32
	var N, O, n, at, au, av, aw, P, w, o, ax, ay, az, Q, R, aA int32
	var aB, aC, aD, aE, S, x, aF, aG, bL, aH, y, T, bM, aI, U, aJ int32
	var aK, p, aL, aM, g, d, e, z, bN, V, q, aN, aO, aP, aQ, A int32
	var aR, bO, bP, aS, aT, r, W, bQ, aU, bR, aV, aW, bS, aX, B, bT int32
	var X, Y, C, aY, aZ, bU, D, Z, E, bV, a0, s, a1, a2, bW, a3 int32
	var a4, bX, a5, aa, bY, bZ, a6, ab, a7, a8, t, a9, b0, b1, ac, ad int32
	var ae, b2, ba, b3, j, b4, bb, b5, b6, b7, F, af, b8, b9, bc, bd int32
	var be, bf, bg, G, ca, ag, ah, cb, bh, bi, cc, H, bj, cd, bk, bl int32
	var ce, bm, bn, ai, cf, cg, I, J, bo, ch, ci, cj, ck, cl, cm, cn int32
	var co, k, bp, bq, cp, br, bs, bt, cq, bu, bv, cr, bw, bx, cs, ct int32
	var cu, by, cv, cw, aj, cx, cy, cz, ak, cA, cB, bz, cC, cD, cE int32
	var cF, cG, cH, cI, h, bA, bB, cJ, cK, cL, cM, bC, bD, cN, cO, bE int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, al, cX, cY, bF int64
	var f, am, cZ, u, l, bG float64
	_ = cl
	bH = m.G0
	b = bH - 224
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto p
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	Fn653(m, b+208, b+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
p:
	bK = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(h)
	if v == 5 {
		g = bK
		goto g
	}
	K = base.I32_trunc_sat_f64_u(f)
	an = 2147483647
	if uint32(K) < uint32(an) {
		goto q
	}
	i = an
r:
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	if v != 67 {
		goto s
	}
	ao = 1
	ap = L << (uint(ao) % 32)
	if ao <= ap {
		goto t
	}
	p = 374761393
e:
	aL = (int32(uint32(p)>>15) ^ p) * -2048144777
	aM = (int32(uint32(aL)>>13) ^ aL) * -1028477379
	g = int32(uint32(aM)>>16) ^ aM
g:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(am)
	if d == 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = c + d
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if z != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bN * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = V + q
	if v != 5 {
		goto v
	}
	if V < 1 {
		goto a
	}
	aO = base.I32_trunc_sat_f64_u(f)
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto w
	}
	aQ = aP
x:
	A = q
y:
	aR = c + A
	bO = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bO != aQ {
		goto z
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aR+18))))
	if bP&255 == 5 {
		j = A
		goto c
	}
z:
	aS = A + 20
	if aS < aN {
		A = aS
		goto y
	}
a:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cf = Fn710(m, b+16, b, g, 14)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto f
	}
	k = cf
h:
	bp = c + d
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if cp != 0 {
		goto A
	}
	br = c + bq + k*20
	*(*uint8)(unsafe.Add(a, uint32(br)+17)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(br)+8)) = bG
B:
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cq = 0
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	if bu == cq {
		goto b
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	bw = int32(uint32(d) >> 5)
	bx = cr + bw&134217472 + bw&224
	cX = *(*int64)(unsafe.Add(a, uint32(bx)))
	cY = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cY^-1) == 0 {
		goto D
	}
C:
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(d)>>9)))) = uint8(ct)
D:
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cu+bv))))
	if by == 7 {
		goto b
	}
	if by == 246 {
		goto b
	}
	cv = 7
	cw = *(*int32)(unsafe.Add(a, _consts[53]))
	aj = int32(uint32(d) >> 13)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+aj))))
	switch cx + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
b:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 224
	return
f:
	return
q:
	i = K
	goto r
s:
	S = L + i
	if L < 4 {
		y = i
		T = 374761393
		goto G
	}
	x = i
	aF = 374761393
H:
	aG = x + 4
	bL = *(*int32)(unsafe.Add(a, uint32(c+4+x)))
	aH = base.I32_rotl(bL*-1028477379+aF, int32(17)) * 668265263
	if x+8 <= S {
		x = aG
		aF = aH
		goto H
	}
	y = aG
	T = aH
G:
	if S == y {
		U = T
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aI = -1
	U = base.I32_rotl(bM&int32(int64(aI<<(uint((S-y)<<3)%32))^int64(aI))*-1028477379+T, int32(17)) * 668265263
I:
	aJ = (int32(uint32(U)>>15) ^ U) * -2048144777
	aK = (int32(uint32(aJ)>>13) ^ aJ) * -1028477379
	g = int32(uint32(aK)>>16) ^ aK
	goto g
t:
	aq = ap + i
	ar = 0
	as = ar
	N = ar
	O = 374761393
	n = i + 2
J:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+n+2))))
	au = int32(int64(at&255<<(uint(N)%32)) | int64(as))
	av = N + 8
	if av != 32 {
		P = au
		w = av
		o = O
		goto K
	}
	aw = 0
	P = aw
	w = aw
	o = base.I32_rotl(au*-1028477379+O, int32(17)) * 668265263
K:
	ax = int32(uint32(at) >> 8)
	if ax == 0 {
		Q = P
		R = w
		goto L
	}
	ay = int32(int64(ax<<(uint(w)%32)) | int64(P))
	az = w + 8
	if az == 32 {
		goto M
	}
	Q = ay
	R = az
L:
	if aq <= n {
		goto N
	}
	aC = Q
	aD = R
	aE = o
O:
	as = aC
	N = aD
	O = aE
	n = n + 2
	goto J
N:
	if R == 0 {
		p = o
		goto e
	}
	p = base.I32_rotl(Q*-1028477379+o, int32(17)) * 668265263
	goto e
M:
	aA = base.I32_rotl(ay*-1028477379+o, int32(17)) * 668265263
	aB = 0
	if n < aq {
		aC = aB
		aD = aB
		aE = aA
		goto O
	}
	p = aA
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
	J = I + -1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bo == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, _consts[55]))
	ci = *(*int32)(unsafe.Add(a, uint32(c+ch+bo*24)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ci+J*12+16))))
	if cj == 14 {
		k = J
		goto h
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn712(m, b+208, b+32)
	a = m.M
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ck&16 == 0 {
		goto Q
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cm + 1
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cn+J*20)+16)) = uint8(co)
	k = J
	goto h
R:
	I = af + 1
	goto d
i:
	if ai != 0 {
		I = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(l, float64(0)) != 0 {
		goto S
	}
	bm = 2147483647
T:
	if base.F64_ne(l, l) != 0 {
		goto U
	}
	bn = bm
V:
	ai = bn
	goto i
u:
	if v != 5 {
		goto W
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bb == 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[55]))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+b6+z*24)+8))
	F = b7 + c + 17
	af = b5
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if b8 != base.I32_trunc_sat_f64_u(f) {
		goto Y
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b9&255 == 5 {
		goto R
	}
Y:
	bc = af + 1
	if bb != bc {
		F = F + 12
		af = bc
		goto X
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-b4), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(l)
	goto i
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&8 != 0 {
		goto Z
	}
	if V < 1 {
		goto a
	}
	r = q
aa:
	W = c + r
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ != g {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aU == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto c
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(aU)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	bR = Fn2075(m, b+64, b+48)
	a = m.M
	if bR != 0 {
		j = r
		goto c
	}
ab:
	aV = r + 20
	if aV < aN {
		r = aV
		goto aa
	}
	goto a
w:
	aQ = aO
	goto x
Z:
	if aT&32 == 0 {
		goto ac
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	aW = b + 208
	bS = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b+112)))
	B = aX + base.I32_trunc_sat_f64_u(cZ)
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = aX + bT
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	C = Y & 31
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = int32(1) << (uint(Y) % 32)
	if aZ < 16 {
		D = bS
		goto k
	}
	if 15 < uint32(C) {
		goto ad
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if D == 0 {
		goto af
	}
	base.MemoryFill(m, Z, int32(0), D)
af:
	if aY < 1 {
		goto ag
	}
	E = 0
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(X+E*20)))
	a0 = bV
ai:
	s = a0 & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aZ < 32769 {
		goto aj
	}
	a1 = 2
	a2 = Z + int32(uint32(s)>>(uint(a1)%32))*20 + s<<(uint(a1)%32)&12
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bW != 0 {
		goto m
	}
	a3 = E + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	aa = a3
ak:
	if aa != aY {
		E = aa
		goto ah
	}
ag:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = bC
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bC
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	bZ = bY & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(bZ)
ac:
	a6 = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	a7 = int32(int64(a6) + int64(int32(20)<<(uint(ab)%32)))
	a8 = g
al:
	t = a8 & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto am
	}
	a9 = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+int32(uint32(t)>>(uint(a9)%32))*20+t<<(uint(a9)%32)&12)))
	ac = b0
an:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b2 != g {
		goto ao
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ba == base.I32_trunc_sat_f64_u(f) {
		j = ad
		goto c
	}
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	b3 = Fn2075(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		j = ad
		goto c
	}
ao:
	a8 = t + 1
	goto al
l:
	bU = Fn1972(m, u)
	a = m.M
	D = bU
	goto k
ad:
	u = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto ae
ap:
	a5 = E + 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(a5)
	aa = a5
	goto ak
m:
	a0 = s + 1
	goto ai
aj:
	a4 = Z + s>>3*20 + s<<1&14
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if bX == 0 {
		goto ap
	}
	goto m
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7+t>>3*20+t<<1&14))))
	ac = b1
	goto an
W:
	if z == 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	be = z * 24
	bf = bd + be
	bg = c + bf
	G = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if 11 < uint32(G) {
		goto aq
	}
	if G == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ag = c + ca + 8
	ah = 0
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cb == g {
		goto as
	}
	bh = ah + 1
	if G != bh {
		ag = ag + 12
		ah = bh
		goto ar
	}
	goto a
n:
	cd = *(*int32)(unsafe.Add(a, uint32(c+bj+be)+8))
	bk = c + cd + H*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == base.I32_trunc_sat_f64_u(f) {
		I = H
		goto d
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	ce = Fn2075(m, b+144, b+128)
	a = m.M
	if ce == 0 {
		goto a
	}
	I = H
	goto d
as:
	H = ah + 1
	bj = bd
	goto n
aq:
	bi = Fn1179(m, bf, G, g)
	a = m.M
	if bi == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[55]))
	H = bi
	bj = cc
	goto n
S:
	bm = -2147483648
	goto T
U:
	bn = 0
	goto V
A:
	bs = c + bq
	bt = k << 3
	*(*float64)(unsafe.Add(a, uint32(bs+bt+k&-8+8))) = bG
	*(*uint8)(unsafe.Add(a, uint32(bs+k+bt&-64))) = uint8(al)
	goto B
o:
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>4)))) = uint8(cv)
	goto b
F:
	if d&8191 != 0 {
		goto b
	}
	goto o
E:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[54]))
	ak = cz + aj*12
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if cA&8 == cy {
		bz = aj
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bz = cB
at:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cD = base.I32_rem_u_s(d-bz<<13, cC)
	if cD == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aV, aW, C, j, aX, aY, aZ, a0, V, W, X, Y, t, k, Z int64
	var a1, a2, a3, aa, a4, a5, D, E, a6, a7, a8, ab, a9, ba, bb, F int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, l, ac, bo, bp int64
	var bq, ad, br, bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, af, bX, bY, bZ, b0, b1, ag, b2, b3, b4 int64
	var b5, b, H, b6, b7, q, ah, b8, ai, aj, b9, ca, cb, h, cc, cd int32
	var ce, ak, cf, al, cg, I, am, J, an, ao, ap, ch, aq, ar, w, K int32
	var as, ci, L, cj, ck, cl, cm, cn, at, au, n, f, x, av, aw, N int32
	var o, ax, r, co, cp, cq, ay, cr, y, cs, ct, az, aA, aB, cu, cv int32
	var cw, aC, p, aD, aE, aF, u, g, cx, cy, cz, aG, s, cA, cB, cC int32
	var aH, cD, cE, cF, aI, z, cG, aJ, A, cH, aK, O, cI, cJ, cK, aL int32
	var P, cL, cM, cN int32
	var cO, Q, cP, R, cQ, aM, i, S, cR, e, aN, B, T, cS, aO, aP float64
	var aQ, cT, d, U, aR, cU, aS, aT, v, aU float64
	c = 0
	b5 = m.G0
	b = b5 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == c {
		goto j
	}
	if C != 7 {
		goto w
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		goto j
	}
w:
	H = base.I32_wrap_i64(C)
	if uint32(H+-1) < 2 {
		goto k
	}
	if H == 195 {
		goto k
	}
	if H != 67 {
		goto x
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn1124(m, b+640, b+544, b+528, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn795(m, l0, b+496, b+480)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(Q))+12))
	n = b8
	f = ah
b:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = f + base.I32_trunc_sat_f64_u(cQ)
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= av {
		goto A
	}
	aU = float64(0)
B:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn578(m, b+816, b+16, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.G0 = b + 832
	return
j:
	Fn1983(m, 42, 5024)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	goto y
a:
	return
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	if aj == 0 {
		b9 = 0
		ca = *(*int32)(unsafe.Add(a, _consts[1]))
		n = b9
		f = ca
		goto b
	}
	cb = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[58])))
	if int32(uint32(cc)>>(uint(q)%32))&1 == cb {
		n = ai
		f = h
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if cd == 0 {
		n = ai
		f = h
		goto b
	}
	ce = 0
	ak = *(*int32)(unsafe.Add(a, _consts[59]))
	if ak != 0 {
		al = ak
		goto C
	}
	Fn1180(m, b+816)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[59]))
	al = cf
C:
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	I = base.I32_trunc_sat_f64_u(Q)
	am = 2147483647
	if uint32(I) < uint32(am) {
		goto D
	}
	J = am
E:
	an = (int32(uint32(J)>>16) ^ J) * 2146121005
	ao = (cg + -1) & (int32(uint32(an)>>15) ^ q ^ an)
	ap = *(*int32)(unsafe.Add(a, uint32(h+al+ao<<2)))
	if ap == 0 {
		n = ce
		f = h
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	aq = ap
	ar = ao
	w = ch
F:
	K = h + w + aq<<4
	t = *(*int64)(unsafe.Add(a, uint32(K+-8)))
	if 18444492273895866367 < uint64(t) {
		goto G
	}
	L = w
	R = base.F64_reinterpret_i64(t)
l:
	if base.I32_trunc_sat_f64_u(R) != I {
		goto m
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if q != cj {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	n = ck
	f = h
	goto b
D:
	J = I
	goto E
H:
	n = cl
	f = h
	goto b
G:
	if t&4398046511104 != 0 {
		as = b + 816
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		ci = *(*int32)(unsafe.Add(a, _consts[57]))
		cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
		L = ci
		R = cP
		goto l
	}
	L = w
	R = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[59]))
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
	at = (cn + -1) & (ar + 1)
	au = *(*int32)(unsafe.Add(a, uint32(h+cm+at<<2)))
	if au != 0 {
		aq = au
		ar = at
		w = L
		goto F
	}
	goto H
I:
	Fn1983(m, 42, 46424)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = base.B2i32(q != 72) | base.B2i32(n != 0)
	N = base.I32_trunc_sat_f64_u(Q)
	aM = base.F64_convert_i32_u(N)
	o = -1
	i = float64(0)
J:
	if o != -1 {
		goto K
	}
	y = b + 768
n:
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn794(m, b+816, b+432)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cR, float64(0)) != 0 {
		goto L
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn695(m, b+816, b+368)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aN = base.F64_add(i, e)
	if base.F64_gt(aN, float64(9.007199254740991e+15)) != 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	az = base.B2i32(a8&4294967295 != 72)
	if (base.F64_gt(aN, float64(4.294967295e+09))^-1|az|aw)&1 == 0 {
		goto N
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[61]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aB != aA)|az|aw)&1 == aA {
		goto O
	}
	if base.F64_gt(e, float64(0)) == 0 {
		v = i
		goto d
	}
	B = float64(0)
	T = i
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = B
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn698(m, b+816, b+128, b+112)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn648(m, b+656, b+96, b+80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn649(m, b+816, b+64, b+48, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
Q:
	aO = float64(1)
	aP = base.F64_add(T, aO)
	aQ = base.F64_add(B, aO)
	if base.F64_lt(aQ, e) != 0 {
		B = aQ
		T = aP
		goto P
	}
	v = aP
d:
	aL = o + 1
	if aL < o {
		goto R
	}
	P = aL
S:
	if P < av {
		o = P
		i = v
		goto J
	}
	aU = v
	goto B
K:
	S = base.F64_convert_i32_s(o)
	if -1 < o {
		r = o
		goto T
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto U
	}
	ax = 0
V:
	r = ax
T:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(co) <= uint32(r) {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cp) <= uint32(r) {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+cq+r<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	y = b + 720
	goto n
U:
	ax = -1
	goto V
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	goto f
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = S
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn647(m, b+720, b+464, b+448)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	y = b + 720
	goto n
W:
	if k&4398046511104 != 0 {
		ay = b + 816
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
L:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	Fn649(m, b+816, b+416, b+400, b+384)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	v = base.F64_add(i, float64(1))
	goto d
M:
	Fn1983(m, 42, 46424)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1983(m, 45, 46472)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aC = base.I32_trunc_sat_f64_u(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aC)
	p = f + aC
	if aB != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aD)) == 0 {
		u = aD
		goto p
	}
X:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	u = base.I32_trunc_sat_f64_s(e)
p:
	if u < 1 {
		aT = i
		goto Y
	}
	g = 0
	d = i
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cx) <= uint32(g) {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cy) <= uint32(g) {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f+cz+g<<3)))
	if bn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	U = base.F64_convert_i32_s(g)
	if -1 < g {
		s = g
		goto aa
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto ab
	}
	aG = 0
ac:
	s = aG
aa:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(U, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cA) <= uint32(s) {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cB) <= uint32(s) {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cC+s<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
i:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
ae:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(A) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto t
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn2059(m, N, A, b+272)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
c:
	aS = base.F64_add(d, float64(1))
	aK = g + 1
	if aK < g {
		goto ag
	}
	O = aK
ah:
	if O < u {
		g = O
		d = aS
		goto Z
	}
	aT = aS
Y:
	v = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(u)), aT)
	goto d
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ai
	}
	aE = 2147483647
aj:
	if base.F64_ne(e, e) != 0 {
		goto ak
	}
	aF = aE
al:
	u = aF
	goto p
ai:
	aE = -2147483648
	goto aj
ak:
	aF = 0
	goto al
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	goto i
g:
	aR = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aR
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn698(m, b+816, b+256, b+240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cU, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn647(m, b+816, b+224, b+208)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn2059(m, N, z, b+144)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	goto c
ab:
	aG = -1
	goto ac
r:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn647(m, b+688, b+352, b+336)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		aH = b + 816
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	aI = 0
ao:
	z = aI
	goto am
an:
	aI = -1
	goto ao
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn650(m, b+816, b+192, b+176, b+160)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	goto c
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ap
	}
	aJ = 0
aq:
	A = aJ
	goto af
ap:
	aJ = -1
	goto aq
t:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	Fn650(m, b+672, b+320, b+304, b+288)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
ag:
	O = 2147483647
	goto ah
R:
	P = 2147483647
	goto S
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, bR, bS, aw, bT, bU, bV, bW, bX, bY, bZ, b0, R, ax, ay, b1 int64
	var b2, b3, g, b4, b5, b6, b7, S, az, b8, b9, T, aA, aB, ca, cb int64
	var cc, h, cd, ce, cf, cg, aC, aD, ch, ci, cj, ck, i, aE, cl, aF int64
	var cm, cn, co, cp, aG, aH, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, aI, cC, cD, aJ, cE, cF, U, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aK int64
	var c2, b, c3, aL, aM, y, c4, c5, aN, c6, aO, V, aP, d, z, W int32
	var aQ, aR, aS, aT, X, j, aU, Y, aV, aW, aX, aY, A, Z, k, aZ int32
	var a0, a1, aa, ab, a2, a3, a4, a5, a6, c7, a7, c8, c9, ac, a8, B int32
	var a9, da, ba, ad, C, db, bb, ae, bc, bd, l, be, bf, n, bg, e int32
	var af, dc, ag, o, bh, bi, bj, bk, D, bl, dd, de, bm, bn, p, ah int32
	var df, bo, dg, bp, bq, dh, br, E, di, ai, aj, F, bs, bt, dj, G int32
	var ak, H, dk, bu, q, bv, bw, dl, bx, by, dm, bz, al, dn, do, bA int32
	var am, bB, bC, r, bD, dp, dq, an, ao, ap, dr, bE, ds, f, s, bF int32
	var bG, I, aq, ar, dt, du, dv, bH, J, dw, bI, dx, as, dy, dz, dA int32
	var K, dB, dC, dD, bJ, L, dE, dF, dG, bK, bL, N, dH, dI, dJ int32
	var dK, dL, t, at, dM, O, dN, au, dO, P, bM, u, dP, v, dQ, c float64
	var bN, bO, bP, bQ, av, dR, Q, dS, w float64
	x = 0
	c2 = m.G0
	b = c2 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c3 != 72 {
		goto B
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	Fn572(m, b+640, b+480)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aw == 0 {
		goto C
	}
	if aw != 7 {
		goto j
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto j
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = base.I32_trunc_sat_f64_u(dL)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aL)
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto k
	}
	y = base.I32_trunc_sat_f64_u(t)
D:
	if 2147483646 < uint32(y) {
		goto l
	}
	if base.F64_ne(t, base.F64_convert_i32_u(y)) != 0 {
		goto l
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn2059(m, aL, y, b)
	a = m.M
b:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 704
	return
E:
	Fn1983(m, 42, 6160)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1983(m, 42, 6112)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bg = base.I32_trunc_sat_f64_u(bM)
	if bg == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	u = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bM
	cl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	Fn712(m, b+688, b+416)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	af = e + bg
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dc * 20
	o = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bh = ag + o
	if base.I32_wrap_i64(i) != 5 {
		goto G
	}
	if ag < 1 {
		goto c
	}
	bi = base.I32_trunc_sat_f64_u(u)
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto H
	}
	bk = bj
I:
	D = o
J:
	bl = e + D
	dd = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if dd != bk {
		goto K
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bl+18))))
	if de&255 == 5 {
		f = D
		goto d
	}
K:
	bm = D + 20
	if bm < bh {
		D = bm
		goto J
	}
c:
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dQ)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_s(c)
L:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = aq + s
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dt) <= uint32(I) {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(du) <= uint32(I) {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cs = *(*int64)(unsafe.Add(a, uint32(aq+dv+I<<3)))
	if cs == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	J = base.I32_trunc_sat_f64_u(c)
M:
	if 2147483646 < uint32(J) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(J)) != 0 {
		goto o
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	Fn2059(m, s, J, b+176)
	a = m.M
	goto b
e:
	be = (int32(uint32(l)>>15) ^ l) * -2048144777
	bf = (int32(uint32(be)>>13) ^ be) * -1028477379
	n = int32(uint32(bf)>>16) ^ bf
	goto f
N:
	ac = d + W
	if W < 4 {
		ad = 374761393
		C = d
		goto O
	}
	a8 = 374761393
	B = d
P:
	a9 = B + 4
	da = *(*int32)(unsafe.Add(a, uint32(z+4+B)))
	ba = base.I32_rotl(da*-1028477379+a8, int32(17)) * 668265263
	if B+8 <= ac {
		a8 = ba
		B = a9
		goto P
	}
	ad = ba
	C = a9
O:
	if ac == C {
		ae = ad
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(z+C)+4))
	bb = -1
	ae = base.I32_rotl(db&int32(int64(bb<<(uint((ac-C)<<3)%32))^int64(bb))*-1028477379+ad, int32(17)) * 668265263
Q:
	bc = (int32(uint32(ae)>>15) ^ ae) * -2048144777
	bd = (int32(uint32(bc)>>13) ^ bc) * -1028477379
	n = int32(uint32(bd)>>16) ^ bd
	goto f
B:
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		h = T
		P = au
		goto p
	}
	if base.I32_trunc_sat_f64_u(au) == 0 {
		h = T
		P = au
		goto p
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	aB = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	Fn651(m, b+672, b+576, b+560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+672))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = cc
	P = dO
p:
	a7 = base.I32_wrap_i64(h)
	if a7 != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = P
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ck
	Fn715(m, b+688, b+528, b+512, b+496, 14)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
j:
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(R) != 7 {
		g = R
		O = at
		goto r
	}
	if base.I32_trunc_sat_f64_u(at) == 0 {
		g = R
		O = at
		goto r
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	ay = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	Fn651(m, b+672, b+464, b+448)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	g = b3
	O = dM
r:
	aN = base.I32_wrap_i64(g)
	if aN != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = O
s:
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	aO = base.I32_wrap_i64(S)
	if aO == 5 {
		n = 0
		goto f
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = base.I32_trunc_sat_f64_u(dN)
	aP = 2147483647
	if uint32(V) < uint32(aP) {
		goto T
	}
	d = aP
U:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(z+V)))
	if aO != 67 {
		goto N
	}
	aQ = 1
	aR = W << (uint(aQ) % 32)
	if aQ <= aR {
		goto V
	}
	l = 374761393
	goto e
k:
	if base.F64_gt(t, float64(0)) != 0 {
		goto W
	}
	aM = 0
X:
	y = aM
	goto D
W:
	aM = -1
	goto X
l:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	Fn650(m, b+608, b+48, b+32, b+16)
	a = m.M
	c4 = m.ExcPending
	if c4 == 0 {
		goto b
	}
a:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = O
	if aN&-129 == 67 {
		b4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
		b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = b5
		goto s
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	Fn566(m, b+672, b+432)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto s
T:
	d = V
	goto U
V:
	aS = aR + d
	aT = 0
	X = aT
	j = d + 2
	aU = aT
	Y = 374761393
Y:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z+j+2))))
	aW = int32(int64(aV&255<<(uint(X)%32)) | int64(aU))
	aX = X + 8
	if aX != 32 {
		A = aX
		Z = aW
		k = Y
		goto Z
	}
	aY = 0
	A = aY
	Z = aY
	k = base.I32_rotl(aW*-1028477379+Y, int32(17)) * 668265263
Z:
	aZ = int32(uint32(aV) >> 8)
	if aZ == 0 {
		aa = A
		ab = Z
		goto aa
	}
	a0 = int32(int64(aZ<<(uint(A)%32)) | int64(Z))
	a1 = A + 8
	if a1 == 32 {
		goto ab
	}
	aa = a1
	ab = a0
aa:
	if aS <= j {
		goto ac
	}
	a4 = aa
	a5 = ab
	a6 = k
ad:
	X = a4
	j = j + 2
	aU = a5
	Y = a6
	goto Y
ac:
	if aa == 0 {
		l = k
		goto e
	}
	l = base.I32_rotl(ab*-1028477379+k, int32(17)) * 668265263
	goto e
ab:
	a2 = base.I32_rotl(a0*-1028477379+k, int32(17)) * 668265263
	a3 = 0
	if j < aS {
		a4 = a3
		a5 = a3
		a6 = a2
		goto ad
	}
	l = a2
	goto e
R:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = P
	if a7&-129 == 67 {
		cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ce
		goto q
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cg
	Fn566(m, b+672, b+544)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto q
ae:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+16)))
	if dF&2 == 0 {
		goto E
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	Fn659(m, b+688, b+320, b+304)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = base.I32_trunc_sat_f64_u(dS)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bK)
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto t
	}
	N = base.I32_trunc_sat_f64_u(w)
af:
	if 2147483646 < uint32(N) {
		goto u
	}
	if base.F64_ne(w, base.F64_convert_i32_u(N)) != 0 {
		goto u
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	Fn2059(m, bK, N, b+240)
	a = m.M
	goto b
d:
	if f != 0 {
		goto ae
	}
	goto c
G:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if bn&8 != 0 {
		goto ag
	}
	if ag < 1 {
		goto c
	}
	p = o
ah:
	ah = e + p
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if df != n {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if bo == base.I32_trunc_sat_f64_u(u) {
		f = p
		goto d
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ah+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bo)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	dg = Fn2075(m, b+352, b+336)
	a = m.M
	if dg != 0 {
		f = p
		goto d
	}
ai:
	bp = p + 20
	if bp < bh {
		p = bp
		goto ah
	}
	goto c
H:
	bk = bi
	goto I
ag:
	if bn&32 == 0 {
		goto aj
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	bq = b + 688
	dh = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = *(*float64)(unsafe.Add(a, uint32(b+400)))
	E = br + base.I32_trunc_sat_f64_u(dP)
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = br + di
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	F = aj & 31
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	bt = int32(1) << (uint(aj) % 32)
	if bt < 16 {
		G = dh
		goto v
	}
	if 15 < uint32(F) {
		goto ak
	}
	v = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
al:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto w
	}
	G = base.I32_trunc_sat_f64_s(v)
v:
	ak = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if G == 0 {
		goto am
	}
	base.MemoryFill(m, ak, int32(0), G)
am:
	if bs < 1 {
		goto an
	}
	H = 0
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(ai+H*20)))
	bu = dk
ap:
	q = bu & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if bt < 32769 {
		goto aq
	}
	bv = 2
	bw = ak + int32(uint32(q)>>(uint(bv)%32))*20 + q<<(uint(bv)%32)&12
	dl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dl != 0 {
		goto x
	}
	bx = H + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	al = bx
ar:
	if al != bs {
		H = al
		goto ao
	}
an:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(bq))) = aG
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = aG
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	do = dn & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(do)
aj:
	bA = e + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	bB = int32(int64(bA) + int64(int32(20)<<(uint(am)%32)))
	bC = n
as:
	r = bC & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if int32(1)<<(uint(am)%32) < 32769 {
		goto at
	}
	bD = 2
	dp = *(*int32)(unsafe.Add(a, uint32(bB+int32(uint32(r)>>(uint(bD)%32))*20+r<<(uint(bD)%32)&12)))
	an = dp
au:
	if an == 0 {
		goto c
	}
	ao = o + -20 + an*20
	ap = e + ao
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dr != n {
		goto av
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bE == base.I32_trunc_sat_f64_u(u) {
		f = ao
		goto d
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	cq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	ds = Fn2075(m, b+384, b+368)
	a = m.M
	if ds != 0 {
		f = ao
		goto d
	}
av:
	bC = r + 1
	goto as
w:
	dj = Fn1972(m, v)
	a = m.M
	G = dj
	goto v
ak:
	v = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto al
aw:
	bz = H + 1
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(bz)
	al = bz
	goto ar
x:
	bu = q + 1
	goto ap
aq:
	by = ak + q>>3*20 + q<<1&14
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if dm == 0 {
		goto aw
	}
	goto x
at:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bB+r>>3*20+r<<1&14))))
	an = dq
	goto au
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ax
	}
	bF = 2147483647
ay:
	if base.F64_ne(c, c) != 0 {
		goto az
	}
	bG = bF
aA:
	I = bG
	goto L
ax:
	bF = -2147483648
	goto ay
az:
	bG = 0
	goto aA
g:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cB
	aI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aI
	bI = base.I32_wrap_i64(aI)
	if bI == 7 {
		goto y
	}
	if bI != 33 {
		goto aB
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	Fn782(m, b+688, b+160)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aJ+-1) {
		goto aC
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bO = float64(0)
	Q = base.F64_convert_i32_u(base.F64_gt(bN, bO) | base.F64_lt(bN, bO) ^ 1)
h:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto F
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	L = base.I32_trunc_sat_f64_u(c)
aE:
	if 2147483646 < uint32(L) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(L)) != 0 {
		goto A
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn2059(m, s, L, b+64)
	a = m.M
	goto b
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aF
	}
	bH = 0
aG:
	J = bH
	goto M
aF:
	bH = -1
	goto aG
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn650(m, b+608, b+224, b+208, b+192)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
y:
	dR = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(dR))+4)))
	Q = base.F64_convert_i32_u(dD & 1)
	goto h
aB:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	Fn653(m, b+672, b+128)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dC != 7 {
		goto aD
	}
	goto y
aC:
	if base.B2i32(aJ == 0) != 0 {
		Q = base.F64_convert_i32_u(int32(1))
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	as = b + 144
	U = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if U != 1 {
		goto aH
	}
	bP = *(*float64)(unsafe.Add(a, uint32(as)))
	bQ = float64(0)
	K = base.F64_gt(bP, bQ) | base.F64_lt(bP, bQ)
i:
	Q = base.F64_convert_i32_u(base.B2i32(K == 0))
	goto h
aH:
	av = *(*float64)(unsafe.Add(a, uint32(as)))
	if U&-129 == 67 {
		dy = 0
		dz = *(*int32)(unsafe.Add(a, _consts[1]))
		dA = *(*int32)(unsafe.Add(a, uint32(dz+base.I32_trunc_sat_f64_u(av))))
		K = base.B2i32(dA != dy)
		goto i
	}
	if U == 4 {
		K = base.F64_ne(av, float64(0))
		goto i
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto i
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aI
	}
	bJ = 0
aJ:
	L = bJ
	goto aE
aI:
	bJ = -1
	goto aJ
A:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	Fn650(m, b+608, b+112, b+96, b+80)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
t:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aK
	}
	bL = 0
aL:
	N = bL
	goto af
aK:
	bL = -1
	goto aL
u:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	Fn650(m, b+608, b+288, b+272, b+256)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, af, ag, bX, bY, ah, bZ, b0, b1, b2, b3, b4, ai, i, aj, ak int64
	var al, b5, H, b6, b7, am, an, b8, b9, ca, u, cb, I, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, ao, ap, cl, cm, aq, ar, cn, co, cp, cq int64
	var as, at, cr, cs, au, av, ct, cu, aw, cv, ax, ay, cw, cx, az, cy int64
	var cz, cA, cB, cC, aA, aB, cD, cE, aC, aD, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, aE, cN, aF, aG, aH, cO, aI, aJ, aK, cP, aL, aM, cQ, cR int64
	var cS, b, aN, aO, J, v, cT, cU, cV, cW, d, cX, w, aP, aQ, cY int32
	var aR, cZ, aS, aT, c0, aU, c, g, c1, aV, c2, aW, aX, c3, c4, c5 int32
	var aY, c6, aZ, a0, c7, c8, c9, da, a1, db, a2, a3, dc, dd, n, K int32
	var de, e, a4, df, a5, L, dg, dh, di, dj, dk, dl, dm, dn, a6, do int32
	var a7, dp, a8, dq, a9, ba, dr, ds, dt, du, dv, x, bb, bc, N, y int32
	var dw, dx, dy, z, h, dz, bd, be, bf, bg, dA, dB, dC, dD, dE, dF int32
	var dG, dH, bh, bi, O, A, dI, dJ, dK, B, j, dL, bj, bk, bl, bm int32
	var dM, dN, dO, bn, P, bo, C, bp, dP, bq, br, Q, R, dQ, bs, S int32
	var bt, bu, bv, T, o, U, p, bw, bx, q, V, dR, by, dS, bz, W int32
	var X, D, bA, bB, bC, E, Y, F, dT, bD, r, bE, bF, dU, bG, bH int32
	var dV, bI, Z, dW, dX, bJ, aa, bK, bL, s, bM, dY, dZ, ab, ac, ad int32
	var d0, bN, d1, t, bO, d2, d3, d4, d5 int32
	var d6, bP, d7, bQ, d8, d9, ea, eb, ec, bR, ed, ee, ef, eg, l, ae float64
	var bS, bT, G, bU, bV, bW, k float64
	_ = du
	f = 0
	cS = m.G0
	b = cS - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[3]))))
	J = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(cT) <= uint32(v) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = v + aO
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	cV = 37
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(v)>>4)))) = uint8(cV)
	d = v
p:
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cX+d))) = 0
	w = d + 32
	aP = 0
q:
	aQ = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cY + w
	*(*uint8)(unsafe.Add(a, uint32(aR+-16))) = uint8(aQ)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(aR+-24))) = af
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = cZ + w
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(aS+-8))) = af
	aT = aP + 2
	if 4 != aT {
		w = w + 32
		aP = aT
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c0+d)+4)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == 6 {
		goto r
	}
	if aU != 33 {
		goto s
	}
r:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + d
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = d6
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto e
	}
	c1 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	if aV == c1 {
		goto e
	}
	if uint32(d) < uint32(aV) {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = int32(uint32(d) >> 5)
	aX = c2 + aW&134217472 + aW&224
	bX = *(*int64)(unsafe.Add(a, uint32(aX)))
	bY = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bY^-1) == 0 {
		goto e
	}
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[9]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>9)))) = uint8(c4)
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ah)
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bP
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto f
	}
	c5 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	if aY == c5 {
		goto f
	}
	if uint32(d) < uint32(aY) {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = int32(uint32(d) >> 5)
	a0 = c6 + aZ&134217472 + aZ&224
	bZ = *(*int64)(unsafe.Add(a, uint32(a0)))
	b0 = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b0^-1) == 0 {
		goto f
	}
u:
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(d)>>9)))) = uint8(c8)
f:
	c9 = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(c9)
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bQ
	da = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a1 == da {
		goto h
	}
	if uint32(d) < uint32(a1) {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = int32(uint32(d) >> 5)
	a3 = db + a2&134217472 + a2&224
	b1 = *(*int64)(unsafe.Add(a, uint32(a3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b2^-1) == 0 {
		goto h
	}
v:
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(d)>>9)))) = uint8(dd)
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	n = b + 752
	K = b + 480
	de = m.G0
	e = de - 48
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a4 == 6 {
		goto w
	}
	if a4 != 33 {
		goto x
	}
	df = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*float64)(unsafe.Add(a, uint32(K)))
	L = a5 + base.I32_trunc_sat_f64_u(d8)
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if dg == df {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if dh != 0 {
		goto z
	}
y:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
c:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	Fn1031(m, n, e)
	a = m.M
i:
	m.G0 = e + 48
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[63]))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a6 = Fn1963(m, dm, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = a6 + do
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(a7))) = dn + base.F64_eq(ea, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a6)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	H = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(H)
	eb = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eb
	dp = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a8 == dp {
		goto j
	}
	if uint32(d) < uint32(a8) {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = int32(uint32(d) >> 5)
	ba = dq + a9&134217472 + a9&224
	b6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	b7 = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b7^-1) == 0 {
		goto j
	}
A:
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(d)>>9)))) = uint8(ds)
j:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	Fn662(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4674852961443119104
	du = base.B2i32(u&4294967167 == 67)
	if u&4294967167 == 67 {
		goto B
	}
	bR = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bR
	if u&4294967167 == 67 {
		goto D
	}
	I = 195
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	if I&4294967167 == 67 {
		goto F
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	Fn566(m, b+752, b+432)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
F:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	Fn887(m, b+752, b+416, b+400)
	a = m.M
	ed = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bb = 7
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	N = x * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(dw) <= uint32(y) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = y + bc
	dx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(y)>>4)))) = uint8(bb)
	z = y
H:
	h = c + z
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dz)
	bd = z + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto I
	}
	bf = be
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bf
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ed
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(z)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if bg != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = 4505180175335426
	ao = 4697255923175915520
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn994(m, b+752, b+384, 1048784, b+368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
L:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn663(m, b+752, b+352, b+336, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn664(m, b+656, b+304, b+288)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dD != 0 {
		goto M
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(ee) == 0 {
		goto k
	}
M:
	au = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn662(m, b+752, b+272, b+256, 344506837)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	if base.I32_wrap_i64(aw) != 1 {
		goto k
	}
	ax = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn662(m, b+752, b+240, b+224, 344506837)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	if base.I32_wrap_i64(az) != 1 {
		goto N
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = ef
O:
	ae = float64(0)
	if base.F64_gt(l, ae)|base.F64_lt(l, ae) != 1 {
		G = ae
		goto g
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto P
	}
	G = l
g:
	dH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))))
	bU = base.F64_sub(G, base.F64_convert_i32_u(dH))
	if base.F64_lt(bU, float64(0)) == 0 {
		bV = bU
		goto Q
	}
k:
	bV = float64(0)
Q:
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
	bh = 7
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	O = x * 12
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	dI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(dI) <= uint32(A) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = A + bi
	dJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(A)>>4)))) = uint8(bh)
	B = A
S:
	j = c + B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976841730
	dL = 513
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dL)
	bj = B + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto T
	}
	bl = bk
U:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(B)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	if bm != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = 4505317614288898
	aA = 4697256060614868992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	Fn994(m, b+752, b+192, 1048856, b+176)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
W:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	aD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	Fn663(m, b+752, b+160, b+144, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	Fn653(m, b+640, b+112)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	bn = 328
	P = *(*int32)(unsafe.Add(a, uint32(c)+328))
	bo = P + bn
	if P < 4 {
		Q = bn
		R = 374761393
		goto X
	}
	C = 332
	bp = 374761393
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bq = base.I32_rotl(dP*-1028477379+bp, int32(17)) * 668265263
	br = C + 4
	if br <= bo {
		C = br
		bp = bq
		goto Y
	}
	Q = C + 0
	R = bq
X:
	if Q == bo {
		S = R
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+Q)+4))
	bs = -1
	S = base.I32_rotl(dQ&int32(int64(bs<<(uint(P<<3)%32))^int64(bs))*-1028477379+R, int32(17)) * 668265263
Z:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bt = base.I32_trunc_sat_f64_u(bW)
	if bt == 0 {
		goto b
	}
	bu = (int32(uint32(S)>>15) ^ S) * -2048144777
	bv = (int32(uint32(bu)>>13) ^ bu) * -1028477379
	T = int32(uint32(bv)>>16) ^ bv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	Fn712(m, b+752, b+96)
	a = m.M
	o = c + bt
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bw&8 != 0 {
		goto aa
	}
	bx = U * 20
	if bx < 1 {
		goto b
	}
	q = p
ab:
	V = c + q
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if dR != T {
		goto ac
	}
	by = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if by == 328 {
		t = q
		goto d
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(by)
	aG = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	dS = Fn2075(m, b+48, b+32)
	a = m.M
	if dS != 0 {
		t = q
		goto d
	}
ac:
	bz = q + 20
	if bz < bx+p {
		q = bz
		goto ab
	}
b:
	m.G0 = b + 768
	return
o:
	cW = Fn1985(m, aO, 37)
	a = m.M
	d = cW
	goto p
s:
	Fn1983(m, 42, 33408)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	d9 = *(*float64)(unsafe.Add(a, uint32(K)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+base.I32_trunc_sat_f64_u(d9))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[74]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(dl)>>4) & 1)
	goto i
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
z:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(a5+di)))
	if i == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn1964(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
B:
	bR = ec
	goto C
D:
	I = u
	goto E
G:
	dy = Fn1985(m, bc, bb)
	a = m.M
	z = dy
	goto H
I:
	bf = bd
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bg)
	goto L
N:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn740(m, b+752, b+208)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = eg
	goto O
P:
	bS = float64(0)
	bT = base.F64_trunc(l)
	if base.F64_eq(bT, bS) != 0 {
		G = bS
		goto g
	}
	G = bT
	goto g
R:
	dK = Fn1985(m, bi, bh)
	a = m.M
	B = dK
	goto S
T:
	bl = bj
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bm)
	goto W
d:
	if t == 0 {
		goto b
	}
	bO = c + t
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	d3 = d2 | 2
	*(*uint8)(unsafe.Add(a, uint32(bO)+16)) = uint8(d3)
	aL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	Fn659(m, b+752, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
aa:
	if bw&32 == 0 {
		goto ad
	}
	W = c + p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	D = X & 31
	bA = int32(1) << (uint(X) % 32)
	if bA < 16 {
		E = 0
		goto l
	}
	if 15 < uint32(D) {
		goto ae
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
af:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(k)
l:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if E == 0 {
		goto ag
	}
	base.MemoryFill(m, Y, int32(0), E)
ag:
	if U < 1 {
		goto ah
	}
	F = 0
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(W+F*20)))
	bD = dT
aj:
	r = bD & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if bA < 32769 {
		goto ak
	}
	bE = 2
	bF = Y + int32(uint32(r)>>(uint(bE)%32))*20 + r<<(uint(bE)%32)&12
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dU != 0 {
		goto n
	}
	bG = F + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	Z = bG
al:
	if Z != U {
		F = Z
		goto ai
	}
ah:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dX = dW & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dX)
ad:
	bJ = c + p
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+19)))
	bK = int32(int64(bJ) + int64(int32(20)<<(uint(aa)%32)))
	bL = T
am:
	s = bL & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto an
	}
	bM = 2
	dY = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(s)>>(uint(bM)%32))*20+s<<(uint(bM)%32)&12)))
	ab = dY
ao:
	if ab == 0 {
		goto b
	}
	ac = p + -20 + ab*20
	ad = c + ac
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d0 != T {
		goto ap
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bN == 328 {
		t = ac
		goto d
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bN)
	aJ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	d1 = Fn2075(m, b+80, b+64)
	a = m.M
	if d1 != 0 {
		t = ac
		goto d
	}
ap:
	bL = s + 1
	goto am
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aq
	}
	bB = 2147483647
ar:
	if base.F64_ne(k, k) != 0 {
		goto as
	}
	bC = bB
at:
	E = bC
	goto l
ae:
	k = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto af
aq:
	bB = -2147483648
	goto ar
as:
	bC = 0
	goto at
au:
	bI = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(bI)
	Z = bI
	goto al
n:
	bD = r + 1
	goto aj
ak:
	bH = Y + r>>3*20 + r<<1&14
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if dV == 0 {
		goto au
	}
	goto n
an:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+s>>3*20+s<<1&14))))
	ab = dZ
	goto ao
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, u, aO, aP, cn, co, v, cp, cq, cr, cs, h, ct, ad, cu, G int64
	var cv, cw, cx, cy, cz, cA, cB, cC, aQ, cD, cE, aR, cF, cG, aS, cH int64
	var cI, aT, cJ, cK, cL, cM, cN, cO, aU, cP, aV, cQ, H, ae, j, cR int64
	var cS, cT, cU, aW, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, f int64
	var db, b, dc, aX, dd, n, af, aY, o, I, ag, aZ, a0, a1, a2, ah int32
	var a3, ai, w, a4, a5, a6, a7, J, aj, x, a8, a9, ba, ak, al, bb int32
	var bc, bd, be, bf, am, K, bg, bh, de, bi, L, an, df, bj, ao, bk int32
	var bl, y, bm, bn, k, p, bo, bp, c, dg, ap, aq, dh, di, bq, e int32
	var z, ar, as, q, br, N, bs, dj, dk, bt, bu, A, at, dl, bv, dm int32
	var bw, au, av, O, bx, by, bz, P, aw, Q, dn, bA, B, bB, bC, do int32
	var bD, bE, dp, bF, ax, dq, dr, bG, ay, bH, bI, C, bJ, ds, dt, az int32
	var aA, aB, du, bK, dv, r, dw, bL, dx, dy, dz, R, aC, dA, dB, bM int32
	var bN, bO, bP, bQ, S, dC, aD, aE, dD, bR, bS, dE, T, bT, dF, bU int32
	var bV, dG, bW, bX, aF, aG, dH, D, bY, bZ, b0, b1, dI, dJ, dK, dL int32
	var dM, dN, b2, b3, b4, dO, dP, b5, b6, dQ, dR, b7, b8, s, b9, aH int32
	var dS, dT, dU, ca, dV, cb, U, cc, cd, ce, cf, dW, cg, V, dX, W int32
	var X, ch, E, ci, cj, F, aI, dY, aJ, aK, dZ, ck, cl, d0, d1, d2 int32
	var d3, d4 int32
	var Y, d5, Z, d, d6, aL, d7, l, t, d8, d9, aa, aM, ea, cm, eb float64
	var ab, ec, ac, i, ed, g float64
	_ = dg
	aN = 0
	db = m.G0
	b = db - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		Z = Y
		v = u
		goto l
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		Z = Y
		v = u
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	aO = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	cn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	Fn651(m, b+416, b+384, b+368)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	co = *(*int64)(unsafe.Add(a, uint32(b)+424))
	Z = d5
	v = co
l:
	aX = base.I32_wrap_i64(v)
	if aX != 5 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Z
m:
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h
	ct = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ct
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_wrap_i64(h)
	if n == 5 {
		k = 0
		goto n
	}
	af = base.I32_trunc_sat_f64_u(d)
	aY = 2147483647
	if uint32(af) < uint32(aY) {
		goto E
	}
	o = aY
F:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(I+af)))
	if n != 67 {
		goto G
	}
	aZ = 1
	a0 = ag << (uint(aZ) % 32)
	if aZ <= a0 {
		goto H
	}
	y = 374761393
h:
	bm = (int32(uint32(y)>>15) ^ y) * -2048144777
	bn = (int32(uint32(bm)>>13) ^ bm) * -1028477379
	k = int32(uint32(bn)>>16) ^ bn
n:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	if ad == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_u(d)
	bo = 2147483647
	if uint32(p) < uint32(bo) {
		goto I
	}
	bp = bo
J:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	dg = base.B2i32(n != 5)
	aL = d6
	G = ad
K:
	ap = base.I32_trunc_sat_f64_u(aL)
	if G != 7 {
		goto L
	}
	if ap == 0 {
		goto d
	}
L:
	aq = base.I32_wrap_i64(G)
	if aq != 33 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	Fn652(m, l0, b+176, b+160, b+144)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
i:
	m.G0 = b + 464
	return
b:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Z
	if aX&-129 == 67 {
		cp = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
		goto m
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cs
	Fn566(m, b+432, b+352)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	goto m
E:
	o = af
	goto F
G:
	am = ag + o
	if ag < 4 {
		L = o
		an = 374761393
		goto N
	}
	K = o
	bg = 374761393
O:
	bh = K + 4
	de = *(*int32)(unsafe.Add(a, uint32(I+4+K)))
	bi = base.I32_rotl(de*-1028477379+bg, int32(17)) * 668265263
	if K+8 <= am {
		K = bh
		bg = bi
		goto O
	}
	L = bh
	an = bi
N:
	if am == L {
		ao = an
		goto P
	}
	df = *(*int32)(unsafe.Add(a, uint32(I+L)+4))
	bj = -1
	ao = base.I32_rotl(df&int32(int64(bj<<(uint((am-L)<<3)%32))^int64(bj))*-1028477379+an, int32(17)) * 668265263
P:
	bk = (int32(uint32(ao)>>15) ^ ao) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	k = int32(uint32(bl)>>16) ^ bl
	goto n
H:
	a1 = a0 + o
	a2 = 0
	ah = a2
	a3 = a2
	ai = 374761393
	w = o + 2
Q:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(I+w+2))))
	a5 = int32(int64(a4&255<<(uint(ah)%32)) | int64(a3))
	a6 = ah + 8
	if a6 != 32 {
		J = a6
		aj = a5
		x = ai
		goto R
	}
	a7 = 0
	J = a7
	aj = a7
	x = base.I32_rotl(a5*-1028477379+ai, int32(17)) * 668265263
R:
	a8 = int32(uint32(a4) >> 8)
	if a8 == 0 {
		ak = J
		al = aj
		goto S
	}
	a9 = int32(int64(a8<<(uint(J)%32)) | int64(aj))
	ba = J + 8
	if ba == 32 {
		goto T
	}
	ak = ba
	al = a9
S:
	if a1 <= w {
		goto U
	}
	bd = ak
	be = al
	bf = x
V:
	ah = bd
	a3 = be
	ai = bf
	w = w + 2
	goto Q
U:
	if ak == 0 {
		y = x
		goto h
	}
	y = base.I32_rotl(al*-1028477379+x, int32(17)) * 668265263
	goto h
T:
	bb = base.I32_rotl(a9*-1028477379+x, int32(17)) * 668265263
	bc = 0
	if w < a1 {
		bd = bc
		be = bc
		bf = bb
		goto V
	}
	y = bb
	goto h
d:
	if n != 1 {
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch b7 + -67 {
	case 0:
		goto o
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto X
	case 5:
		goto Y
	case 14:
		goto Z
	default:
	}
	if b7 == 195 {
		goto o
	}
X:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn647(m, b+448, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
f:
	da = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = ed
	f = da
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto i
I:
	bp = p
	goto J
M:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	Fn653(m, b+448, b+336)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bq = base.I32_trunc_sat_f64_u(d7)
	if bq == 0 {
		goto a
	}
	e = c + bq
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if z != 0 {
		goto aa
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = ar * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = as + q
	if n != 5 {
		goto ab
	}
	if as < 1 {
		goto a
	}
	N = q
ac:
	bs = c + N
	dj = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if dj != bp {
		goto ad
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs+18))))
	if dk&255 == 5 {
		r = N
		goto e
	}
ad:
	bt = N + 20
	if bt < br {
		N = bt
		goto ac
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	if aq == 7 {
		b5 = ap
		goto ae
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	Fn653(m, b+448, b+192)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	cP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	if base.I32_wrap_i64(aU) != 7 {
		goto p
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	b5 = base.I32_trunc_sat_f64_u(d8)
ae:
	b6 = c + b5
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(b6)+5)))
	if aV == 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aa = base.F64_convert_i32_s(dQ)
	H = aV
af:
	if base.I32_trunc_sat_f64_u(aa) == ap {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	if H != 0 {
		aL = aa
		G = H
		goto K
	}
	goto d
q:
	bZ = bY & 65535
	if bZ != 0 {
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = D * 20
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c+b0+b1+16))))
	if dI&1 == 0 {
		goto d
	}
	b2 = b0
	b3 = b1 + 8
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	b4 = *(*int32)(unsafe.Add(a, uint32(c+b3+b2)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(b4)
	if b4 != 0 {
		goto ai
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto i
j:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	D = aG + -1
	bY = dH
	goto q
r:
	if aF == 0 {
		goto a
	}
	aG = aF
	goto j
s:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aj
	}
	bW = 2147483647
ak:
	if base.F64_ne(t, t) != 0 {
		goto al
	}
	bX = bW
am:
	aF = bX
	goto r
aa:
	if n != 5 {
		goto an
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bL == 0 {
		goto a
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[55]))
	dz = *(*int32)(unsafe.Add(a, uint32(c+dy+z*24)+8))
	R = c + 17 + dz
	aC = dx
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(R+-5)))
	if dA != p {
		goto ap
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dB&255 == 5 {
		D = aC
		bY = z
		goto q
	}
ap:
	bM = aC + 1
	if bL != bM {
		R = R + 12
		aC = bM
		goto ao
	}
	goto a
e:
	if r == 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = base.F64_add(base.F64_div(base.F64_convert_i32_s(r-dw), float64(20)), float64(1))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aF = base.I32_trunc_sat_f64_s(t)
	goto r
ab:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bu&8 != 0 {
		goto aq
	}
	if as < 1 {
		goto a
	}
	A = q
ar:
	at = c + A
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if dl != k {
		goto as
	}
	bv = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bv == p {
		r = A
		goto e
	}
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(at+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(bv)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	cD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	dm = Fn2075(m, b+256, b+240)
	a = m.M
	if dm != 0 {
		r = A
		goto e
	}
as:
	bw = A + 20
	if bw < br {
		A = bw
		goto ar
	}
	goto a
aq:
	if bu&32 == 0 {
		goto at
	}
	au = c + q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	O = av & 31
	bx = int32(1) << (uint(av) % 32)
	if bx < 16 {
		P = 0
		goto t
	}
	if 15 < uint32(O) {
		goto au
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(O) % 32))
av:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto u
	}
	P = base.I32_trunc_sat_f64_s(l)
t:
	aw = int32(int64(au) + int64(int32(20)<<(uint(av)%32)))
	if P == 0 {
		goto aw
	}
	base.MemoryFill(m, aw, int32(0), P)
aw:
	if ar < 1 {
		goto ax
	}
	Q = 0
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(au+Q*20)))
	bA = dn
az:
	B = bA & int32(int64(int32(2)<<(uint(O)%32))+int64(int32(-1)))
	if bx < 32769 {
		goto aA
	}
	bB = 2
	bC = aw + int32(uint32(B)>>(uint(bB)%32))*20 + B<<(uint(bB)%32)&12
	do = *(*int32)(unsafe.Add(a, uint32(bC)))
	if do != 0 {
		goto v
	}
	bD = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	ax = bD
aB:
	if ax != ar {
		Q = ax
		goto ay
	}
ax:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	dr = dq & 223
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dr)
at:
	bG = c + q
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	bH = int32(int64(bG) + int64(int32(20)<<(uint(ay)%32)))
	bI = k
aC:
	C = bI & int32(int64(int32(2)<<(uint(ay)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ay)%32) < 32769 {
		goto aD
	}
	bJ = 2
	ds = *(*int32)(unsafe.Add(a, uint32(bH+int32(uint32(C)>>(uint(bJ)%32))*20+C<<(uint(bJ)%32)&12)))
	az = ds
aE:
	if az == 0 {
		goto a
	}
	aA = q + -20 + az*20
	aB = c + aA
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if du != k {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bK == p {
		r = aA
		goto e
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	cF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cG
	dv = Fn2075(m, b+288, b+272)
	a = m.M
	if dv != 0 {
		r = aA
		goto e
	}
aF:
	bI = C + 1
	goto aC
u:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aG
	}
	by = 2147483647
aH:
	if base.F64_ne(l, l) != 0 {
		goto aI
	}
	bz = by
aJ:
	P = bz
	goto t
au:
	l = base.F64_convert_i32_s(int32(10) << (uint(O) % 32))
	goto av
aG:
	by = -2147483648
	goto aH
aI:
	bz = 0
	goto aJ
aK:
	bF = Q + 1
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(bF)
	ax = bF
	goto aB
v:
	bA = B + 1
	goto az
aA:
	bE = aw + B>>3*20 + B<<1&14
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if dp == 0 {
		goto aK
	}
	goto v
aD:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bH+C>>3*20+C<<1&14))))
	az = dt
	goto aE
an:
	if z == 1 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[55]))
	bO = z * 24
	bP = bN + bO
	bQ = c + bP
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+6)))
	if 11 < uint32(S) {
		goto aL
	}
	if S == 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aD = c + dC + 8
	aE = 0
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dD == k {
		goto aN
	}
	bR = aE + 1
	if S != bR {
		aD = aD + 12
		aE = bR
		goto aM
	}
	goto a
w:
	dF = *(*int32)(unsafe.Add(a, uint32(c+bT+bO)+8))
	bU = c + dF + T*12
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == p {
		aG = T
		goto j
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(bU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	cH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	dG = Fn2075(m, b+320, b+304)
	a = m.M
	if dG == 0 {
		goto a
	}
	aG = T
	goto j
aN:
	T = aE + 1
	bT = bN
	goto w
aL:
	bS = Fn1179(m, bP, S, k)
	a = m.M
	if bS == 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[55]))
	T = bS
	bT = dE
	goto w
aj:
	bW = -2147483648
	goto ak
al:
	bX = 0
	goto am
ag:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[55]))
	dL = *(*int32)(unsafe.Add(a, uint32(c+dK+bZ*24)+8))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c+dL+D*12+16))))
	if dM&1 == dJ {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = dN
	b3 = D<<3 + D&-8 + 8
	goto ah
ai:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	Fn1302(m, l0, b+224, b+208)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	goto i
p:
	Fn1030(m, b+448, aq)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aa = d9
	H = cQ
	goto af
o:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	Fn688(m, b+448, b+80, b+64)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	goto f
W:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	Fn647(m, b+448, b+128, b+112)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	goto f
Z:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	U = base.I32_trunc_sat_f64_u(d)
aO:
	aW = 0
	cm = float64(0)
	if base.F64_ne(d, base.F64_convert_i32_u(U)) != 0 {
		g = cm
		f = aW
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = cc + base.I32_trunc_sat_f64_u(eb)
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce != -1 {
		cl = ce
		goto aP
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	cf = b + 96
	ab = float64(0)
	dW = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(cf)))
	V = cg + base.I32_trunc_sat_f64_u(ec)
	dX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = *(*int32)(unsafe.Add(a, uint32(cg+(dX-W)+-4)))
	if X < dW {
		i = ab
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if -1 < ch {
		aK = ch
		goto y
	}
	cX = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	E = base.I32_wrap_i64(cX)
	if 83 <= E {
		goto aQ
	}
	F = 1
k:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if -1 < aI {
		goto aR
	}
	if X < W {
		i = ab
		goto g
	}
	ac = base.F64_floor(base.F64_div(base.F64_convert_i32_s(X-W), base.F64_convert_i32_u(F)))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aJ = base.I32_trunc_sat_f64_s(ac)
aS:
	if aJ < 0 {
		i = ab
		goto g
	}
	aK = aJ
y:
	i = base.F64_convert_i32_u(aK)
g:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto A
	}
	ck = base.I32_trunc_sat_f64_s(i)
aT:
	cl = ck
aP:
	if uint32(cl) <= uint32(U) {
		g = cm
		f = aW
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(cc+d0+U)+4)))
	g = base.F64_convert_i32_u(d1)
	f = 1
	goto c
Y:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto B
	}
	s = base.I32_trunc_sat_f64_u(d)
aU:
	if 2147483646 < uint32(s) {
		goto C
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto C
	}
	aM = float64(0)
	ae = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = b9 + base.I32_trunc_sat_f64_u(ea)
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dS) <= uint32(s) {
		g = aM
		f = ae
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(dT) <= uint32(s) {
		g = aM
		f = ae
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	j = *(*int64)(unsafe.Add(a, uint32(b9+dU+s<<3)))
	if j == 0 {
		g = aM
		f = ae
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto aV
	}
	g = base.F64_reinterpret_i64(j)
	f = 1
	goto c
B:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aW
	}
	b8 = 0
aX:
	s = b8
	goto aU
aW:
	b8 = -1
	goto aX
C:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn647(m, b+448, b+48, b+32)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	goto f
aV:
	if j&4398046511104 != 0 {
		ca = b + 448
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	f = int64(uint64(j)>>43) & 255
	goto c
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aY
	}
	cb = 0
aZ:
	U = cb
	goto aO
aY:
	cb = -1
	goto aZ
aQ:
	if !(85 <= uint32(E)) {
		F = 2
		goto k
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto k
	}
	if E == 90 {
		goto a0
	}
	ci = 8
a1:
	if E == 89 {
		goto a2
	}
	cj = ci
a3:
	F = cj
	goto k
a0:
	ci = 4
	goto a1
a2:
	cj = 2
	goto a3
z:
	dY = Fn1972(m, ac)
	a = m.M
	aJ = dY
	goto aS
aR:
	if aI*F+W <= X {
		aK = aI
		goto y
	}
	i = ab
	goto g
A:
	dZ = Fn1972(m, i)
	a = m.M
	ck = dZ
	goto aT
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, aB, ad, j, bN, bO, bP, bQ, bR, aC, bS, bT, bU, aD, aE, bV int64
	var bW, aF, bX, bY, bZ, b0, aG, b1, aH, aI, b2, b3, b4, ae, o, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aJ, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, h, ct, cu, cv, cw, af, cx, p int64
	var cy, cz, cA, cB, aK, cC, cD, cE, aL, cF, cG, cH, aM, cI, cJ, cK int64
	var cL, aN, cM, cN, aO, cO, cP, cQ, cR int64
	var cS, b, cT, ag, cU, aP, cV, cW, cX, aQ, aR, cY, aS, G, cZ, H int32
	var I, aT, z, aU, aV, A, ah, c0, ai, aj, c1, aW, aX, c2, c3, c4 int32
	var c5, r, aY, s, aZ, a0, a1, c6, a2, t, c7, c8, c9, a3, da, a4 int32
	var J, a5, a6, db, a7, K, dc, L, N, a8, B, a9, ba, C, ak, dd int32
	var al, am, de, bb, bc, df, dg, dh, bd, be, di, bf, O, dj, P, Q int32
	var bg, D, bh, bi, E, an, dk, ao, ap, dl, bj, bk, dm, dn, do, bl int32
	var bm, aq, R, dp, dq, dr, ar, bn, ds, as, at, dt, du, bo, au, u int32
	var bp, F, dv, bq, br, S, dw, dx, dy, bs, v, dz, dA, dB, bt, dC int32
	var dD, dE, bu, dF, bv, dG int32
	var dH, bw, T, dI, U, k, bx, dJ, w, av, by, bz, V, bA, bB, f float64
	var W, dK, dL, x, aw, bC, bD, ax, X, Y, bE, y, dM, bF, bG, d float64
	var dN, ay, Z, dO, aa, l, dP, q, ab, dQ, ac, n, dR, bH, dS, g float64
	var bI, az, bJ, dT, aA, c, dU, bK, bL, bM, e float64
	_ = dv
	i = 0
	cS = m.G0
	b = cS - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cT != 0 {
		goto N
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l3))) = aB
N:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto q
	}
	if ad != 7 {
		goto O
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto q
	}
O:
	ag = base.I32_wrap_i64(ad)
	if uint32(ag+-1) < 2 {
		goto r
	}
	if ag == 195 {
		goto r
	}
	if ag != 67 {
		goto P
	}
r:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	Fn1124(m, b+576, b+480, b+464, b+448)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
Q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aP = base.I32_wrap_i64(aC)
	if aP != 72 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+base.I32_trunc_sat_f64_u(bw))))
	f = base.F64_convert_i32_u(cW)
e:
	W = float64(-1)
	if base.F64_eq(f, float64(0)) != 0 {
		e = W
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 != 1 {
		goto S
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = dK
T:
	aw = float64(0)
	if base.F64_gt(x, aw)|base.F64_lt(x, aw) != 1 {
		X = aw
		goto s
	}
	if base.F64_eq(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ax = x
		goto U
	}
	bC = float64(0)
	bD = base.F64_trunc(x)
	if base.F64_eq(bD, bC) != 0 {
		X = bC
		goto s
	}
	ax = bD
U:
	if base.F64_eq(ax, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = W
		goto b
	}
	X = ax
s:
	if base.F64_eq(X, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto V
	}
	Y = X
W:
	if base.F64_lt(Y, float64(0)) == 0 {
		y = Y
		goto t
	}
	bE = base.F64_add(f, Y)
	if base.F64_lt(bE, float64(0)) == 0 {
		y = bE
		goto t
	}
	y = float64(0)
t:
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+568)))
	if aG == 72 {
		goto X
	}
	if base.F64_lt(y, f) == 0 {
		e = W
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aY = base.I32_trunc_sat_f64_u(dM)
	s = r + aY
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	bG = base.F64_convert_i32_u(aY)
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+568)))
	a0 = base.I32_wrap_i64(aG)
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = base.I32_wrap_i64(aH)
	d = y
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	Fn698(m, b+608, b+352, b+336)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = d
	switch a0 + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto Z
	case 5:
		goto aa
	case 14:
		goto ab
	default:
	}
	if a0 == 195 {
		goto u
	}
Z:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn647(m, b+608, b+208, b+192)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
v:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = cg
	g = dP
d:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	if h != 1 {
		goto ac
	}
	bI = g
ad:
	if aH != 1 {
		goto f
	}
	if base.F64_ne(bI, bF) != 0 {
		goto f
	}
	e = d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 624
	return
w:
	e = float64(-1)
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	dT = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bo = base.I32_trunc_sat_f64_u(dT)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bo)
	if base.F64_lt(y, f) == 0 {
		e = W
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	u = au + bo
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = base.I32_trunc_sat_f64_u(aA)
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = base.I32_wrap_i64(af)
	dv = base.B2i32(F&-129 == 67)
	c = y
ae:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto x
	}
	S = base.I32_trunc_sat_f64_s(c)
af:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dw) <= uint32(S) {
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(dx) <= uint32(S) {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cx = *(*int64)(unsafe.Add(a, uint32(au+dy+S<<3)))
	if cx == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	v = base.I32_trunc_sat_f64_u(c)
ag:
	if 2147483646 < uint32(v) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(v)) != 0 {
		goto z
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dz) <= uint32(v) {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(dA) <= uint32(v) {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = *(*int64)(unsafe.Add(a, uint32(au+dB+v<<3)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
l:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
ai:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aO != 1 {
		goto aj
	}
	if af != 1 {
		goto c
	}
	if base.F64_ne(bL, aA) != 0 {
		goto c
	}
	e = c
	goto b
q:
	Fn1983(m, 42, 5024)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	goto Q
a:
	return
R:
	if 11 < uint32(aP+-80) {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_trunc_sat_f64_u(bw))))
	if aQ != -1 {
		aX = aQ
		goto al
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	aR = b + 384
	T = float64(0)
	cY = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(aR)))
	G = aS + base.I32_trunc_sat_f64_u(dI)
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aS+(cZ-H)+-4)))
	if I < cY {
		k = T
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < aT {
		aj = aT
		goto A
	}
	bU = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	z = base.I32_wrap_i64(bU)
	if 83 <= z {
		goto am
	}
	A = 1
m:
	ah = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ah {
		goto an
	}
	if I < H {
		k = T
		goto g
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(A)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ai = base.I32_trunc_sat_f64_s(U)
ao:
	if ai < 0 {
		k = T
		goto g
	}
	aj = ai
A:
	k = base.F64_convert_i32_u(aj)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aW = base.I32_trunc_sat_f64_s(k)
ap:
	aX = aW
al:
	f = base.F64_convert_i32_s(aX)
	goto e
ak:
	aD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	Fn647(m, b+608, b+432, b+416)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bx
	if base.I32_wrap_i64(aF) == 1 {
		w = bx
		goto aq
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	Fn740(m, b+608, b+400)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	w = dJ
aq:
	av = float64(0)
	if base.F64_gt(w, av)|base.F64_lt(w, av) != 1 {
		f = av
		goto e
	}
	if base.F64_eq(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = w
		goto ar
	}
	by = float64(0)
	bz = base.F64_trunc(w)
	if base.F64_eq(bz, by) != 0 {
		f = by
		goto e
	}
	V = bz
ar:
	bA = float64(0)
	if base.F64_le(V, bA) != 0 {
		f = bA
		goto e
	}
	bB = float64(9.007199254740991e+15)
	if base.F64_gt(V, bB) != 0 {
		f = bB
		goto e
	}
	f = V
	goto e
am:
	if !(85 <= uint32(z)) {
		A = 2
		goto m
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto m
	}
	if z == 90 {
		goto as
	}
	aU = 8
at:
	if z == 89 {
		goto au
	}
	aV = aU
av:
	A = aV
	goto m
as:
	aU = 4
	goto at
au:
	aV = 2
	goto av
B:
	c0 = Fn1972(m, U)
	a = m.M
	ai = c0
	goto ao
an:
	if ah*A+H <= I {
		aj = ah
		goto A
	}
	k = T
	goto g
C:
	c1 = Fn1972(m, k)
	a = m.M
	aW = c1
	goto ap
S:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn740(m, b+608, b+368)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = dL
	goto T
V:
	Y = float64(0)
	goto W
f:
	bJ = base.F64_add(d, float64(1))
	if base.F64_lt(bJ, f) != 0 {
		d = bJ
		goto Y
	}
	goto w
aw:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	dt = Fn2075(m, b+176, b+160)
	a = m.M
	if dt == 0 {
		goto f
	}
	e = d
	goto b
n:
	if at != a1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(az) != base.I32_trunc_sat_f64_u(bF) {
		goto f
	}
	e = d
	goto b
ac:
	as = base.I32_wrap_i64(h)
	if as&-129 != 67 {
		at = as
		az = g
		goto n
	}
	if a1&-129 == 67 {
		goto aw
	}
	at = as
	az = g
	goto n
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	q = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if bd != -1 {
		bk = bd
		goto ax
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	be = b + 304
	ab = float64(0)
	di = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = *(*float64)(unsafe.Add(a, uint32(be)))
	O = bf + base.I32_trunc_sat_f64_u(dQ)
	dj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(bf+(dj-P)+-4)))
	if Q < di {
		n = ab
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if -1 < bg {
		ap = bg
		goto D
	}
	cj = *(*int64)(unsafe.Add(a, uint32(be)+8))
	D = base.I32_wrap_i64(cj)
	if 83 <= D {
		goto ay
	}
	E = 1
o:
	an = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if -1 < an {
		goto az
	}
	if Q < P {
		n = ab
		goto h
	}
	ac = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Q-P), base.F64_convert_i32_u(E)))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto E
	}
	ao = base.I32_trunc_sat_f64_s(ac)
aA:
	if ao < 0 {
		n = ab
		goto h
	}
	ap = ao
D:
	n = base.F64_convert_i32_u(ap)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bj = base.I32_trunc_sat_f64_s(n)
aB:
	bk = bj
ax:
	if aJ == 1 {
		bH = q
		goto aC
	}
	if base.I32_wrap_i64(aJ) != 1 {
		goto aD
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cl
aE:
	dR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bH = dR
aC:
	if (base.F64_lt(q, float64(0))|base.F64_ge(q, base.F64_convert_i32_s(bk))^-1)&base.F64_eq(base.F64_trunc(bH), q) != 0 {
		goto aF
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn647(m, b+592, b+272, b+256)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = cs
	g = dS
	goto d
ab:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	J = base.I32_trunc_sat_f64_u(d)
aG:
	if base.F64_ne(d, base.F64_convert_i32_u(J)) != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 != -1 {
		bc = a5
		goto aH
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	a6 = b + 320
	Z = float64(0)
	db = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = *(*float64)(unsafe.Add(a, uint32(a6)))
	K = a7 + base.I32_trunc_sat_f64_u(dO)
	dc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = *(*int32)(unsafe.Add(a, uint32(a7+(dc-L)+-4)))
	if N < db {
		l = Z
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if -1 < a8 {
		am = a8
		goto I
	}
	cb = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	B = base.I32_wrap_i64(cb)
	if 83 <= B {
		goto aI
	}
	C = 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < ak {
		goto aJ
	}
	if N < L {
		l = Z
		goto i
	}
	aa = base.F64_floor(base.F64_div(base.F64_convert_i32_s(N-L), base.F64_convert_i32_u(C)))
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto J
	}
	al = base.I32_trunc_sat_f64_s(aa)
aK:
	if al < 0 {
		l = Z
		goto i
	}
	am = al
I:
	l = base.F64_convert_i32_u(am)
i:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto K
	}
	bb = base.I32_trunc_sat_f64_s(l)
aL:
	bc = bb
aH:
	if uint32(bc) <= uint32(J) {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r+df+J)+4)))
	bI = base.F64_convert_i32_u(dg)
	goto ad
aa:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto L
	}
	t = base.I32_trunc_sat_f64_u(d)
aM:
	if 2147483646 < uint32(t) {
		goto M
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto M
	}
	ay = float64(0)
	ae = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(c7) <= uint32(t) {
		h = ae
		g = ay
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(c8) <= uint32(t) {
		h = ae
		g = ay
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = *(*int64)(unsafe.Add(a, uint32(r+c9+t<<3)))
	if o == 0 {
		h = ae
		g = ay
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto aN
	}
	h = 1
	g = base.F64_reinterpret_i64(o)
	goto d
L:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aO
	}
	a2 = 0
aP:
	t = a2
	goto aM
aO:
	a2 = -1
	goto aP
M:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	Fn647(m, b+608, b+240, b+224)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto v
aN:
	if o&4398046511104 != 0 {
		a3 = b + 608
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	h = int64(uint64(o)>>43) & 255
	g = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aQ
	}
	a4 = 0
aR:
	J = a4
	goto aG
aQ:
	a4 = -1
	goto aR
H:
	at = 0
	az = float64(0)
	goto n
aI:
	if !(85 <= uint32(B)) {
		C = 2
		goto p
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto p
	}
	if B == 90 {
		goto aS
	}
	a9 = 8
aT:
	if B == 89 {
		goto aU
	}
	ba = a9
aV:
	C = ba
	goto p
aS:
	a9 = 4
	goto aT
aU:
	ba = 2
	goto aV
J:
	dd = Fn1972(m, aa)
	a = m.M
	al = dd
	goto aK
aJ:
	if ak*C+L <= N {
		am = ak
		goto I
	}
	l = Z
	goto i
K:
	de = Fn1972(m, l)
	a = m.M
	bb = de
	goto aL
ay:
	if !(85 <= uint32(D)) {
		E = 2
		goto o
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto o
	}
	if D == 90 {
		goto aW
	}
	bh = 8
aX:
	if D == 89 {
		goto aY
	}
	bi = bh
aZ:
	E = bi
	goto o
aW:
	bh = 4
	goto aX
aY:
	bi = 2
	goto aZ
E:
	dk = Fn1972(m, ac)
	a = m.M
	ao = dk
	goto aA
az:
	if an*E+P <= Q {
		ap = an
		goto D
	}
	n = ab
	goto h
F:
	dl = Fn1972(m, n)
	a = m.M
	bj = dl
	goto aB
aD:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	Fn740(m, b+608, b+288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aE
aF:
	if b1 == 195 {
		do = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(base.F64_add(q, bG)))+4)))
		h = 195
		g = base.F64_convert_i32_u(do<<3 + 376)
		goto d
	}
	bl = 67
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	aq = aZ * 12
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	if uint32(dp) <= uint32(R) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = R + bm
	dq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(R)>>4)))) = uint8(bl)
	ar = R
a1:
	bn = r + ar
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(q, q), bG)))+4)))
	*(*uint16)(unsafe.Add(a, uint32(bn)+4)) = uint16(ds)
	h = 67
	g = base.F64_convert_i32_u(ar)
	goto d
a0:
	dr = Fn1985(m, bm, bl)
	a = m.M
	ar = dr
	goto a1
x:
	if base.F64_lt(c, float64(0)) != 0 {
		goto a2
	}
	bq = 2147483647
a3:
	if base.F64_ne(c, c) != 0 {
		goto a4
	}
	br = bq
a5:
	S = br
	goto af
a2:
	bq = -2147483648
	goto a3
a4:
	br = 0
	goto a5
c:
	bM = base.F64_add(c, float64(1))
	if base.F64_lt(bM, f) != 0 {
		c = bM
		goto ae
	}
	goto w
k:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	goto l
j:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	cC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	cE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn698(m, b+608, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(dU, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	cF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	cH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	Fn647(m, b+496, b+48, b+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aM != 1 {
		goto a6
	}
	if af != 1 {
		goto c
	}
	if base.F64_ne(bK, aA) != 0 {
		goto c
	}
	e = c
	goto b
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a7
	}
	bs = 0
a8:
	v = bs
	goto ag
a7:
	bs = -1
	goto a8
z:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	Fn647(m, b+512, b+144, b+128)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ai
ah:
	if p&4398046511104 != 0 {
		bt = b + 608
		*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
a6:
	bu = base.I32_wrap_i64(aM)
	if bu&-129 != 67 {
		goto a9
	}
	if F&-129 == 67 {
		goto ba
	}
a9:
	if bu != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bK) != bp {
		goto c
	}
	e = c
	goto b
ba:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	dF = Fn2075(m, b+16, b)
	a = m.M
	if dF == 0 {
		goto c
	}
	e = c
	goto b
aj:
	bv = base.I32_wrap_i64(aO)
	if bv&-129 != 67 {
		goto bb
	}
	if F&-129 == 67 {
		goto bc
	}
bb:
	if bv != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bL) != bp {
		goto c
	}
	e = c
	goto b
bc:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	dG = Fn2075(m, b+112, b+96)
	a = m.M
	if dG == 0 {
		goto c
	}
	e = c
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ah, f, bQ, bR, bS, bT, bU, aI, bV, bW, bX, bY, i, aJ, ai int64
	var aj, bZ, b0, aK, b1, b2, aL, aM, b3, b4, ak, j, b5, b6, b7, b8 int64
	var aN, b9, ca, cb, B, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, aO, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aP int64
	var cB, cC, cD, cE, aQ, al, cF, cG, aR, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, k, aS, aT, aU int64
	var l, aV, aW, aX, c0, c1, c2, c3, c4, c5 int64
	var c6, b, am, an, c7, C, c8, c9, D, d, E, r, F, aY, G, H int32
	var aZ, da, a0, a1, ao, I, db, dc, dd, de, n, a2, a3, J, a4, ap int32
	var K, a5, L, N, a6, df, a7, a8, aq, O, dg, dh, di, dj, o, a9 int32
	var ba, P, bb, bc, e, Q, ar, dk, dl, dm, bd, dn, do, dp, as, dq int32
	var dr, ds, R, dt, be, bf, s, at, du, dv, dw, bg, dx, bh, S, bi int32
	var bj, bk, dy, bl, T, dz, U, V, bm, v, bn, bo, w, au, dA, av int32
	var aw, dB, bp, bq, dC, dD, dE, dF, ax, br, bs, dG, bt, W, dH, X int32
	var Y, bu, x, bv, bw, y, ay, dI, az, aA, dJ, bx, by, dK, dL, dM int32
	var bz, bA, aB, Z, dN, dO, dP, aC, bB, dQ, aD, dR, bC, aa, dS, bD int32
	var bE, ab, bF, dT, p, bG, dU, dV, dW, dX, aE, aF, t, ac, dY, dZ int32
	var d0, bH, d1, d2, d3, bI, d4, bJ int32
	var d5, d6, d7, d8, d9, bK, bL, bM, bN, aG, z, ea, A, bO, eb, ad float64
	var ec, ae, g, aH, q, ed, af, ee, ag, h, ef, bP, eg, u float64
	_ = dR
	c = 0
	c6 = m.G0
	b = c6 - 752
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am&-129 == 67 {
		goto g
	}
	if am < 6 {
		goto g
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d5) == 0) != 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto u
	}
	if ah != 7 {
		goto O
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto u
	}
O:
	an = base.I32_wrap_i64(ah)
	if uint32(an+-1) < 2 {
		goto v
	}
	if an == 195 {
		goto v
	}
	if an != 67 {
		goto P
	}
v:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	Fn1124(m, b+544, b+496, b+480, b+464)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
Q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	C = base.I32_wrap_i64(aI)
	if C&-129 == 67 {
		goto h
	}
	if C < 6 {
		goto h
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(d7) == 0) != 0 {
		goto h
	}
	if C != 33 {
		goto R
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	Fn851(m, b+736, b+432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
S:
	D = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	E = d + base.I32_trunc_sat_f64_u(d8)
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < r {
		goto T
	}
	F = D
U:
	aY = 4
	if aY < F {
		goto V
	}
	G = aY
W:
	if 16777217 <= F {
		goto X
	}
	H = G << 3
	aZ = H + 16
	if uint32(aZ) < 8193 {
		goto Y
	}
	da = Fn1985(m, aZ, 72)
	a = m.M
	n = da
w:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = a3 + n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = G
	a4 = n + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(J))) = D
	if H == a2 {
		goto Z
	}
	base.MemoryFill(m, a3+a4, int32(0), H)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(n)
	ap = 0
	if ap < r {
		goto aa
	}
	K = ap
ab:
	a5 = 4
	if a5 < K {
		goto ac
	}
	L = a5
ad:
	if 16777217 <= K {
		goto ae
	}
	N = L << 3
	a6 = N + 16
	if uint32(a6) < 8193 {
		goto af
	}
	df = Fn1985(m, a6, 72)
	a = m.M
	o = df
x:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	P = ba + o
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	bb = o + 16
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	if N == a9 {
		goto ag
	}
	base.MemoryFill(m, ba+bb, int32(0), N)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(o)
	if r < 1 {
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	e = D
	Q = 0
	ar = d
ah:
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(dk) <= uint32(Q) {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dl) <= uint32(Q) {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ar+dm)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	Fn664(m, b+624, b+416, b+400)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if do != 0 {
		goto aj
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(d9) == 0 {
		p = e
		goto b
	}
aj:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aK
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	aL = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	Fn662(m, b+640, b+384, b+368, -2091850227)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(aM+-1) {
		goto ak
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto y
	}
	p = e
b:
	bG = Q + 1
	if r == bG {
		goto al
	}
	e = p
	Q = bG
	ar = ar + 8
	goto ah
i:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 752
	return
al:
	if p < 1 {
		goto i
	}
	aE = d + o
	aF = d + n
	t = 0
	ac = d
am:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dY) <= uint32(t) {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dZ) <= uint32(t) {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ac+d0)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(d1) <= uint32(t) {
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(d2) <= uint32(t) {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	l = *(*int64)(unsafe.Add(a, uint32(ac+d3)))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
o:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn663(m, b+736, b+32, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bJ = t + 1
	if p != bJ {
		t = bJ
		ac = ac + 8
		goto am
	}
	goto i
g:
	Fn1983(m, 42, 31752)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1983(m, 42, 5024)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	goto Q
a:
	return
h:
	Fn1983(m, 42, 31784)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	Fn669(m, b+736, b+448, 3)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto S
T:
	F = r
	goto U
V:
	G = F
	goto W
X:
	Fn2052(m, base.I64_extend_i32_u(G))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+23)>>3))+uint32(_consts[76]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[3]))))
	ao = a0 * 12
	I = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	db = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	if !(uint32(db) <= uint32(I)) {
		*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))) = I + a1
		dc = *(*int32)(unsafe.Add(a, _consts[6]))
		dd = 72
		*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(I)>>4)))) = uint8(dd)
		n = I
		goto w
	}
	de = Fn1985(m, a1, 72)
	a = m.M
	n = de
	goto w
aa:
	K = r
	goto ab
ac:
	L = K
	goto ad
ae:
	Fn2052(m, base.I64_extend_i32_u(L))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+23)>>3))+uint32(_consts[76]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	aq = a7 * 12
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	if !(uint32(dg) <= uint32(O)) {
		*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = O + a8
		dh = *(*int32)(unsafe.Add(a, _consts[6]))
		di = 72
		*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(O)>>4)))) = uint8(di)
		o = O
		goto x
	}
	dj = Fn1985(m, a8, 72)
	a = m.M
	o = dj
	goto x
ap:
	Fn1983(m, 42, 31816)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	goto k
ai:
	if i&4398046511104 != 0 {
		bd = b + 736
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
p:
	goto ap
y:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dt != 1 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+712))
	switch be + -67 {
	case 0:
		goto z
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto ar
	case 5:
		goto as
	case 14:
		goto at
	default:
	}
	if be == 195 {
		goto z
	}
ar:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	Fn647(m, b+592, b+192, b+176)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aQ
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	aD = base.I32_wrap_i64(al)
	if aD&-129 == 67 {
		goto p
	}
	if aD < 6 {
		goto p
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eg) == 0) != 0 {
		goto p
	}
	u = base.F64_convert_i32_s(e)
	dR = base.B2i32(-1 < e)
	if -1 < e {
		aa = e
		goto au
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto av
	}
	bC = 0
aw:
	aa = bC
au:
	if 2147483646 < uint32(aa) {
		goto A
	}
	if base.F64_ne(u, base.F64_convert_i32_u(aa)) != 0 {
		goto A
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	Fn2059(m, n, aa, b+112)
	a = m.M
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = u
	bD = e + 1
	if -1 < e {
		ab = e
		goto ay
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto az
	}
	bE = 0
aA:
	ab = bE
ay:
	if bD < e {
		goto aB
	}
	bF = bD
aC:
	if 2147483646 < uint32(ab) {
		goto B
	}
	if base.F64_ne(u, base.F64_convert_i32_u(ab)) != 0 {
		goto B
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	Fn2059(m, o, ab, b+48)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cP
aD:
	p = bF
	goto b
ak:
	if aM == 0 {
		p = e
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	as = b + 352
	ak = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if ak != 1 {
		goto aE
	}
	bM = *(*float64)(unsafe.Add(a, uint32(as)))
	bN = float64(0)
	R = base.F64_gt(bM, bN) | base.F64_lt(bM, bN)
q:
	if R == 0 {
		p = e
		goto b
	}
	goto y
aE:
	aG = *(*float64)(unsafe.Add(a, uint32(as)))
	if ak&-129 == 67 {
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[1]))
		ds = *(*int32)(unsafe.Add(a, uint32(dr+base.I32_trunc_sat_f64_u(aG))))
		R = base.B2i32(ds != dq)
		goto q
	}
	if ak == 4 {
		R = base.F64_ne(aG, float64(0))
		goto q
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto q
C:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	goto c
d:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cC
	goto C
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aP
	goto d
z:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+712)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	q = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ax = base.I32_trunc_sat_f64_u(ed)
	br = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	if br != -1 {
		by = br
		goto aF
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	bs = b + 288
	af = float64(0)
	dG = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = *(*float64)(unsafe.Add(a, uint32(bs)))
	W = bt + base.I32_trunc_sat_f64_u(ee)
	dH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(bt+(dH-X)+-4)))
	if Y < dG {
		h = af
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if -1 < bu {
		aA = bu
		goto D
	}
	cq = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	x = base.I32_wrap_i64(cq)
	if 83 <= x {
		goto aG
	}
	y = 1
s:
	ay = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if -1 < ay {
		goto aH
	}
	if Y < X {
		h = af
		goto e
	}
	ag = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(y)))
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto E
	}
	az = base.I32_trunc_sat_f64_s(ag)
aI:
	if az < 0 {
		h = af
		goto e
	}
	aA = az
D:
	h = base.F64_convert_i32_u(aA)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bx = base.I32_trunc_sat_f64_s(h)
aJ:
	by = bx
aF:
	if aO == 1 {
		bP = q
		goto aK
	}
	if base.I32_wrap_i64(aO) != 1 {
		goto aL
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cs
aM:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bP = ef
aK:
	if (base.F64_lt(q, float64(0))|base.F64_ge(q, base.F64_convert_i32_s(by))^-1)&base.F64_eq(base.F64_trunc(bP), q) != 0 {
		goto aN
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	Fn647(m, b+736, b+256, b+240)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
G:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	goto c
aq:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	Fn647(m, b+736, b+336, b+320)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	goto c
at:
	A = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto H
	}
	S = base.I32_trunc_sat_f64_u(A)
aO:
	aN = 0
	bO = float64(0)
	if base.F64_ne(A, base.F64_convert_i32_u(S)) != 0 {
		B = aN
		aH = bO
		goto I
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bi = d + base.I32_trunc_sat_f64_u(eb)
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != -1 {
		bq = bj
		goto aP
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	bk = b + 304
	ad = float64(0)
	dy = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(bk)))
	T = bl + base.I32_trunc_sat_f64_u(ec)
	dz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = *(*int32)(unsafe.Add(a, uint32(bl+(dz-U)+-4)))
	if V < dy {
		g = ad
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if -1 < bm {
		aw = bm
		goto J
	}
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	v = base.I32_wrap_i64(cb)
	if 83 <= v {
		goto aQ
	}
	w = 1
t:
	au = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if -1 < au {
		goto aR
	}
	if V < U {
		g = ad
		goto f
	}
	ae = base.F64_floor(base.F64_div(base.F64_convert_i32_s(V-U), base.F64_convert_i32_u(w)))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto K
	}
	av = base.I32_trunc_sat_f64_s(ae)
aS:
	if av < 0 {
		g = ad
		goto f
	}
	aw = av
J:
	g = base.F64_convert_i32_u(aw)
f:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto L
	}
	bp = base.I32_trunc_sat_f64_s(g)
aT:
	bq = bp
aP:
	if uint32(bq) <= uint32(S) {
		B = aN
		aH = bO
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d+dC+S)+4)))
	B = 1
	aH = base.F64_convert_i32_u(dD)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	cc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cc
	goto c
as:
	z = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto M
	}
	s = base.I32_trunc_sat_f64_u(z)
aU:
	if 2147483646 < uint32(s) {
		goto N
	}
	if base.F64_ne(z, base.F64_convert_i32_u(s)) != 0 {
		goto N
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+704))
	at = d + base.I32_trunc_sat_f64_u(ea)
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(du) <= uint32(s) {
		goto r
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(dv) <= uint32(s) {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dw+s<<3)))
	if j == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(j) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	goto d
M:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aW
	}
	bf = 0
aX:
	s = bf
	goto aU
aW:
	bf = -1
	goto aX
N:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	Fn647(m, b+576, b+224, b+208)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto C
aV:
	if j&4398046511104 != 0 {
		bg = b + 736
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
H:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aY
	}
	bh = 0
aZ:
	S = bh
	goto aO
aY:
	bh = -1
	goto aZ
aQ:
	if !(85 <= uint32(v)) {
		w = 2
		goto t
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto t
	}
	if v == 90 {
		goto a0
	}
	bn = 8
a1:
	if v == 89 {
		goto a2
	}
	bo = bn
a3:
	w = bo
	goto t
a0:
	bn = 4
	goto a1
a2:
	bo = 2
	goto a3
K:
	dA = Fn1972(m, ae)
	a = m.M
	av = dA
	goto aS
aR:
	if au*w+U <= V {
		aw = au
		goto J
	}
	g = ad
	goto f
L:
	dB = Fn1972(m, g)
	a = m.M
	bp = dB
	goto aT
aG:
	if !(85 <= uint32(x)) {
		y = 2
		goto s
	}
	if !(87 <= uint32(x)) {
		y = 4
		goto s
	}
	if x == 90 {
		goto a4
	}
	bv = 8
a5:
	if x == 89 {
		goto a6
	}
	bw = bv
a7:
	y = bw
	goto s
a4:
	bv = 4
	goto a5
a6:
	bw = 2
	goto a7
E:
	dI = Fn1972(m, ag)
	a = m.M
	az = dI
	goto aI
aH:
	if ay*y+X <= Y {
		aA = ay
		goto D
	}
	h = af
	goto e
F:
	dJ = Fn1972(m, h)
	a = m.M
	bx = dJ
	goto aJ
aL:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cu
	Fn740(m, b+736, b+272)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto aM
aN:
	if cn == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
		dM = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(base.F64_add(q, base.F64_convert_i32_u(ax))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(dM<<3 + 376)
		goto G
	}
	bz = 67
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[3]))))
	aB = bc * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(dN) <= uint32(Z) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = Z + bA
	dO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(Z)>>4)))) = uint8(bz)
	aC = Z
a9:
	bB = d + aC
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(q, q), base.F64_convert_i32_u(ax))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(bB)+4)) = uint16(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aC)
	goto G
a8:
	dP = Fn1985(m, bA, bz)
	a = m.M
	aC = dP
	goto a9
av:
	bC = -1
	goto aw
A:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = u
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	cH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	Fn650(m, b+736, b+160, b+144, b+128)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto ax
az:
	bE = -1
	goto aA
aB:
	bF = 2147483647
	goto aC
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	Fn650(m, b+736, b+96, b+80, b+64)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cX
	goto aD
l:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	goto m
an:
	if k&4398046511104 != 0 {
		bH = b + 736
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
n:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	goto o
ao:
	if l&4398046511104 != 0 {
		bI = b + 736
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
}
func Fn950(m *base.Module) int32 {
	b := m.M
	var aY, a, g, aZ, h, i, j, f, e, a0, a1, a2, d, c, k, l int32
	var n, o, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var p int32
	var q, r, s, t, u, bx, v, w, x, y, by, bz, z, A, B, C int64
	var bA, bB, D, E, F, G, bC, bD, H, I, J, K, bE, bF, L, N int64
	var O, P, bG, bH, Q, R, S, T, bI, bJ, U, V, W, X, bK, bL int64
	var Y, Z, aa, ab, bM, bN, ac, ad, ae, af, bO, bP, ag, ah, ai, aj int64
	var bQ, bR, ak, al, am, an, bS, bT, ao, ap, aq, ar, bU, bV, as, at int64
	var au, av, bW, bX, aw, ax, ay, az, bY, bZ, aA, aB, aC, aD, b0, b1 int64
	var aE, aF, aG, aH, b2, b3, aI, aJ, aK, aL, b4, b5, aM, aN, aO, aP int64
	var b6, b7, aQ, aR, b8, b9, ca, cb, aS, aT, aU, aV, cc, cd, ce, cf int64
	var cg, ch, ci, cj, aW, aX, ck, cl, cm, cn int64
	_ = bt
	aY = m.G0
	a = aY - 1840
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[77]))
	if g != 0 {
		p = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	f = h * 12
	e = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if uint32(a0) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4]))) = e + j
	a1 = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(a1+int32(uint32(e)>>4)))) = uint8(i)
	d = e
d:
	c = aZ + d
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(k)
	l = d + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[77])) = d
	a3 = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(a3)
	*(*int32)(unsafe.Add(b, uint32(c))) = 3145728
	a4 = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(a4)
	q = 4678849686210084864
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = q
	r = 4676821087256838144
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(d)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = s
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bx
	Fn946(m, a+1776, a+1088, a+1072, a+1056, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	v = 4676822186768465920
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = w
	x = 4678848586698457088
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = y
	by = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bz
	Fn946(m, a+1776, a+1040, a+1024, a+1008, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = 4676823286280093696
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = A
	B = 4678851885233340416
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = C
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bB
	Fn946(m, a+1776, a+992, a+976, a+960, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	D = 4676825485303349248
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = E
	F = 4678857382791479296
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bD
	Fn946(m, a+1776, a+944, a+928, a+912, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	H = 4676653961489416192
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = I
	J = 4678852984744968192
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = K
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bF
	Fn946(m, a+1776, a+896, a+880, a+864, 10)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = 4676827684326604800
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = N
	O = 4678855183768223744
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = P
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bH
	Fn946(m, a+1776, a+848, a+832, a+816, 10)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Q = 4676829883349860352
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = R
	S = 4678844188651945984
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bJ
	Fn946(m, a+1776, a+800, a+784, a+768, 10)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = 4676832082373115904
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = V
	W = 4678846387675201536
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = X
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bL
	Fn946(m, a+1776, a+752, a+736, a+720, 10)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Y = 4676834281396371456
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = Z
	aa = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ab
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bN
	Fn946(m, a+1776, a+704, a+688, a+672, 10)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = 4676836480419627008
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ad
	ae = 4678839790605434880
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bP
	Fn946(m, a+1776, a+656, a+640, a+624, 10)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ag = 4676838679442882560
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ah
	ai = 4678841989628690432
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aj
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bR
	Fn946(m, a+1776, a+608, a+592, a+576, 10)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = 4676840878466138112
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = al
	am = 4678840890117062656
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = an
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bT
	Fn946(m, a+1776, a+560, a+544, a+528, 10)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ao = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ap
	aq = 4678847487186829312
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ar
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bV
	Fn946(m, a+1776, a+512, a+496, a+480, 10)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	as = 4676844177001021440
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = at
	au = 4678854084256595968
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = av
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bX
	Fn946(m, a+1776, a+464, a+448, a+432, 10)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = 4676845276512649216
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ax
	ay = 4678850785721712640
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = az
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bZ
	Fn946(m, a+1776, a+416, a+400, a+384, 10)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aA = 4674804582931496960
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aB
	aC = 4678845288163573760
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aD
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b1
	Fn946(m, a+1776, a+368, a+352, a+336, 10)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aE = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aF
	aG = 4678856283279851520
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aH
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b3
	Fn946(m, a+1776, a+320, a+304, a+288, 10)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aI = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aJ
	aK = 4678858482303107072
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aL
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b5
	Fn946(m, a+1776, a+272, a+256, a+240, 10)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aM = 4676847475535904768
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aN
	aO = 4678859581814734848
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aP
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b7
	Fn946(m, a+1776, a+224, a+208, a+192, 10)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aQ = 4678838691093807104
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aQ
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b9
	ca = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ca
	cb = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cb
	Fn946(m, a+1776, a+176, a+160, a+144, 10)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aS = 4644055640749113344
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aT
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aU
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aV
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cd
	Fn946(m, a+1776, a+128, a+112, a+96, 8)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn952(m, a+1136)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cf
	cg = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cg
	ch = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	Fn946(m, a+1776, a+80, a+64, a+48, 2)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = 4625196817309499392
	bs = *(*int32)(unsafe.Add(b, _consts[83]))
	if bs != 0 {
		goto g
	}
	bt = Fn948(m)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aW
	aX = 4678794710628696064
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aX
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cn
	*(*int64)(unsafe.Add(b, uint32(a))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aW
	Fn946(m, a+1776, a+32, a+16, a, 10)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(b, _consts[77]))
	p = bw
b:
	m.G0 = a + 1840
	return p
c:
	a2 = Fn1985(m, j, i)
	b = m.M
	d = a2
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1258(m *base.Module) int32 {
	return 33739948
}
func Fn1993(m *base.Module, l0 int32) {
	a := m.M
	var gF, b, gG, gH, gI, gJ, y, R, aq, ar, gK, gL, as, at, cg, S int32
	var z, gM, gN, ch, ci, gO, gP, cj, ck, cl, bd, gQ, gR, T, cm, au int32
	var cn, co, cp, U, A, gS, cq, gT, av, aw, gU, cr, cs, B, ax, gV int32
	var V, be, ct, ay, cu, cv, cw, bf, q, cx, az, n, aA, W, cy, cz int32
	var cA, cB, C, aB, gW, X, bg, cC, aC, cD, cE, cF, bh, r, cG, aD int32
	var o, aE, Y, cH, cI, cJ, cK, D, aF, gX, Z, bi, cL, aG, cM, cN int32
	var cO, bj, s, cP, aH, p, aI, aa, cQ, cR, cS, cT, cU, cV, gY, gZ int32
	var cW, aJ, g0, cX, bk, cY, g1, g2, g3, g4, cZ, ab, g5, aK, c0, g6 int32
	var bl, bm, ac, g7, g8, g9, bn, c1, ha, c2, c3, hb, bo, aL, c4, bp int32
	var c5, E, hc, aM, c6, hd, bq, br, ad, he, hf, hg, bs, hh, hi, hj int32
	var bt, aN, c7, hk, c8, bu, c9, hl, hm, hn, bv, ho, bw, hp, hq, bx int32
	var by, ae, hr, hs, ht, bz, da, hu, hv, af, hw, db, dc, dd, hx, de int32
	var hy, df, hz, hA, hB, dg, hC, dh, di, hD, hE, ag, hF, aO, dj, hG int32
	var bA, bB, ah, hH, hI, hJ, bC, hK, ai, hL, aP, dk, hM, bD, bE, aj int32
	var hN, hO, hP, bF, dl, hQ, dm, hR, dn, hS, hT, hU, do, hV, dp, dq int32
	var hW, hX, hY, dr, ds, dt, hZ, bG, aQ, h0, bH, ak, h1, h2, h3, h4 int32
	var du, h5, dv, h6, dw, h7, h8, h9, dx, ia, dy, dz, ib, ic, id, ie int32
	var dA, dB, ig, ih, ii, ij, ik, il, im, in, e, io, ip, dC, iq, dD int32
	var ir, dE, is, it, dF, iu, iv, iw, dG, dH, ix, dI, iy, iz, iA, bI int32
	var dJ, iB, dK, iC, dL, dM, iD, dN, iE, dO, iF, iG, iH, dP, iI, dQ int32
	var dR, iJ, iK, dS, bJ, dT, iL, iM, iN, d, iO, dU, dV, iP, dW, g int32
	var aR, k, dX, dY, iQ, dZ, F, d0, d1, d2, aS, d3, iR, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, iS, bK, ec, ed, G, aT, iT, iU, iV, iW, bL int32
	var ee, ef, bM, iX, iY, eg, bN, iZ, t, eh, i0, i1, ei, i2, i3, ej int32
	var i4, i5, ek, el, i6, i7, em, en, i8, i9, H, ja, eo, h, bO, ep int32
	var I, aU, jb, jc, jd, je, bP, eq, bQ, er, jf, jg, es, bR, jh, u int32
	var et, ji, jj, eu, jk, jl, ev, jm, jn, ew, jo, jp, ex, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, f, jz, jA, ey, jB, ez, jC, eA, jD, jE int32
	var eB, jF, jG, jH, eC, eD, jI, eE, jJ, jK, jL, bS, eF, jM, eG, jN int32
	var eH, eI, jO, eJ, jP, eK, jQ, jR, jS, eL, jT, eM, eN, jU, aV, eO int32
	var jV, eP, al, J, eQ, jW, am, eR, jX, aW, jY, eS, jZ, eT, j0, j1 int32
	var j2, eU, j3, j4, j5, eV, j6, j7, bT, eW, bU, eX, j8, eY, j9, ka int32
	var eZ, e0, kb, bV, e1, e2, e3, e4, e5, kc, kd, e6, e7, ke, kf, e8 int32
	var bW, kg, e9, c, bX, kh, ki, kj, kk, kl, fa, fb, i, aX, l, fc int32
	var fd, fe, km, ff, K, fg, fh, fi, aY, fj, kn, fk, fl, fm, fn, fo int32
	var fp, fq, fr, ko, bY, fs, ft, L, aZ, kp, kq, kr, ks, bZ, fu, fv int32
	var b0, kt, ku, fw, b1, kv, v, fx, kw, kx, fy, ky, kz, fz, kA, kB int32
	var fA, fB, kC, kD, kE, fC, fD, kF, N, kG, fE, j, b2, fF, O, a0 int32
	var kH, kI, kJ, kK, b3, fG, b4, fH, kL, kM, fI, b5, kN, w, fJ, kO int32
	var kP, fK, kQ, kR, fL, fM, kS, fN, b6, kT, a1, kU, fO, kV, kW, a2 int32
	var kX, kY, fP, fQ, kZ, k0, x, fR, fS, fT, k1, b7, an, k2, k3, fU int32
	var k4, k5, fV, fW, fX, k6, fY, fZ, k7, b8, b9, f0, f1, f2, f3, ca int32
	var k8, f4, f5, k9, cb, cc, f6, f7, f8, f9, cd, ga int32
	var a3, la, gb, lb, lc, ce, gc, ld, gd, le, lf, ge, a4, a5, a6, ao int64
	var lg, gf, lh, P, li, lj, cf, gg, lk, gh, gi, ll, gj, lm, ln, gk int64
	var gl, lo, gm, lp, lq, lr, gn, ls, Q, lt, lu, gp, gq, lv, lw, gr int64
	var lx, gs, gt, ly, lz, gu, gv, lA, lB, lC, gw, lD, lE, ap, gx, gy int64
	var gz, lF, lG, a7, lH, lI, lJ, gA, gB, lK, gC, lL, gD, gE, lM int64
	var a8, lN, a9, lO, ba, lP, lQ, bb, lR, bc, lS, lT, lU, lV, lW, lX float64
	var lY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gT, gU, g1, g6, hd, hh, hl, hq, hx, hC, hE, hG, hK, hM, hQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hV, hX, h5, ia, ic, ig, iq, iw, iy, iD, iI, iL, i8, jm, jr, jB
	_, _, _, _, _, _, _ = jH, jJ, jO, jT, ke, kE, k6
	gF = m.G0
	b = gF - 32
	m.G0 = b
	gG = *(*int32)(unsafe.Add(a, _consts[84]))
	if gG != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
t:
	m.G0 = b + 32
	return
U:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[7]))
	if gI == gH {
		goto t
	}
	gJ = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = a3
	*(*int64)(unsafe.Add(a, _consts[40])) = a3
	*(*int64)(unsafe.Add(a, _consts[36])) = a3
	*(*int64)(unsafe.Add(a, _consts[32])) = a3
	y = gJ
V:
	R = y * 12
	if 23 < uint32(y+-32) {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(ar) <= uint32(aq) {
		U = aq
		A = ar
		goto c
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	gL = *(*int32)(unsafe.Add(a, _consts[8]))
	as = aq
X:
	at = gL + int32(uint32(as)>>5)&134217696
	la = *(*int64)(unsafe.Add(a, uint32(at)))
	gb = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(as)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(at))) = la | gb
	lb = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = lb | gb
	cg = as + gK
	if uint32(cg) < uint32(ar) {
		as = cg
		goto X
	}
	U = aq
	A = ar
c:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86]))) = A
	gS = 0
	lf = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[87])) = lf + base.I64_extend_i32_u(A-U)
	cq = y + 1
	if cq != 56 {
		y = cq
		goto V
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = l0
	av = *(*int32)(unsafe.Add(a, _consts[89]))
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[90])) = base.B2i32(33554432 < uint32(av-aw))
	if l0 != 0 {
		goto a
	}
	gU = 0
	ge = 0
	*(*int64)(unsafe.Add(a, _consts[91])) = ge
	*(*int64)(unsafe.Add(a, _consts[92])) = ge
	cr = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(av) <= uint32(cr) {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(cs) <= uint32(aw) {
		goto u
	}
	B = int32(uint32(aw) >> 10)
	ax = int32(uint32(int32(uint32(cr)>>4)+63) >> 6)
	if uint32(ax) <= uint32(B) {
		goto v
	}
	gV = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	be = (ax - B) & 3
	if be == gV {
		bf = B
		goto Y
	}
	ct = 2
	ay = B << (uint(ct) % 32)
	cu = be << (uint(ct) % 32)
Z:
	cv = 3
	*(*int64)(unsafe.Add(a, uint32(V+ay&536870880<<(uint(cv)%32)+ay&28<<(uint(cv)%32)+8))) = 0
	cw = cu + -4
	if cw != 0 {
		ay = ay + 4
		cu = cw
		goto Z
	}
	bf = B + be
Y:
	if 4294967292 < uint32(B-ax) {
		goto v
	}
	q = bf << 2
	cx = ax - bf
aa:
	az = 536870880
	n = 3
	aA = 28
	W = 8
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(V+q&az<<(uint(n)%32)+q&aA<<(uint(n)%32)+W))) = a4
	cy = q + 4
	*(*int64)(unsafe.Add(a, uint32(V+cy&az<<(uint(n)%32)+cy&aA<<(uint(n)%32)+W))) = a4
	cz = q + W
	*(*int64)(unsafe.Add(a, uint32(V+cz&az<<(uint(n)%32)+cz&aA<<(uint(n)%32)+W))) = a4
	cA = q + 12
	*(*int64)(unsafe.Add(a, uint32(V+cA&az<<(uint(n)%32)+cA&aA<<(uint(n)%32)+W))) = a4
	cB = cx + -4
	if cB != 0 {
		q = q + 16
		cx = cB
		goto aa
	}
v:
	C = int32(uint32(cs) >> 10)
	aB = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aB) <= uint32(C) {
		goto a
	}
	gW = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = (aB - C) & 3
	if bg == gW {
		bh = C
		goto ab
	}
	cC = 2
	aC = C << (uint(cC) % 32)
	cD = bg << (uint(cC) % 32)
ac:
	cE = 3
	*(*int64)(unsafe.Add(a, uint32(X+aC&536870880<<(uint(cE)%32)+aC&28<<(uint(cE)%32)+8))) = 0
	cF = cD + -4
	if cF != 0 {
		aC = aC + 4
		cD = cF
		goto ac
	}
	bh = C + bg
ab:
	if 4294967292 < uint32(C-aB) {
		goto a
	}
	r = bh << 2
	cG = aB - bh
ad:
	aD = 536870880
	o = 3
	aE = 28
	Y = 8
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(X+r&aD<<(uint(o)%32)+r&aE<<(uint(o)%32)+Y))) = a5
	cH = r + 4
	*(*int64)(unsafe.Add(a, uint32(X+cH&aD<<(uint(o)%32)+cH&aE<<(uint(o)%32)+Y))) = a5
	cI = r + Y
	*(*int64)(unsafe.Add(a, uint32(X+cI&aD<<(uint(o)%32)+cI&aE<<(uint(o)%32)+Y))) = a5
	cJ = r + 12
	*(*int64)(unsafe.Add(a, uint32(X+cJ&aD<<(uint(o)%32)+cJ&aE<<(uint(o)%32)+Y))) = a5
	cK = cG + -4
	if cK != 0 {
		r = r + 16
		cG = cK
		goto ad
	}
a:
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = cU
	cV = *(*int32)(unsafe.Add(a, _consts[96]))
	if cV == cU {
		goto w
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[97]))
	cW = gZ << 3
	if cW == gY {
		goto w
	}
	base.MemoryFill(m, cV, int32(0), cW)
w:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = aJ
	*(*int32)(unsafe.Add(a, _consts[99])) = aJ
	*(*int32)(unsafe.Add(a, _consts[100])) = aJ
	*(*int32)(unsafe.Add(a, _consts[101])) = aJ
	g0 = *(*int32)(unsafe.Add(a, _consts[102]))
	if g0 < 1 {
		goto ae
	}
	cX = 0
	bk = cX
	cY = cX
af:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[103]))
	g3 = *(*int32)(unsafe.Add(a, _consts[104]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+bk)))
	cZ = g2 + g4<<4
	a8 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	g5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if g5 != 0 {
		goto ag
	}
	Fn1998(m, a8, ab)
	a = m.M
x:
	c1 = cY + 1
	ha = *(*int32)(unsafe.Add(a, _consts[102]))
	if c1 < ha {
		bk = bk + 4
		cY = c1
		goto af
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, _consts[105]))
	if c2 < 1 {
		goto ah
	}
	c3 = 0
	hb = *(*int32)(unsafe.Add(a, _consts[106]))
	bo = c3
	aL = hb
	c4 = c3
	bp = c2
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(aL+bo)))
	if uint64(ao) < 18444492273895866368 {
		bt = aL
		aN = bp
		goto y
	}
	if ao&4398046511104 == 0 {
		goto aj
	}
	c5 = b + 16
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gf = lg
ak:
	E = base.I32_wrap_i64(gf)
	if uint32(E) < 3 {
		bt = aL
		aN = bp
		goto y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	hc = *(*int32)(unsafe.Add(a, _consts[90]))
	if hc != 0 {
		goto al
	}
	Fn1998(m, a9, E)
	a = m.M
z:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[105]))
	hj = *(*int32)(unsafe.Add(a, _consts[106]))
	bt = hj
	aN = hi
y:
	c7 = c4 + 1
	if c7 < aN {
		bo = bo + 8
		aL = bt
		c4 = c7
		bp = aN
		goto ai
	}
ah:
	hk = *(*int32)(unsafe.Add(a, _consts[107]))
	if hk < 1 {
		goto am
	}
	c8 = 0
	bu = c8
	c9 = c8
an:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[108]))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+bu)))
	ba = base.F64_convert_i32_u(hn)
	bv = 29
	ho = *(*int32)(unsafe.Add(a, _consts[90]))
	if ho != 0 {
		goto ao
	}
	Fn1998(m, ba, bv)
	a = m.M
A:
	da = c9 + 1
	hu = *(*int32)(unsafe.Add(a, _consts[107]))
	if da < hu {
		bu = bu + 4
		c9 = da
		goto an
	}
am:
	hv = m.G0
	af = hv - 16
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	hw = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(hw) <= uint32(af+8) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = af + 8
ap:
	db = *(*int32)(unsafe.Add(a, _consts[12]))
	if db < 1 {
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn2049(m, dc, dc+db*164)
	a = m.M
aq:
	Fn2026(m)
	a = m.M
	Fn1286(m)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, _consts[99]))
	if dd < 1 {
		goto ar
	}
	hx = 0
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = de
	hy = *(*int32)(unsafe.Add(a, _consts[110]))
	df = hy + de<<3
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	hA = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Fn1997(m, hz, hA)
	a = m.M
	goto B
W:
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	if uint32(S) <= uint32(z) {
		U = z
		A = S
		goto c
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[54]))
	ch = int32(uint32(z) >> 13)
	ci = gN + ch*12
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	if gO&8 == gM {
		cj = ch
		goto as
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = gP
as:
	ck = 4
	cl = int32(uint32(z) >> (uint(ck) % 32))
	bd = int32(uint32(S) >> (uint(ck) % 32))
	if uint32(bd) <= uint32(cl) {
		U = z
		A = S
		goto c
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[111]))))
	gR = *(*int32)(unsafe.Add(a, _consts[8]))
	T = cl
at:
	cm = int32(uint32(T) >> 1)
	au = gR + cm&2147483392 + cm&224
	lc = *(*int64)(unsafe.Add(a, uint32(au)))
	ce = -1
	cn = T & -64
	co = bd - cn
	if uint32(co) < 64 {
		goto au
	}
	gc = ce
av:
	ld = *(*int64)(unsafe.Add(a, uint32(gQ<<3+33726320+int32(uint32(T-cj<<9&268434944)>>3)&536870904)))
	gd = gc & (int64(-1) << (uint(base.I64_extend_i32_u(T)) % 64)) & ld
	*(*int64)(unsafe.Add(a, uint32(au))) = lc | gd
	le = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = le | gd
	cp = cn + 64
	if uint32(cp) < uint32(bd) {
		T = cp
		goto at
	}
	U = z
	A = S
	goto c
au:
	gc = ce<<(uint(base.I64_extend_i32_u(co))%64) ^ ce
	goto av
u:
	D = int32(uint32(aw) >> 10)
	aF = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aF) <= uint32(D) {
		goto a
	}
	gX = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = (aF - D) & 3
	if bi == gX {
		bj = D
		goto aw
	}
	cL = 2
	aG = D << (uint(cL) % 32)
	cM = bi << (uint(cL) % 32)
ax:
	cN = 3
	*(*int64)(unsafe.Add(a, uint32(Z+aG&536870880<<(uint(cN)%32)+aG&28<<(uint(cN)%32)+8))) = 0
	cO = cM + -4
	if cO != 0 {
		aG = aG + 4
		cM = cO
		goto ax
	}
	bj = D + bi
aw:
	if 4294967292 < uint32(D-aF) {
		goto a
	}
	s = bj << 2
	cP = aF - bj
ay:
	aH = 536870880
	p = 3
	aI = 28
	aa = 8
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(Z+s&aH<<(uint(p)%32)+s&aI<<(uint(p)%32)+aa))) = a6
	cQ = s + 4
	*(*int64)(unsafe.Add(a, uint32(Z+cQ&aH<<(uint(p)%32)+cQ&aI<<(uint(p)%32)+aa))) = a6
	cR = s + aa
	*(*int64)(unsafe.Add(a, uint32(Z+cR&aH<<(uint(p)%32)+cR&aI<<(uint(p)%32)+aa))) = a6
	cS = s + 12
	*(*int64)(unsafe.Add(a, uint32(Z+cS&aH<<(uint(p)%32)+cS&aI<<(uint(p)%32)+aa))) = a6
	cT = cP + -4
	if cT != 0 {
		s = s + 16
		cP = cT
		goto ay
	}
	goto a
ag:
	aK = base.I32_trunc_sat_f64_s(a8)
	if aK != 0 {
		goto az
	}
	if ab != 4 {
		goto i
	}
az:
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab&-129 != 67 {
		goto aA
	}
	if uint32(aK) < uint32(c0) {
		goto i
	}
aA:
	if aK < 1 {
		goto aB
	}
	if !(uint32(aK) < uint32(c0)) {
	}
aB:
	g6 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[112]))
	bm = *(*int32)(unsafe.Add(a, _consts[113]))
	if bm != 16 {
		goto aC
	}
	ac = bl << 4
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114]))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115]))) = ab
	lN = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[116]))) = a8
	*(*int32)(unsafe.Add(a, _consts[112])) = (bl + 1) & 15
	Fn1998(m, lN, g8)
	a = m.M
	goto x
i:
	goto x
aC:
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bm + 1
	bn = (bl + bm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114]))) = g9
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[115]))) = ab
	*(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[116]))) = a8
	goto i
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	gf = int64(uint64(ao)>>43) & 255
	goto ak
al:
	aM = base.I32_trunc_sat_f64_s(a9)
	if aM != 0 {
		goto aD
	}
	if E != 4 {
		goto j
	}
aD:
	c6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if E&-129 != 67 {
		goto aE
	}
	if uint32(aM) < uint32(c6) {
		goto j
	}
aE:
	if aM < 1 {
		goto aF
	}
	if !(uint32(aM) < uint32(c6)) {
	}
aF:
	hd = 0
	bq = *(*int32)(unsafe.Add(a, _consts[112]))
	br = *(*int32)(unsafe.Add(a, _consts[113]))
	if br != 16 {
		goto aG
	}
	ad = bq << 4
	he = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115]))) = E
	lO = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[116]))) = a9
	*(*int32)(unsafe.Add(a, _consts[112])) = (bq + 1) & 15
	Fn1998(m, lO, hf)
	a = m.M
	goto z
j:
	goto z
aG:
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = br + 1
	bs = (bq + br) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114]))) = hg
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[115]))) = E
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[116]))) = a9
	goto j
ao:
	bw = base.I32_trunc_sat_f64_s(ba)
	if bw != 0 {
		goto aH
	}
aI:
	goto A
aH:
	hp = *(*int32)(unsafe.Add(a, _consts[7]))
	if bw < 1 {
		goto aJ
	}
	if !(uint32(bw) < uint32(hp)) {
	}
aJ:
	hq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[112]))
	by = *(*int32)(unsafe.Add(a, _consts[113]))
	if by == 16 {
		ae = bx << 4
		hr = 0
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[114]))) = hr
		hs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115])))
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115]))) = bv
		lP = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[116])))
		*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[116]))) = ba
		*(*int32)(unsafe.Add(a, _consts[112])) = (bx + 1) & 15
		Fn1998(m, lP, hs)
		a = m.M
		goto A
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = by + 1
	bz = (bx + by) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[114]))) = ht
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[115]))) = bv
	*(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[116]))) = ba
	goto aI
aK:
	hE = 0
	bb = *(*float64)(unsafe.Add(a, _consts[26]))
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	hF = *(*int32)(unsafe.Add(a, _consts[90]))
	if hF != 0 {
		goto aL
	}
	Fn1998(m, bb, ag)
	a = m.M
C:
	hK = 0
	bc = *(*float64)(unsafe.Add(a, _consts[11]))
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	hL = *(*int32)(unsafe.Add(a, _consts[90]))
	if hL != 0 {
		goto aM
	}
	Fn1998(m, bc, ai)
	a = m.M
D:
	Fn1282(m)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, _consts[99]))
	if dl < 1 {
		goto aN
	}
	hQ = 0
	dm = dl + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = dm
	hR = *(*int32)(unsafe.Add(a, _consts[110]))
	dn = hR + dm<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	Fn1997(m, hS, hT)
	a = m.M
	goto E
aO:
	m.G0 = af + 16
	goto aK
ar:
	hB = 0
	dg = *(*int32)(unsafe.Add(a, _consts[113]))
	if dg == hB {
		goto aO
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dg + -1
	dh = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (dh + 1) & 15
	di = dh << 4
	lQ = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[116])))
	hD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[115])))
	Fn1998(m, lQ, hD)
	a = m.M
	goto B
aL:
	aO = base.I32_trunc_sat_f64_s(bb)
	if aO != 0 {
		goto aP
	}
	if ag != 4 {
		goto k
	}
aP:
	dj = *(*int32)(unsafe.Add(a, _consts[7]))
	if ag&-129 != 67 {
		goto aQ
	}
	if uint32(aO) < uint32(dj) {
		goto k
	}
aQ:
	if aO < 1 {
		goto aR
	}
	if !(uint32(aO) < uint32(dj)) {
	}
aR:
	hG = 0
	bA = *(*int32)(unsafe.Add(a, _consts[112]))
	bB = *(*int32)(unsafe.Add(a, _consts[113]))
	if bB != 16 {
		goto aS
	}
	ah = bA << 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115]))) = ag
	lR = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[116]))) = bb
	*(*int32)(unsafe.Add(a, _consts[112])) = (bA + 1) & 15
	Fn1998(m, lR, hI)
	a = m.M
	goto C
k:
	goto C
aS:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115]))) = ag
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[116]))) = bb
	goto k
aM:
	aP = base.I32_trunc_sat_f64_s(bc)
	if aP != 0 {
		goto aT
	}
	if ai != 4 {
		goto l
	}
aT:
	dk = *(*int32)(unsafe.Add(a, _consts[7]))
	if ai&-129 != 67 {
		goto aU
	}
	if uint32(aP) < uint32(dk) {
		goto l
	}
aU:
	if aP < 1 {
		goto aV
	}
	if !(uint32(aP) < uint32(dk)) {
	}
aV:
	hM = 0
	bD = *(*int32)(unsafe.Add(a, _consts[112]))
	bE = *(*int32)(unsafe.Add(a, _consts[113]))
	if bE != 16 {
		goto aW
	}
	aj = bD << 4
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[115]))) = ai
	lS = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[116]))) = bc
	*(*int32)(unsafe.Add(a, _consts[112])) = (bD + 1) & 15
	Fn1998(m, lS, hO)
	a = m.M
	goto D
l:
	goto D
aW:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[114]))) = hP
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[115]))) = ai
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[116]))) = bc
	goto l
aX:
	if l0 == 0 {
		goto aY
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[7]))
	dr = 9
	ds = int32(uint32(hY) >> (uint(dr) % 32))
	dt = ds & 8388600
	hZ = *(*int32)(unsafe.Add(a, _consts[89]))
	bG = int32(uint32(hZ) >> (uint(dr) % 32))
	if uint32(bG) <= uint32(dt) {
		goto F
	}
	aQ = dt
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[9]))
	lh = *(*int64)(unsafe.Add(a, uint32(h0+aQ)))
	if lh == 0 {
		goto G
	}
	bH = 0
a0:
	ak = bH | aQ
	if uint32(ak) < uint32(ds) {
		goto d
	}
	if uint32(bG) <= uint32(ak) {
		goto d
	}
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[9]))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+ak))))
	if h3 == h1 {
		goto d
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = h4
	Fn2051(m, ak)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, _consts[99]))
	if du < 1 {
		goto a1
	}
	h5 = 0
	dv = du + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = dv
	h6 = *(*int32)(unsafe.Add(a, _consts[110]))
	dw = h6 + dv<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn1997(m, h7, h8)
	a = m.M
	goto H
aN:
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[113]))
	if do == hU {
		goto aX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = do + -1
	dp = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (dp + 1) & 15
	dq = dp << 4
	lT = *(*float64)(unsafe.Add(a, uint32(dq)+uint32(_consts[116])))
	hW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[115])))
	Fn1998(m, lT, hW)
	a = m.M
	goto E
b:
	ga = 0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[118])) = lM
	base.MemoryFill(m, int32(33808640), ga, int32(672))
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = ga
	goto t
I:
	k8 = 0
	lL = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[91])) = lL + gC
	*(*int32)(unsafe.Add(a, _consts[119])) = k8
	f4 = *(*int32)(unsafe.Add(a, _consts[89]))
	f5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(f4) <= uint32(f5) {
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[120]))
	cb = f4
	cc = k9
a2:
	f6 = int32(uint32(cb)>>13) + -1
	gD = int64(1) << (uint(base.I64_extend_i32_u(f6)) % 64)
	f7 = int32(uint32(f6)>>3) & 536870904
	gE = *(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[121])))
	if gD&gE == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[121]))) = gE & (gD ^ -1)
	if cc != 0 {
		goto a3
	}
	f9 = 0
a4:
	cd = cb + -8192
	*(*int32)(unsafe.Add(a, _consts[89])) = cd
	if uint32(f5) < uint32(cd) {
		cb = cd
		cc = f9
		goto a2
	}
	goto b
a5:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gC = lK
	goto I
aY:
	jr = 0
	js = *(*int32)(unsafe.Add(a, _consts[55]))
	jt = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn2034(m, js, jt)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn2018(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn2018(m, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn2018(m, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn2038(m, jx)
	a = m.M
	Fn529(m)
	a = m.M
	jy = m.G0
	f = jy - 32
	m.G0 = f
	jz = Fn2042(m)
	a = m.M
	jA = Fn1284(m)
	a = m.M
	if jz|jA == 0 {
		goto J
	}
m:
	ey = *(*int32)(unsafe.Add(a, _consts[99]))
	if ey < 1 {
		goto a6
	}
	jB = 0
	ez = ey + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = ez
	jC = *(*int32)(unsafe.Add(a, _consts[110]))
	eA = jC + ez<<3
	jD = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Fn1997(m, jD, jE)
	a = m.M
	goto m
a7:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[55]))
	ii = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn2034(m, ih, ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn2018(m, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn2018(m, ik)
	a = m.M
	il = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn2018(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn2038(m, im)
	a = m.M
	Fn529(m)
	a = m.M
	in = m.G0
	e = in - 32
	m.G0 = e
	io = Fn2042(m)
	a = m.M
	ip = Fn1284(m)
	a = m.M
	if io|ip == 0 {
		goto K
	}
n:
	dC = *(*int32)(unsafe.Add(a, _consts[99]))
	if dC < 1 {
		goto a8
	}
	iq = 0
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = dD
	ir = *(*int32)(unsafe.Add(a, _consts[110]))
	dE = ir + dD<<3
	is = *(*int32)(unsafe.Add(a, uint32(dE)))
	it = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Fn1997(m, is, it)
	a = m.M
	goto n
F:
	goto a7
G:
	dB = aQ + 8
	if uint32(dB) < uint32(bG) {
		aQ = dB
		goto aZ
	}
	goto F
d:
	dA = bH + 1
	if dA != 8 {
		bH = dA
		goto a0
	}
	goto G
a9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[9]))
	ie = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*uint8)(unsafe.Add(a, uint32(id+ak))) = uint8(ie)
	goto d
a1:
	h9 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[113]))
	if dx == h9 {
		goto a9
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dx + -1
	dy = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (dy + 1) & 15
	dz = dy << 4
	lU = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[116])))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[115])))
	Fn1998(m, lU, ib)
	a = m.M
	goto H
o:
	dM = *(*int32)(unsafe.Add(a, _consts[99]))
	if dM < 1 {
		goto ba
	}
	iD = 0
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = dN
	iE = *(*int32)(unsafe.Add(a, _consts[110]))
	dO = iE + dN<<3
	iF = *(*int32)(unsafe.Add(a, uint32(dO)))
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Fn1997(m, iF, iG)
	a = m.M
	goto o
K:
	Fn2043(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[100]))
	if dI < 1 {
		goto bb
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[126]))
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = iz
	dJ = dI
bc:
	iB = *(*int32)(unsafe.Add(a, uint32(bI)))
	dK = iA + iB
	P = *(*int64)(unsafe.Add(a, uint32(dK)))
	if 18444492273895866367 < uint64(P) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
L:
	li = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = lj
	iC = Fn2041(m, e)
	a = m.M
	if iC != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(dK))) = -2251799813685248
be:
	dL = dJ + -1
	if dL != 0 {
		bI = bI + 4
		dJ = dL
		goto bc
	}
bb:
	Fn2046(m)
	a = m.M
	Fn1285(m)
	a = m.M
	m.G0 = e + 32
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, _consts[113]))
	if dF != 0 {
		goto bf
	}
	iu = Fn2042(m)
	a = m.M
	iv = Fn1284(m)
	a = m.M
	if iu|iv == 0 {
		goto K
	}
	goto n
bf:
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dF + -1
	dG = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (dG + 1) & 15
	dH = dG << 4
	lV = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[116])))
	ix = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[115])))
	Fn1998(m, lV, ix)
	a = m.M
	goto n
bd:
	if P&4398046511104 != 0 {
		Fn1964(m, e+16, P)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
bg:
	Fn532(m)
	a = m.M
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	iK = *(*int32)(unsafe.Add(a, _consts[119]))
	if iK < 1 {
		gC = cf
		goto I
	}
	dS = 0
	bJ = dS
	dT = dS
bh:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[53]))
	iN = *(*int32)(unsafe.Add(a, _consts[127]))
	d = *(*int32)(unsafe.Add(a, uint32(iN+bJ)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iM+d))))
	switch iO + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
M:
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[54]))
	ew = jn + d*12
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+2)))
	jp = jo & 254
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(jp)
	ex = dT + 1
	jq = *(*int32)(unsafe.Add(a, _consts[119]))
	if jq <= ex {
		goto a5
	}
	bJ = bJ + 4
	dT = ex
	goto bh
ba:
	iH = 0
	dP = *(*int32)(unsafe.Add(a, _consts[113]))
	if dP == iH {
		goto bg
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = dP + -1
	dQ = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (dQ + 1) & 15
	dR = dQ << 4
	lW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[116])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[115])))
	Fn1998(m, lW, iJ)
	a = m.M
	goto o
bj:
	em = 8
	en = b + em
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[8]))
	H = i9 + d<<(uint(em)%32)&134217472
	gk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	gl = gk & 1
	ja = *(*int32)(unsafe.Add(a, _consts[54]))
	eo = ja + d*12
	h = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if base.I32_wrap_i64(gl) != 0 {
		goto bk
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lo + base.I64_extend_i32_u(h)<<13
N:
	goto M
bi:
	dU = 1
	dV = b + 8
	iP = 0
	dW = *(*int32)(unsafe.Add(a, _consts[54]))
	g = dW + d*12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[128]))))
	dX = k << 3
	if uint32(dU) < uint32(dX) {
		goto bl
	}
	dY = dU
bm:
	iQ = *(*int32)(unsafe.Add(a, _consts[8]))
	gg = int64(*(*uint16)(unsafe.Add(a, uint32(g))))
	dZ = iP
	F = iQ + d<<8
	d0 = dY
bn:
	lk = *(*int64)(unsafe.Add(a, uint32(F)))
	d1 = F + 16
	gh = *(*int64)(unsafe.Add(a, uint32(d1)))
	d2 = F + 8
	gi = *(*int64)(unsafe.Add(a, uint32(d2)))
	ll = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_popcnt(gh&gi)*gg + ll
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	gj = lk & (gi | (gh ^ -1))
	*(*int64)(unsafe.Add(a, uint32(F))) = gj
	*(*int64)(unsafe.Add(a, uint32(d1))) = 0
	aS = dZ + base.I32_wrap_i64(base.I64_popcnt(gj))
	d3 = d0 + -1
	if d3 != 0 {
		dZ = aS
		F = F + 32
		d0 = d3
		goto bn
	}
	if aS != 0 {
		goto bo
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iR&4 == 0 {
		goto p
	}
	d4 = aR << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[129])))
	if d5 == 0 {
		goto p
	}
	d6 = d5 + -1
	if d6 != d {
		goto bp
	}
	eb = d4 + 33809312
bq:
	iS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = iS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
p:
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bK)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bK)
	ec = 3
	ed = k & ec
	if uint32((k+-1)&255) < uint32(ec) {
		ee = bK
		goto br
	}
	G = 0
bs:
	aT = 0
	iT = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(iT+d+G))) = uint8(aT)
	iU = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(iU+d+G+1))) = uint8(aT)
	iV = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(iV+d+G+2))) = uint8(aT)
	iW = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(iW+d+G+3))) = uint8(aT)
	bL = G + 4
	if k&252 != bL {
		G = bL
		goto bs
	}
	if ed == 0 {
		goto bt
	}
	ee = bL
br:
	ef = ed
	bM = ee + d
bu:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(iY+bM))) = uint8(iX)
	eg = ef + -1
	if eg != 0 {
		ef = eg
		bM = bM + 1
		goto bu
	}
bt:
	if 15 <= uint32((k+-2)&255) {
		goto O
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))))
	if 7 < uint32(bN) {
		goto O
	}
	iZ = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(k<<5+bN<<2)+uint32(_consts[131]))) = d
bv:
	goto M
bl:
	dY = dX
	goto bm
e:
	goto bv
bo:
	i4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(i4)
	ln = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ln + base.I64_extend_i32_u(aS)*gg
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[132]))))
	if uint32(i5) <= uint32(aS) {
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ek&4 != 0 {
		goto e
	}
	el = aR << 2
	i6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i6
	i7 = ek | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[129]))) = d + 1
	goto e
bp:
	d7 = d6
bw:
	d8 = dW + d7*12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if d9 == 0 {
		goto p
	}
	ea = d9 + -1
	if ea != d {
		d7 = ea
		goto bw
	}
	eb = d8 + 8
	goto bq
O:
	t = d
	eh = k
bx:
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(i1+t))) = uint8(i0)
	ei = int32(uint32(t)>>3) & 536870904
	lm = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[121]))) = int64(1)<<(uint(base.I64_extend_i32_u(t))%64) | lm
	i2 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = i2 + 1
	i3 = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(i3) <= uint32(t) {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = t
by:
	ej = eh + -1
	if ej != 0 {
		t = t + 1
		eh = ej
		goto bx
	}
	goto e
bk:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gk & -2
	gm = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if base.I32_wrap_i64(gm)&1 != 0 {
		goto bz
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(eo)+2)) = uint8(bO)
	lp = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = lp & -2
	if h == bO {
		goto f
	}
	ep = h & 3
	if uint32(h) < 4 {
		eq = bO
		goto bA
	}
	I = 0
bB:
	aU = 0
	jb = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(jb+d+I))) = uint8(aU)
	jc = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(jc+d+I+1))) = uint8(aU)
	jd = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(jd+d+I+2))) = uint8(aU)
	je = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(je+d+I+3))) = uint8(aU)
	bP = I + 4
	if h&-4 != bP {
		I = bP
		goto bB
	}
	if ep == 0 {
		goto bC
	}
	eq = bP
bA:
	bQ = eq + d
	er = ep
bD:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(jg+bQ))) = uint8(jf)
	es = er + -1
	if es != 0 {
		bQ = bQ + 1
		er = es
		goto bD
	}
bC:
	if 15 <= uint32(h+-2) {
		goto P
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))))
	if 7 < uint32(bR) {
		goto P
	}
	jh = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(h<<5+bR<<2)+uint32(_consts[131]))) = d
	goto N
f:
	goto N
bz:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gm & -2
	lr = *(*int64)(unsafe.Add(a, uint32(b)))
	gn = base.I64_extend_i32_u(h) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lr + gn
	if gl == 0 {
		goto f
	}
	ls = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(en))) = ls + gn
	goto f
P:
	u = d
	et = h
bE:
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(jj+u))) = uint8(ji)
	eu = int32(uint32(u)>>3) & 536870904
	lq = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[121]))) = int64(1)<<(uint(base.I64_extend_i32_u(u))%64) | lq
	jk = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = jk + 1
	jl = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(jl) <= uint32(u) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = u
bF:
	ev = et + -1
	if ev != 0 {
		u = u + 1
		et = ev
		goto bE
	}
	goto f
q:
	eI = *(*int32)(unsafe.Add(a, _consts[99]))
	if eI < 1 {
		goto bG
	}
	jO = 0
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, _consts[99])) = eJ
	jP = *(*int32)(unsafe.Add(a, _consts[110]))
	eK = jP + eJ<<3
	jQ = *(*int32)(unsafe.Add(a, uint32(eK)))
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	Fn1997(m, jQ, jR)
	a = m.M
	goto q
J:
	Fn2043(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[100]))
	if eE < 1 {
		goto bH
	}
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[126]))
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = jK
	eF = eE
bI:
	jM = *(*int32)(unsafe.Add(a, uint32(bS)))
	eG = jL + jM
	Q = *(*int64)(unsafe.Add(a, uint32(eG)))
	if 18444492273895866367 < uint64(Q) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
Q:
	lt = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = lu
	jN = Fn2041(m, f)
	a = m.M
	if jN != 0 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(eG))) = -2251799813685248
bK:
	eH = eF + -1
	if eH != 0 {
		bS = bS + 4
		eF = eH
		goto bI
	}
bH:
	Fn2046(m)
	a = m.M
	Fn1285(m)
	a = m.M
	m.G0 = f + 32
	goto q
a6:
	eB = *(*int32)(unsafe.Add(a, _consts[113]))
	if eB != 0 {
		goto bL
	}
	jF = Fn2042(m)
	a = m.M
	jG = Fn1284(m)
	a = m.M
	if jF|jG == 0 {
		goto J
	}
	goto m
bL:
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = eB + -1
	eC = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (eC + 1) & 15
	eD = eC << 4
	lX = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[116])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[115])))
	Fn1998(m, lX, jI)
	a = m.M
	goto m
bJ:
	if Q&4398046511104 != 0 {
		Fn1964(m, f+16, Q)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto Q
bM:
	Fn532(m)
	a = m.M
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	aV = *(*int32)(unsafe.Add(a, _consts[119]))
	if aV < 1 {
		goto R
	}
	eO = aV & 3
	jV = 0
	eP = *(*int32)(unsafe.Add(a, _consts[127]))
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(aV) < 4 {
		eW = jV
		goto bN
	}
	J = eP
	eQ = 0
bO:
	jW = *(*int32)(unsafe.Add(a, uint32(J)))
	am = 12
	eR = al + jW*am
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+2)))
	aW = 254
	jY = jX & aW
	*(*uint8)(unsafe.Add(a, uint32(eR)+2)) = uint8(jY)
	eS = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(J+eS)))
	eT = al + jZ*am
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+2)))
	j1 = j0 & aW
	*(*uint8)(unsafe.Add(a, uint32(eT)+2)) = uint8(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	eU = al + j2*am
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+2)))
	j4 = j3 & aW
	*(*uint8)(unsafe.Add(a, uint32(eU)+2)) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(J+am)))
	eV = al + j5*am
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+2)))
	j7 = j6 & aW
	*(*uint8)(unsafe.Add(a, uint32(eV)+2)) = uint8(j7)
	bT = eQ + eS
	if aV&2147483644 != bT {
		J = J + 16
		eQ = bT
		goto bO
	}
	if eO == 0 {
		goto R
	}
	eW = bT
bN:
	bU = eP + eW<<2
	eX = eO
bP:
	j8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	eY = al + j8*12
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+2)))
	ka = j9 & 254
	*(*uint8)(unsafe.Add(a, uint32(eY)+2)) = uint8(ka)
	eZ = eX + -1
	if eZ != 0 {
		bU = bU + 4
		eX = eZ
		goto bP
	}
R:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = e0
	kb = *(*int32)(unsafe.Add(a, _consts[54]))
	bV = e0
bQ:
	e1 = bV << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[129])))
	if e2 == 0 {
		goto bR
	}
	e3 = e2
bS:
	e4 = kb + e3*12
	e5 = e4 + -10
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	kd = kc & 251
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(kd)
	e6 = *(*int32)(unsafe.Add(a, uint32(e4+-4)))
	if e6 != 0 {
		e3 = e6
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[129]))) = 0
	e7 = bV + 1
	if e7 != 56 {
		bV = e7
		goto bQ
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	e8 = 13
	bW = int32(uint32(kf) >> (uint(e8) % 32))
	kg = *(*int32)(unsafe.Add(a, _consts[89]))
	e9 = int32(uint32(kg) >> (uint(e8) % 32))
	if uint32(e9) <= uint32(bW) {
		ap = 0
		goto bT
	}
	c = bW
	bX = bW*12 | 2
bU:
	kh = *(*int32)(unsafe.Add(a, _consts[53]))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh+c))))
	switch ki + -1 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
r:
	fM = c + 1
	if e9 != fM {
		c = fM
		bX = bX + 12
		goto bU
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)))
	ap = lE
bT:
	kS = 0
	*(*int64)(unsafe.Add(a, _consts[134])) = ap
	fN = 16
	b6 = b + fN
	kT = m.G0
	a1 = kT - fN
	m.G0 = a1
	kU = *(*int32)(unsafe.Add(a, _consts[135]))
	fO = Fn544(m, kU, 1, a1+8)
	a = m.M
	if fO == kS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = fO
bY:
	m.G0 = a1 + 16
	lG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kW = base.I32_div_s(kV, int32(1000000))
	a7 = base.I64_div_s(lG*1000+base.I64_extend_i32_s(kW), int64(125))
	a2 = base.I32_wrap_i64(a7) & 7 << 3
	lH = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	if a7 != lH {
		goto bZ
	}
	lI = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[138])))
	if uint64(lI) <= uint64(ap) {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[138]))) = ap
b0:
	kX = 0
	*(*int64)(unsafe.Add(a, _consts[139])) = a7
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[137]))) = a7
	*(*int64)(unsafe.Add(a, _consts[140])) = ap
	kY = *(*int32)(unsafe.Add(a, _consts[89]))
	fP = *(*int32)(unsafe.Add(a, _consts[7]))
	fQ = int32(uint32(kY-fP)>>9) + 1
	if fQ == kX {
		goto b1
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[9]))
	base.MemoryFill(m, k0+int32(uint32(fP)>>9), kZ, fQ)
b1:
	x = 2
b2:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[130]))))
	if fR == 0 {
		goto b3
	}
	fS = fR
b4:
	fT = fS + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[130]))) = uint8(fT)
	k1 = *(*int32)(unsafe.Add(a, uint32(x<<5+33808096+fT&255<<2)))
	b7 = 0
b5:
	an = k1 + b7
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(an+k3))) = uint8(k2)
	fU = int32(uint32(an)>>3) & 536870904
	lJ = *(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[121]))) = int64(1)<<(uint(base.I64_extend_i32_u(an))%64) | lJ
	k4 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(k5) <= uint32(an) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = an
b6:
	fV = b7 + 1
	if x != fV {
		b7 = fV
		goto b5
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[130]))))
	if fW != 0 {
		fS = fW
		goto b4
	}
b3:
	fX = x + 1
	if fX != 17 {
		x = fX
		goto b2
	}
	k6 = 0
	fY = *(*int32)(unsafe.Add(a, _consts[89]))
	fZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(fY) <= uint32(fZ) {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[120]))
	b8 = fY
	b9 = k7
b7:
	f0 = int32(uint32(b8)>>13) + -1
	gA = int64(1) << (uint(base.I64_extend_i32_u(f0)) % 64)
	f1 = int32(uint32(f0)>>3) & 536870904
	gB = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[121])))
	if gA&gB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[121]))) = gB & (gA ^ -1)
	if b9 != 0 {
		goto b8
	}
	f3 = 0
b9:
	ca = b8 + -8192
	*(*int32)(unsafe.Add(a, _consts[89])) = ca
	if uint32(ca) <= uint32(fZ) {
		goto b
	}
	b8 = ca
	b9 = f3
	goto b7
bG:
	jS = 0
	eL = *(*int32)(unsafe.Add(a, _consts[113]))
	if eL == jS {
		goto bM
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = eL + -1
	eM = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = (eM + 1) & 15
	eN = eM << 4
	lY = *(*float64)(unsafe.Add(a, uint32(eN)+uint32(_consts[116])))
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[115])))
	Fn1998(m, lY, jU)
	a = m.M
	goto q
bW:
	kE = 0
	fC = 8
	fD = b + fC
	kF = *(*int32)(unsafe.Add(a, _consts[8]))
	N = kF + c<<(uint(fC)%32)&134217472
	gu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	kG = *(*int32)(unsafe.Add(a, _consts[54]))
	fE = kG + c*12
	j = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gu & -2
	gv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if base.I32_wrap_i64(gv)&1 != 0 {
		goto ca
	}
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(fE)+2)) = uint8(b2)
	lA = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = lA & -2
	if j == b2 {
		goto g
	}
	fF = j & 3
	if uint32(j) < 4 {
		fG = b2
		goto cb
	}
	O = 0
cc:
	a0 = 0
	kH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kH+c+O))) = uint8(a0)
	kI = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kI+c+O+1))) = uint8(a0)
	kJ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kJ+c+O+2))) = uint8(a0)
	kK = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kK+c+O+3))) = uint8(a0)
	b3 = O + 4
	if j&-4 != b3 {
		O = b3
		goto cc
	}
	if fF == 0 {
		goto cd
	}
	fG = b3
cb:
	b4 = fG + c
	fH = fF
ce:
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kM+b4))) = uint8(kL)
	fI = fH + -1
	if fI != 0 {
		b4 = b4 + 1
		fH = fI
		goto ce
	}
cd:
	if 15 <= uint32(j+-2) {
		goto S
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))))
	if 7 < uint32(b5) {
		goto S
	}
	kN = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = uint8(kN)
	*(*int32)(unsafe.Add(a, uint32(j<<5+b5<<2)+uint32(_consts[131]))) = c
cf:
	goto r
bV:
	kj = *(*int32)(unsafe.Add(a, _consts[54]))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+bX))))
	if kk&8 != 0 {
		goto r
	}
	kl = 0
	fa = b + 8
	fb = *(*int32)(unsafe.Add(a, _consts[54]))
	i = fb + c*12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[128]))))
	fc = l << 3
	fd = 1
	if uint32(fd) < uint32(fc) {
		goto cg
	}
	fe = fd
ch:
	km = *(*int32)(unsafe.Add(a, _consts[8]))
	gq = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	ff = kl
	K = km + c<<8
	fg = fe
ci:
	lv = *(*int64)(unsafe.Add(a, uint32(K)))
	fh = K + 16
	lw = *(*int64)(unsafe.Add(a, uint32(fh)))
	fi = K + 8
	gr = *(*int64)(unsafe.Add(a, uint32(fi)))
	lx = *(*int64)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(fa))) = base.I64_popcnt(lw&gr)*gq + lx
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(fi))) = gs
	gt = lv & (gr | gs)
	*(*int64)(unsafe.Add(a, uint32(K))) = gt
	*(*int64)(unsafe.Add(a, uint32(fh))) = 0
	aY = ff + base.I32_wrap_i64(base.I64_popcnt(gt))
	fj = fg + -1
	if fj != 0 {
		ff = aY
		K = K + 32
		fg = fj
		goto ci
	}
	if aY != 0 {
		goto cj
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if kn&4 == 0 {
		goto s
	}
	fk = aX << 2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[129])))
	if fl == 0 {
		goto s
	}
	fm = fl + -1
	if fm != c {
		goto ck
	}
	fr = fk + 33809312
cl:
	ko = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ko
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
s:
	bY = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bY)
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bY)
	fs = 3
	ft = l & fs
	if uint32((l+-1)&255) < uint32(fs) {
		fu = bY
		goto cm
	}
	L = 0
cn:
	aZ = 0
	kp = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kp+c+L))) = uint8(aZ)
	kq = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kq+c+L+1))) = uint8(aZ)
	kr = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kr+c+L+2))) = uint8(aZ)
	ks = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(ks+c+L+3))) = uint8(aZ)
	bZ = L + 4
	if l&252 != bZ {
		L = bZ
		goto cn
	}
	if ft == 0 {
		goto co
	}
	fu = bZ
cm:
	fv = ft
	b0 = fu + c
cp:
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(ku+b0))) = uint8(kt)
	fw = fv + -1
	if fw != 0 {
		fv = fw
		b0 = b0 + 1
		goto cp
	}
co:
	if 15 <= uint32((l+-2)&255) {
		goto T
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))))
	if 7 < uint32(b1) {
		goto T
	}
	kv = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(l<<5+b1<<2)+uint32(_consts[131]))) = c
cq:
	goto r
cg:
	fe = fc
	goto ch
h:
	goto cq
cj:
	kA = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(kA)
	lz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lz + base.I64_extend_i32_u(aY)*gq
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[132]))))
	if uint32(kB) <= uint32(aY) {
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fA&4 != 0 {
		goto h
	}
	fB = aX << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kC
	kD = fA | 4
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kD)
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[129]))) = c + 1
	goto h
ck:
	fn = fm
cr:
	fo = fb + fn*12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if fp == 0 {
		goto s
	}
	fq = fp + -1
	if fq != c {
		fn = fq
		goto cr
	}
	fr = fo + 8
	goto cl
T:
	v = c
	fx = l
cs:
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kx+v))) = uint8(kw)
	fy = int32(uint32(v)>>3) & 536870904
	ly = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[121]))) = int64(1)<<(uint(base.I64_extend_i32_u(v))%64) | ly
	ky = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ky + 1
	kz = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(kz) <= uint32(v) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = v
ct:
	fz = fx + -1
	if fz != 0 {
		v = v + 1
		fx = fz
		goto cs
	}
	goto h
g:
	goto cf
ca:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gv & -2
	lC = *(*int64)(unsafe.Add(a, uint32(b)))
	gw = base.I64_extend_i32_u(j) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lC + gw
	if gu&1 == 0 {
		goto g
	}
	lD = *(*int64)(unsafe.Add(a, uint32(fD)))
	*(*int64)(unsafe.Add(a, uint32(fD))) = lD + gw
	goto g
S:
	w = c
	fJ = j
cu:
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(kP+w))) = uint8(kO)
	fK = int32(uint32(w)>>3) & 536870904
	lB = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[121]))) = int64(1)<<(uint(base.I64_extend_i32_u(w))%64) | lB
	kQ = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = kQ + 1
	kR = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(kR) <= uint32(w) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = w
cv:
	fL = fJ + -1
	if fL != 0 {
		w = w + 1
		fJ = fL
		goto cu
	}
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 0
	gx = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	gy = 1000000000
	gz = base.I64_div_u_s(gx, gy)
	*(*int64)(unsafe.Add(a, uint32(b6))) = gz
	lF = gx - gz*gy
	*(*uint32)(unsafe.Add(a, uint32(b6)+8)) = uint32(lF)
	goto bY
b8:
	f2 = b9 + -1
	*(*int32)(unsafe.Add(a, _consts[120])) = f2
	f3 = f2
	goto b9
a3:
	f8 = cc + -1
	*(*int32)(unsafe.Add(a, _consts[120])) = f8
	f9 = f8
	goto a4
}
