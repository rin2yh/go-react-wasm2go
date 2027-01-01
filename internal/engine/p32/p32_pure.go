package p32

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p31"
	"math"
	"unsafe"
)

func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var as, a, at, au, t, D, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, k int32
	var aU, aV, aW, u, E, F, g, G, v, aX, aY, aZ, H, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, I, bg, bh int32
	var bi, bj, bk int32
	var c, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, J, bv, bw, bx, by int64
	var bz, K, bA, bB, bC, bD, L, bE, bF, bG, N, O, bH, bI, bJ, bK int64
	var bL, bM, P, Q, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var R, S, w, x, cf, cg, ch, ci, y, cj, ck, cl, cm, cn, T, U int64
	var co, cp, V, W, h, cq, z, X, cr, cs, n, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, f, cK, cL, cM int64
	var cN, Y, cO, cP, cQ, l, cR, cS, Z, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, A, c1, c2, aa, ab, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var ac, ad, ae, af, B, dd, de, df, dg, dh, ag int64
	var d, di, ah, ai, dj, aj, ak, j, dk, dl, al, dm, o, dn, i, am float64
	var p, an, q, r, ao, C, s, ap, e, aq, ar float64
	as = m.G0
	a = as - 3216
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto k
	}
	at = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(at-(a+1152)) < 131073 {
		goto k
	}
	Fn947(m, a+1152)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bm
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	D = t + l1
	d = float64(0)
l:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bo
	Fn2675(m, a+1104, a+928, 96888, 1184696)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bu
	Fn2675(m, a+3200, a+912, 91648, 1184768)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = di
	J = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = J
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	by = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	Fn1729(m, a+3200, a+896, a+880, a+864)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(K+-1) {
		goto u
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto m
	}
	e = d
b:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = B
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dd
	if 1 < uint64(B+-1) {
		goto v
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		d = e
		goto l
	}
e:
	dg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dh
	Fn669(m, a+3200, l1, a)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
w:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(b, uint32(l0))) = ag
	m.G0 = a + 3216
	return
a:
	return
m:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bD
	Fn2675(m, a+3200, a+832, 71464, 1184840)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = L
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bE
	if L != 1 {
		e = d
		goto b
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.F64_ne(dj, float64(8)) != 0 {
		e = d
		goto b
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bG
	Fn2675(m, a+3200, a+816, 73776, 1184912)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = N
	aB = Fn2656(m, a+800, 93920, 2)
	b = m.M
	if aB != 0 {
		goto x
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bI
	aC = Fn2656(m, a+784, 93928, 2)
	b = m.M
	if aC == 0 {
		goto y
	}
x:
	if base.F64_ne(d, float64(0)) != 0 {
		goto z
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bM
	Fn2675(m, a+1072, a+768, 91648, 1184984)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = P
	bN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(b, uint32(l2)))
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bN
	Fn1729(m, a+3200, a+752, a+736, a+720)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bS
	Fn669(m, a+3200, l1, a+704)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto w
u:
	if K == 0 {
		e = d
		goto b
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bB
	ay = Fn2550(m, a+848)
	b = m.M
	if ay == 0 {
		e = d
		goto b
	}
	goto m
y:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bU
	aG = Fn2656(m, a+688, 68472, 1)
	b = m.M
	if aG != 0 {
		goto c
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bW
	aH = Fn2656(m, a+672, 93896, 2)
	b = m.M
	if aH != 0 {
		goto c
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bY
	aI = Fn2656(m, a+656, 93904, 2)
	b = m.M
	if aI != 0 {
		goto c
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b0
	aJ = Fn2656(m, a+640, 93888, 2)
	b = m.M
	if aJ != 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b2
	aK = Fn2656(m, a+624, 93912, 1)
	b = m.M
	if aK == 0 {
		goto A
	}
c:
	e = base.F64_add(d, float64(1))
	goto b
z:
	e = base.F64_add(d, float64(-1))
	goto b
A:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b4
	aL = Fn2656(m, a+608, 88136, 4)
	b = m.M
	if aL == 0 {
		goto B
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b6
	Fn2675(m, a+1088, a+592, 94696, 1188512)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b8
	Fn2675(m, a+1072, a+576, 97048, 1188584)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ca
	Fn76(m, a+3200, l1, a+560)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = d
	goto b
B:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cc
	aP = Fn2656(m, a+544, 88144, 4)
	b = m.M
	if aP == 0 {
		goto C
	}
	cd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ce
	Fn2675(m, a+3200, a+528, 94696, 1188656)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = R
	Fn2675(m, a+3200, a+512, 88144, 1188728)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	Fn76(m, a+3200, l1, a+496)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cg
	Fn2675(m, a+3200, a+480, 93184, 1188800)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ci
	k = a + 1088
f:
	y = *(*int64)(unsafe.Add(b, uint32(k)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = y
	cj = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cj
	if 1 < uint64(y+-1) {
		goto D
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto n
	}
	e = d
	goto b
C:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = da
	I = Fn2656(m, a+80, 88152, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_s(I)
	if I == 0 {
		e = d
		goto b
	}
	db = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dc
	Fn2675(m, a+3200, a+64, 94696, 1189160)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	Fn2675(m, a+3200, a+48, 88152, 1189232)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	Fn76(m, a+3200, l1, a+32)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = d
	goto b
n:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cn
	Fn2675(m, a+3200, a+448, 96888, 1188872)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = T
	co = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cp
	Fn2675(m, a+3200, a+432, 94168, 1188944)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	u = int32(*(*uint8)(unsafe.Add(b, uint32(D)+784)))
	j = *(*float64)(unsafe.Add(b, uint32(D)+776))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = base.I64_extend_i32_u(u) & 255
	E = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if E != 72 {
		goto E
	}
	if u&255 != 1 {
		goto g
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(j)
F:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(j, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	G = base.I32_trunc_sat_f64_u(dk)
	v = t + G
	aX = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(aX) <= uint32(g) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(aY) <= uint32(g) {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(v)+4))
	h = *(*int64)(unsafe.Add(b, uint32(t+aZ+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	n = 1
	o = base.F64_reinterpret_i64(h)
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = o
	f = n
	i = o
H:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = f
	if 1 < uint64(f+-1) {
		goto I
	}
	am = float64(0)
	if base.F64_gt(i, am)|base.F64_lt(i, am) != 1 {
		goto h
	}
	Y = f
	p = i
J:
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) != 1 {
		goto r
	}
	l = Y
	q = p
K:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = l
	if uint64(l+-1) <= 1 {
		Z = l
		r = q
		goto s
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cS
	a8 = Fn2550(m, a+256)
	b = m.M
	if a8 == 0 {
		goto t
	}
	A = l
	C = q
L:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = A
	if uint64(A+-1) <= 1 {
		s = C
		goto i
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c2
	bd = Fn2550(m, a+224)
	b = m.M
	if bd != 0 {
		k = a + 1024
		goto f
	}
M:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	Fn2675(m, a+976, a+144, 91648, 1189088)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c8
	Fn1729(m, a+3200, a+128, a+112, a+96)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = a + 1024
	goto f
D:
	if y == 0 {
		e = d
		goto b
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cl
	aU = Fn2550(m, a+464)
	b = m.M
	if aU == 0 {
		e = d
		goto b
	}
	goto n
j:
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	f = cJ
	i = dn
	goto H
g:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cG
	Fn1730(m, a+3200, a+384, a+368)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cI
	goto j
E:
	if E&-129 != 67 {
		goto g
	}
	if u&255 != 1 {
		goto g
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cA
	Fn1071(m, a+3200, a+416, a+400)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cC
	goto j
o:
	if base.F64_gt(j, float64(0)) != 0 {
		goto N
	}
	F = 0
O:
	g = F
	goto F
N:
	F = -1
	goto O
p:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cw
	Fn1730(m, a+1056, a+352, a+336)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
d:
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(G)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = X
	cr = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cr
	Fn1555(m, a+3200, a+320, g)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	dm = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	n = cs
	o = dm
	goto q
G:
	if h&4398046511104 == 0 {
		goto P
	}
	H = a + 3200
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	dl = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	z = cq
	al = dl
Q:
	if base.I32_wrap_i64(z) != 0 {
		n = z
		o = al
		goto q
	}
	goto d
P:
	z = int64(uint64(h)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto Q
i:
	ap = float64(0)
	if base.F64_gt(s, ap)|base.F64_lt(s, ap) == 1 {
		k = a + 1024
		goto f
	}
	goto M
t:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cU
	a9 = Fn2656(m, a+208, 97104, 4)
	b = m.M
	if a9 != 0 {
		goto R
	}
	s = float64(0)
	goto i
s:
	ao = float64(0)
	if base.F64_gt(r, ao)|base.F64_lt(r, ao) == 1 {
		A = Z
		C = r
		goto L
	}
	goto t
r:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cQ
	a7 = Fn2656(m, a+240, 97088, 5)
	b = m.M
	Z = 2
	r = base.F64_convert_i32_s(a7)
	goto s
S:
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cO
	a6 = Fn2550(m, a+288)
	b = m.M
	if a6 != 0 {
		l = f
		q = i
		goto K
	}
	goto r
h:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cN
	a5 = Fn2656(m, a+272, 97072, 6)
	b = m.M
	Y = 2
	p = base.F64_convert_i32_s(a5)
	goto J
I:
	if f == 0 {
		goto h
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cL
	a4 = Fn2550(m, a+304)
	b = m.M
	if a4 != 0 {
		goto S
	}
	goto h
R:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cW
	Fn2675(m, a+992, a+192, 88040, 1189016)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cY
	Fn1746(m, a+944, a+176)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c0
	bc = Fn2656(m, a+160, 88080, 10)
	b = m.M
	s = base.F64_convert_i32_s(bc)
	goto i
v:
	if B == 0 {
		goto e
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = df
	bj = Fn2550(m, a+16)
	b = m.M
	if bj != 0 {
		d = e
		goto l
	}
	goto e
	goto e
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var o, bM, b, Y, u, j, v, w, Z, bN, bO, aa, ab, K, x, bP int32
	var bQ, bR, bS, c, bT, y, ac, ad, bU, ae, bV, af, ag, bW, k, h int32
	var bX, ah, bY, ai, aj, bZ, b0, b1, ak, b2, al, am, b3, b4, b5, an int32
	var b6, ao, ap, b7, b8, b9, aq, ca, ar, as, cb, cc, cd, at, ce, au int32
	var av, cf, cg, ch, aw, ci, ax, ay, cj, ck, cl, az, cm, aA, aB, cn int32
	var co, cp, aC, cq, L, z, cr, aD, cs, aE, aF, ct, cu, cv, aG, aH int32
	var cw, cx, aI, N, O, p, aJ, cy, cz, aK, cA, aL, cB, aM, aN, e int32
	var g, f, d, aO, cC, cD, A, aP, cE, aQ, aR, cF, aS, aT, P, B int32
	var cG, cH, cI, cJ, C, cK, cL, D, aU, aV, aW, n, cM, cN, aX, cO int32
	var cP, l, cQ, q, Q, aY, R, cR, cS, cT, S, T, U, cU, cV, aZ int32
	var a0, cW, cX, cY, a1, cZ, a2, a3, c0, c1, c2, c3, a4, a5, V, E int32
	var c4, c5, c6, c7, r, c8, a6, F, a7, a8, c9, a9, da, ba, bb, db int32
	var dc, dd, de, df, bc, dg, bd, dh, be, di, bf, dj, dk, dl, dm, dn int32
	var do, bg, dp, bh, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, bi int32
	var bj, W, bk, bl, dB, X, dC, dD, dE, dF, dG int32
	var i, bm, bn, dH, dI, bo, dJ, dK, bp, dL, dM, bq, dN, dO, br, dP int64
	var dQ, bs, dR, dS, bt, dT, dU, dV, dW, dX, dY, dZ, bu, G, d0, d1 int64
	var bv, bw, bx, by, d2, bz, bA, d3, bB, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, bC, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, s int64
	var bD, ep, eq, er, es, et, eu, bE, bF, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, t, bG, eF, eG, eH, eI, bH, bI, bJ, bK, eJ, eK, eL int64
	var eM, eN, eO, H, eP, eQ, I, eR, eS, J, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, bL, e5, e6, e7, e8, e9 float64
	_, _, _, _, _ = cv, cx, cy, dt, dv
	o = 0
	bM = m.G0
	b = bM - 2960
	m.G0 = b
	Y = -1
	u = o
	j = o
	v = o
	w = o
	Z = o
t:
	if Y == 1 {
		e = u
		g = j
		f = v
		d = w
		aO = Z
		goto l
	}
	if 33030144 <= uint32(b+896) {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bN-(b+896)) < 131073 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = w
	Fn947(m, b+896)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = w
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	K = aa * 12
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(bP) <= uint32(x) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = x + ab
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	bR = 37
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(x)>>4)))) = uint8(bR)
	c = x
v:
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bT+c))) = l1
	y = c + 32
	ac = 0
w:
	ad = 0
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bU + y
	*(*uint8)(unsafe.Add(a, uint32(ae+-16))) = uint8(ad)
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(ae+-24))) = bm
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bV + y
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(af+-8))) = bm
	ag = ac + 2
	if 10 != ag {
		y = y + 32
		ac = ag
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bW+c)+4)) = 10
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	h = k + c
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = eW
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(bn)
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	bX = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if ah == bX {
		goto b
	}
	if uint32(c) < uint32(ah) {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = int32(uint32(c) >> 5)
	aj = bY + ai&134217472 + ai&224
	dH = *(*int64)(unsafe.Add(a, uint32(aj)))
	dI = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if dH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dI^-1) == 0 {
		goto b
	}
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(c)>>9)))) = uint8(b0)
b:
	eX = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eX
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(bo)
	if uint32(base.I32_wrap_i64(bo)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	b1 = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	if ak == b1 {
		goto c
	}
	if uint32(c) < uint32(ak) {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	al = int32(uint32(c) >> 5)
	am = b2 + al&134217472 + al&224
	dJ = *(*int64)(unsafe.Add(a, uint32(am)))
	dK = *(*int64)(unsafe.Add(a, uint32(am)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dK^-1) == 0 {
		goto c
	}
y:
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(c)>>9)))) = uint8(b4)
c:
	eY = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = eY
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(bp)
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	b5 = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	if an == b5 {
		goto d
	}
	if uint32(c) < uint32(an) {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = int32(uint32(c) >> 5)
	ap = b6 + ao&134217472 + ao&224
	dL = *(*int64)(unsafe.Add(a, uint32(ap)))
	dM = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if dL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dM^-1) == 0 {
		goto d
	}
z:
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(c)>>9)))) = uint8(b8)
d:
	eZ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(h)+72)) = eZ
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+80)) = uint8(bq)
	if uint32(base.I32_wrap_i64(bq)) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	b9 = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	if aq == b9 {
		goto e
	}
	if uint32(c) < uint32(aq) {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = int32(uint32(c) >> 5)
	as = ca + ar&134217472 + ar&224
	dN = *(*int64)(unsafe.Add(a, uint32(as)))
	dO = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if dN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dO^-1) == 0 {
		goto e
	}
A:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(c)>>9)))) = uint8(cc)
e:
	e0 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(h)+104)) = e0
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+112)) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	cd = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	if at == cd {
		goto f
	}
	if uint32(c) < uint32(at) {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(uint32(c) >> 5)
	av = ce + au&134217472 + au&224
	dP = *(*int64)(unsafe.Add(a, uint32(av)))
	dQ = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dQ^-1) == 0 {
		goto f
	}
B:
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(c)>>9)))) = uint8(cg)
f:
	e1 = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(h)+152)) = e1
	bs = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+160)) = uint8(bs)
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	ch = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	if aw == ch {
		goto g
	}
	if uint32(c) < uint32(aw) {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = int32(uint32(c) >> 5)
	ay = ci + ax&134217472 + ax&224
	dR = *(*int64)(unsafe.Add(a, uint32(ay)))
	dS = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if dR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dS^-1) == 0 {
		goto g
	}
C:
	cj = *(*int32)(unsafe.Add(a, _consts[9]))
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(c)>>9)))) = uint8(ck)
g:
	e2 = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(h)+136)) = e2
	bt = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bt)
	if uint32(base.I32_wrap_i64(bt)) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	cl = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	if az == cl {
		goto h
	}
	if uint32(c) < uint32(az) {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = int32(uint32(c) >> 5)
	aB = cm + aA&134217472 + aA&224
	dT = *(*int64)(unsafe.Add(a, uint32(aB)))
	dU = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if dT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dU^-1) == 0 {
		goto h
	}
D:
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(c)>>9)))) = uint8(co)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dW
	Fn2675(m, b+864, b+504, 71464, 1346336)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if dX != 1 {
		goto E
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(e3, float64(9)) != 0 {
		L = l3
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	aC = b + 832
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	Fn2675(m, aC, b+488, 94696, 1346408)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	L = aC
F:
	bu = *(*int64)(unsafe.Add(a, uint32(L)))
	G = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	z = base.I32_wrap_i64(G)
	if uint32(z) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	cr = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	if aD == cr {
		goto i
	}
	if uint32(c) < uint32(aD) {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = int32(uint32(c) >> 5)
	aF = cs + aE&134217472 + aE&224
	d0 = *(*int64)(unsafe.Add(a, uint32(aF)))
	d1 = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if d0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d1^-1) == 0 {
		goto i
	}
G:
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(c)>>9)))) = uint8(cu)
i:
	cv = 0
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = aH
	cw = *(*int32)(unsafe.Add(a, _consts[11]))
	if aG < cw {
		aL = aH
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = c
	cx = 0
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if aI <= N {
		aJ = N
		goto H
	}
	O = N
I:
	if O != 0 {
		goto J
	}
	p = 8
K:
	if p < aI {
		O = p
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = p
	aJ = p
H:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = Fn943(m, cz, aJ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = aK
	if aK != 0 {
		goto L
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 2960
	return
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto o
a:
	dA = int32(m.ExcTag)
	eV = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dA == 0 {
		goto N
	}
	m.ExcPending = 1
O:
	return
l:
	if aO != 0 {
		goto P
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	Fn2675(m, b+752, b+376, 108160, 1346480)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	cD = 0
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = Fn2544(m, cD, 6)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = aP + cE
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aQ))) = A + 724
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	bL = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bL
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aR = b + 784
	cF = 2
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[3]))))
	P = aS * 12
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(cG) <= uint32(B) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = B + aT
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	cI = 7
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(B)>>4)))) = uint8(cI)
	C = B
R:
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_convert_i32_u(C)
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	D = cL + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(cF)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aU = C + 16
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto S
	}
	aW = aV
T:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aW
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	n = f + base.I32_trunc_sat_f64_u(e6)
	cM = 6
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(d2)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e5
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bL
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cN)
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if aX != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	cO = 0
	cP = m.G0
	l = cP - 32
	m.G0 = l
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[16])))
	Q = Fn2635(m, q, q)
	a = m.M
	aY = q << 3
	if aY == cO {
		goto V
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cR, R+108288, aY)
V:
	if q < 1 {
		goto W
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	S = 108288
	T = cS
	U = cT
X:
	bz = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if bz&-8796093022208 != -1618481116086272 {
		aZ = U
		goto Y
	}
	cU = Fn2644(m, base.I32_wrap_i64(bz))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(cU)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bA
	d3 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = d3
	Fn2641(m, Q, T, l)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cV
Y:
	a0 = T + 1
	if q != a0 {
		S = S + 8
		T = a0
		U = aZ
		goto X
	}
W:
	m.G0 = l + 32
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn1501(m, b+720, b+360, 1070360, b+344)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	Fn1729(m, b+816, b+328, b+312, b+296)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = e7
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(bC)
	if uint32(base.I32_wrap_i64(bC)) < 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	cY = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a1 == cY {
		goto k
	}
	if uint32(d) < uint32(a1) {
		goto aa
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = int32(uint32(d) >> 5)
	a3 = cZ + a2&134217472 + a2&224
	ed = *(*int64)(unsafe.Add(a, uint32(a3)))
	ee = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if ed&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ee^-1) == 0 {
		goto k
	}
aa:
	c0 = *(*int32)(unsafe.Add(a, _consts[9]))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(d)>>9)))) = uint8(c1)
k:
	if g != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	Fn2564(m, 42, 67664)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto j
u:
	bS = Fn2566(m, ab, 37)
	a = m.M
	c = bS
	goto v
n:
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = cB + aL*164 + -164
	aN = b + 524
	if aN == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	e = h
	g = z
	f = k
	d = c
	aO = 0
	goto l
L:
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = cA
	goto n
J:
	p = O << 1
	goto K
ac:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = dw + -1
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	Fn1740(m, b+592, b+472, b+456)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	eR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	Fn1740(m, b+560, b+440, b+424)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	eT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	Fn1740(m, b+528, b+408, b+392)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto M
Q:
	cJ = Fn2566(m, aT, 7)
	a = m.M
	C = cJ
	goto R
S:
	aW = aU
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aX)
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	ef = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ei
	Fn1577(m, b+704, b+280, 107408, b+264, 1348928, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[3]))))
	V = a4 * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(c4) <= uint32(E) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = E + a5
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	c6 = 72
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(E)>>4)))) = uint8(c6)
	r = E
ae:
	c8 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	F = a6 + r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	a7 = r + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(f+r))) = a8
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = base.F64_convert_i32_u(r)
	c9 = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a9 == a8 {
		goto p
	}
	if uint32(d) < uint32(a9) {
		goto af
	}
	da = *(*int32)(unsafe.Add(a, _consts[8]))
	ba = int32(uint32(d) >> 5)
	bb = da + ba&134217472 + ba&224
	el = *(*int64)(unsafe.Add(a, uint32(bb)))
	em = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(em^-1) == 0 {
		goto p
	}
af:
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(d)>>9)))) = uint8(dc)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	en = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eo
	Fn2675(m, b+688, b+248, 108232, 1349000)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	if s == 0 {
		goto ag
	}
	if s != 7 {
		goto q
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(e8) != 0 {
		goto q
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	Fn2564(m, 42, 68480)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto j
ad:
	c7 = Fn2566(m, a5, 72)
	a = m.M
	r = c7
	goto ae
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	df = 0
	bc = Fn2544(m, df, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = bc + dg
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bd))) = A + 726
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bc)
	dh = 0
	be = Fn2544(m, dh, 6)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + di
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bf))) = A + 727
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(be)
	if base.I32_wrap_i64(s) != 32 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	ep = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eu
	Fn1463(m, b+672, b+152, b+136, b+120)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	eD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	Fn2675(m, b+640, b+104, 99416, 1350944)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	if t == 0 {
		goto aj
	}
	if t != 7 {
		goto r
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(e9) != 0 {
		goto r
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	Fn2564(m, 42, 68480)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto j
ah:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn2675(m, b+768, b+232, 31320, 1480832)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	ev = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eC
	Fn1736(m, b+656, b+216, b+200, b+184, b+168)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto ai
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	do = 0
	bg = Fn2544(m, do, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = bg + dp
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bh))) = A + 728
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bg)
	if base.I32_wrap_i64(t) != 32 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	eF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	Fn1242(m, b+800, b+24, b+8)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
al:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = du + -1
	goto o
ak:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	Fn2675(m, b+624, b+88, 42600, 1480904)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+2944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	Fn1729(m, b+800, b+72, b+56, b+40)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto al
N:
	bi = int32(eV)
	m.G0 = b
	bj = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = b + 524
	bl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bl == 0 {
		goto s
	}
	if bk == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if dB == bk {
		goto am
	}
	X = 0
an:
	if X != 0 {
		dC = *(*int32)(unsafe.Add(a, uint32(b)+2956))
		dD = *(*int32)(unsafe.Add(a, uint32(b)+2952))
		dE = *(*int32)(unsafe.Add(a, uint32(b)+2948))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+2944))
		Y = X
		u = dE
		j = dF
		v = dD
		w = dC
		Z = bj
		goto t
	}
	Fn21(m, W, bj)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	X = bl
	goto an
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var av, a, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, z, aG, aH int32
	var aI, aJ, A, f, B, C, o, aK, aL, aM, D, aN, aO, aP, p, aQ int32
	var E, q, r, F, aR, aS, aT, aU, G, g, H, s, aV, aW, aX, I int32
	var aY, aZ, a0, a1, a2, a3, J, a4, K, a5, a6, a7, a8, a9, ba, bb int32
	var bc, n, bd, be, bf int32
	var c, bg, bh, bi, bj, L, N, O, bk, bl, bm, bn, bo, P, Q, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, R, S, h, T int64
	var U, bC, V, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, i, W, bR, bS, bT, t, bU, bV, bW, bX, bY, j, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, X, Y, cf int64
	var Z, cg, ch, ci, cj, ck, aa, ab, ac, ad, u, cl, cm, cn, co, cp int64
	var cq, cr, ae, cs, ct, cu, cv, af, cw, cx, cy, cz, ag, cA, ah, ai int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, v, w, aj, ak, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, al int64
	var c4, c5, x, am, an, c6, c7, ao, ap, l, c8, c9, k, aq, d, da float64
	var db, y, dc, dd, ar, as, at, au, de, df float64
	_ = aQ
	av = m.G0
	a = av - 3024
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aw-(a+960)) < 131073 {
		goto k
	}
	Fn947(m, a+960)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	bg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bj
	Fn2675(m, a+3008, a+736, 94048, 1208312)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = c4
	L = 4681470921930702848
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	bk = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bl
	Fn1729(m, a+944, a+720, a+704, a+688)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if e != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+base.I32_trunc_sat_f64_u(c5))))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(aB)
y:
	P = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(P+-1) {
		goto z
	}
	x = float64(0)
	am = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_gt(am, x)|base.F64_lt(am, x) == 1 {
		goto l
	}
	k = x
	i = 7
e:
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	aq = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = k
	aQ = base.B2i32(e != 72)
	E = base.I32_wrap_i64(i)
	q = -129
	r = 67
	F = base.I32_wrap_i64(W)
	d = float64(0)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = d
	if e != 72 {
		goto A
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aR = *(*int32)(unsafe.Add(b, uint32(p+base.I32_trunc_sat_f64_u(da))))
	t = 1
	y = base.F64_convert_i32_u(aR)
B:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = y
	bU = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if bU != 1 {
		goto n
	}
	if t != 1 {
		goto n
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_lt(dc, y) != 0 {
		goto o
	}
b:
	af = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(af+-1) {
		goto C
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+848))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto f
	}
p:
	cN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cO
	Fn2675(m, a+3008, a+112, 71464, 1208744)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if cP != 1 {
		n = l3
		goto q
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_ne(df, float64(9)) != 0 {
		n = l3
		goto q
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cR
	Fn2675(m, a+3008, a+96, 88144, 1208816)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cT
	n = a + 896
q:
	v = *(*int64)(unsafe.Add(b, uint32(n)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = v
	w = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn2675(m, a+3008, a+80, 97152, 1208888)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aj
	cU = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cV
	Fn2675(m, a+800, a+64, 93184, 1208960)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	c1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c0
	Fn1736(m, a+3008, a+48, a+32, a+16, a)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
D:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
	m.G0 = a + 3024
	return
a:
	return
x:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bo
	Fn1737(m, a+928, a+672)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto y
l:
	if e == 72 {
		goto E
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bs
	Fn1737(m, a+912, a+640)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if bt == 1 {
		z = a + 912
		goto F
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bv
	Fn1126(m, a+3008, a+624)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = a + 3008
F:
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 1
	c6 = *(*float64)(unsafe.Add(b, uint32(z)))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_add(c6, float64(-1))
	if e&-129 != 67 {
		goto G
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bz
	Fn1071(m, a+3008, a+576, a+560)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bB
g:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+880))
	k = c9
	i = bQ
	goto e
z:
	an = float64(0)
	Q = 7
	if P == 0 {
		k = an
		i = Q
		goto e
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bq
	aD = Fn2550(m, a+656)
	b = m.M
	if aD == 0 {
		k = an
		i = Q
		goto e
	}
	goto l
G:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bN
	Fn1730(m, a+3008, a+608, a+592)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bP
	goto g
E:
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = R
	aH = 0
	aI = *(*int32)(unsafe.Add(b, _consts[1]))
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aJ = *(*int32)(unsafe.Add(b, uint32(aI+base.I32_trunc_sat_f64_u(c7))))
	ao = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ao
	ap = float64(-1)
	l = base.F64_add(ao, ap)
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = l
	if base.F64_gt(l, ap) == aH {
		goto r
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto r
	}
	f = base.I32_trunc_sat_f64_u(l)
H:
	if 2147483646 < uint32(f) {
		goto s
	}
	if base.F64_ne(l, base.F64_convert_i32_u(f)) != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	C = base.I32_trunc_sat_f64_u(c8)
	o = B + C
	aK = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aK) <= uint32(f) {
		goto I
	}
	aL = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(f) < uint32(aL) {
		goto J
	}
I:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = S
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bC
	if base.I32_wrap_i64(U) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(C)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = V
	bD = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bD
	Fn1555(m, a+864, a+512, f)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
K:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bF
	goto g
r:
	if base.F64_gt(l, float64(0)) != 0 {
		goto L
	}
	A = 0
M:
	f = A
	goto H
L:
	A = -1
	goto M
s:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bJ
	Fn1730(m, a+880, a+544, a+528)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
J:
	aM = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(B+aM+f<<3)))
	if h == 0 {
		T = 0
		*(*int64)(unsafe.Add(b, uint32(a)+3016)) = T
		*(*int64)(unsafe.Add(b, uint32(a)+3008)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3008)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		D = a + 3008
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
A:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	Fn1737(m, a+3008, a+496)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	db = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	t = bT
	y = db
	goto B
o:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = d
	if e != 72 {
		goto N
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_u(d)
O:
	if 2147483646 < uint32(g) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto u
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+944))
	H = base.I32_trunc_sat_f64_u(dd)
	s = p + H
	aV = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aV) <= uint32(g) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(aW) <= uint32(g) {
		goto h
	}
	aX = *(*int32)(unsafe.Add(b, uint32(s)+4))
	j = *(*int64)(unsafe.Add(b, uint32(p+aX+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = j
i:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Y
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cf
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(H)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Z
	cg = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cg
	Fn1555(m, a+3008, a+352, g)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ci
Q:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ck
j:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	Fn2675(m, a+3008, a+336, 98072, 1208384)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	Fn2675(m, a+3008, a+320, 71760, 1208456)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = u
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cl
	ar = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if u != 1 {
		goto R
	}
	if W != 1 {
		goto c
	}
	if base.F64_ne(ar, aq) != 0 {
		goto c
	}
v:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cr
	d = base.F64_add(d, float64(1))
	goto m
n:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bY
	aT = Fn2669(m, a+480, a+464)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		goto b
	}
	goto o
h:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = X
	goto i
N:
	if e&q != r {
		goto S
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b6
	Fn1071(m, a+3008, a+416, a+400)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	goto j
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto T
	}
	G = 0
U:
	g = G
	goto O
T:
	G = -1
	goto U
u:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b2
	Fn1730(m, a+896, a+384, a+368)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto j
P:
	if j&4398046511104 != 0 {
		I = a + 3008
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
S:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cc
	Fn1730(m, a+3008, a+448, a+432)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ce
	goto j
c:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = k
	as = *(*float64)(unsafe.Add(b, uint32(a)+848))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if ae != 1 {
		goto V
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(as, k) != 0 {
		goto b
	}
w:
	d = base.F64_add(d, float64(1))
	goto m
R:
	J = base.I32_wrap_i64(u)
	if J&-129 != 67 {
		goto W
	}
	if F&q == r {
		goto X
	}
W:
	if J != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(aq) {
		goto v
	}
	goto c
X:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cp
	a4 = Fn2657(m, a+304, a+288)
	b = m.M
	if a4 == 0 {
		goto c
	}
	goto v
V:
	K = base.I32_wrap_i64(ae)
	if K&-129 != 67 {
		goto Y
	}
	if E&q == r {
		goto Z
	}
Y:
	if K != E {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto w
Z:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cv
	a5 = Fn2657(m, a+272, a+256)
	b = m.M
	if a5 == 0 {
		goto b
	}
	goto w
f:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cz
	Fn2675(m, a+3008, a+224, 91632, 1208528)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = de
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ag
	cA = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cA
	Fn2675(m, a+3008, a+208, 97152, 1208600)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ah
	cB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cC = *(*int64)(unsafe.Add(b, uint32(l1)))
	cD = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cB
	Fn2675(m, a+816, a+192, 96888, 1208672)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cK = *(*int64)(unsafe.Add(b, uint32(l1)))
	cL = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cJ
	Fn1736(m, a+3008, a+176, a+160, a+144, a+128)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
C:
	if af == 0 {
		goto p
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cx
	a6 = Fn2550(m, a+240)
	b = m.M
	if a6 == 0 {
		goto p
	}
	goto f
	goto f
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, bG, bH, A, L, bI, bJ, bK, h, f, bL, bM, bN, N int32
	var bO, bP, bQ, O, bR, bS, bT, P, bU, bV, bW, Q, bX, bY, bZ, R int32
	var b0, b1, b2, b3, S, b4, b5, b6, b7, T, b8, b9, ca, U, cb, cc int32
	var cd, V, ce, cf, cg, B, ch, ci, cj, ck, cl, cm, C, cn, s, q int32
	var co, cp, d, W, D, cq, cr, cs, X, ct, r, cu, cv, e, Y, E int32
	var cw, cx, cy, Z, aa, ab, ac, F, u, cz, cA, cB, n, v, ad, cC int32
	var ae, cD, G, af, ag, cE, cF, ah, ai, cG, aj, cH, H, ak, al, cI int32
	var am, an, cJ, ao, cK, I, ap, aq, cL, ar, cM, cN, cO int32
	var as, cP, cQ, at, cR, au, cS, cT, cU, av, cV, cW, aw, cX, cY, cZ int64
	var c0, c1, ax, ay, c2, c3, az, aA, c4, c5, aB, aC, c6, c7, aD, aE int64
	var c8, c9, aF, aG, da, db, aH, aI, dc, dd, aJ, aK, de, df, aL, aM int64
	var dg, dh, aN, aO, di, dj, aP, aQ, dk, dl, aR, aS, dm, dn, do, dp int64
	var J, dq, dr, ds, aT, dt, du, dv, aU, aV, dw, dx, dy, dz, dA, dB int64
	var dC, dD, aW, dE, dF, aX, dG, dH, dI, dJ, aY, o, aZ, a0, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, a1, p, a2, a3, dT, dU, dV, dW, dX int64
	var a4, a5, a6, a7, a8, a9, ba, bb, w, bc, dY, dZ, bd, be, bf, bg int64
	var bh, x, bi, d0, d1, bj, bk, bl, bm, bn, y, bo, l, bp, bq, br int64
	var d2, bs, bt, g, d3, d4, d5, d6 int64
	var d7, d8, bu, bv, d9, ea, bw, bx, K, t, by, z, bz, bA, c, bB float64
	var bC, bD, eb, ec, ed, ee, i, j, k float64
	bE = m.G0
	b = bE - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+1264)) < 131073 {
		goto n
	}
	Fn947(m, b+1264)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
n:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	Fn2675(m, b+1232, b+816, 87736, 1166624)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cR
	if base.I32_wrap_i64(at) != 7 {
		goto o
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(d7) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 3312
	return
c:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	L = A + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(L)+704)))
	d8 = *(*float64)(unsafe.Add(a, uint32(L)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = au
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cU
	Fn1730(m, b+1184, b+800, b+784)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(av+-1) {
		goto D
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		goto i
	}
p:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	if base.I32_wrap_i64(aw) != 7 {
		goto q
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(d9) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
	goto p
D:
	if av == 0 {
		goto i
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cW
	bJ = Fn2550(m, b+768)
	a = m.M
	if bJ != 0 {
		goto p
	}
	goto i
q:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c1
	Fn1730(m, b+1248, b+752, b+736)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h|128 != 195 {
		c = float64(0)
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = A + base.I32_trunc_sat_f64_u(ea)
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bL + -7 {
	case 0:
		goto E
	default:
		c = float64(0)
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
	case 9:
		goto K
	case 11:
		goto L
	case 13:
		goto M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	bB = float64(0)
	if base.F64_gt(c, bB)|base.F64_lt(c, bB) != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
b:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	Fn2675(m, b+992, b+368, 88096, 1166696)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = J
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dq
	if 1 < uint64(J+-1) {
		goto O
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bx = float64(0)
	B = base.F64_gt(bw, bx) | base.F64_lt(bw, bx) ^ 1
r:
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	K = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = K
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dt
	t = float64(0)
	if base.F64_gt(K, t)|base.F64_lt(K, t) != 0 {
		goto P
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	Fn2675(m, b+992, b+336, 68552, 1166768)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aV
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l2))) = aV
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dx
	ci = Fn2656(m, b+320, 82856, 6)
	a = m.M
	if ci != 0 {
		z = t
		goto j
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	cj = Fn2656(m, b+304, 30960, 5)
	a = m.M
	if cj != 0 {
		z = t
		goto j
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	ck = Fn2656(m, b+288, 89312, 6)
	a = m.M
	if ck != 0 {
		z = t
		goto j
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	cl = Fn2656(m, b+272, 93168, 8)
	a = m.M
	if cl != 0 {
		goto Q
	}
	by = float64(1)
R:
	z = by
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = z
P:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aW+-1) {
		goto S
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bA = float64(0)
	C = base.F64_gt(bz, bA) | base.F64_lt(bz, bA) ^ 1
s:
	c = base.F64_convert_i32_u(C)
	goto a
H:
	if h != 195 {
		goto T
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	V = cc
U:
	if V != 111 {
		c = float64(0)
		goto a
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aR
	aS = 4681233427419103232
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aS
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	ce = Fn2657(m, b+720, b+704)
	a = m.M
	if ce == 0 {
		c = float64(0)
		goto a
	}
	goto b
K:
	if h != 195 {
		goto V
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	U = b9
W:
	if U != 111 {
		c = float64(0)
		goto a
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	aQ = 4681231778151661568
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aQ
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	cb = Fn2657(m, b+688, b+672)
	a = m.M
	if cb != 0 {
		goto b
	}
	c = float64(0)
	goto a
F:
	if h != 195 {
		goto X
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	T = b6
Y:
	if T != 111 {
		c = float64(0)
		goto a
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	aO = 4681230678640033792
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	b8 = Fn2657(m, b+656, b+640)
	a = m.M
	if b8 != 0 {
		goto b
	}
	c = float64(0)
	goto a
L:
	if h != 195 {
		goto Z
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = b2
aa:
	if S != 111 {
		c = float64(0)
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aJ
	aK = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aK
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	b4 = Fn2657(m, b+624, b+608)
	a = m.M
	if b4 != 0 {
		goto b
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	aM = 4681229029372592128
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aM
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	b5 = Fn2657(m, b+592, b+576)
	a = m.M
	if b5 != 0 {
		goto b
	}
	c = float64(0)
	goto a
G:
	if h != 195 {
		goto ab
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	R = bY
ac:
	if R != 111 {
		c = float64(0)
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	aG = 4681225181081894912
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aG
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	b0 = Fn2657(m, b+560, b+544)
	a = m.M
	if b0 != 0 {
		goto b
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aH
	aI = 4681226280593522688
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aI
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	b1 = Fn2657(m, b+528, b+512)
	a = m.M
	if b1 != 0 {
		goto b
	}
	c = float64(0)
	goto a
M:
	if h != 195 {
		goto ad
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Q = bV
ae:
	if Q != 111 {
		c = float64(0)
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aD
	aE = 4681223531814453248
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aE
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	bX = Fn2657(m, b+496, b+480)
	a = m.M
	if bX != 0 {
		goto b
	}
	c = float64(0)
	goto a
I:
	if h != 195 {
		goto af
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	P = bS
ag:
	if P != 111 {
		c = float64(0)
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aB
	aC = 4681221882547011584
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aC
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	bU = Fn2657(m, b+464, b+448)
	a = m.M
	if bU != 0 {
		goto b
	}
	c = float64(0)
	goto a
J:
	if h != 195 {
		goto ah
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	O = bP
ai:
	if O != 111 {
		c = float64(0)
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = az
	aA = 4681220233279569920
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aA
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	bR = Fn2657(m, b+432, b+416)
	a = m.M
	if bR != 0 {
		goto b
	}
	c = float64(0)
	goto a
E:
	if h != 195 {
		goto aj
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	N = bM
ak:
	if N != 111 {
		c = float64(0)
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ax
	ay = 4681090490907492352
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ay
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	bO = Fn2657(m, b+400, b+384)
	a = m.M
	if bO != 0 {
		goto b
	}
	c = float64(0)
	goto a
aj:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	N = bN
	goto ak
ah:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	O = bQ
	goto ai
af:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	P = bT
	goto ag
ad:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Q = bW
	goto ae
ab:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	R = bZ
	goto ac
Z:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = b3
	goto aa
X:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	T = b7
	goto Y
V:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	U = ca
	goto W
T:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	V = cd
	goto U
O:
	if base.B2i32(J == 0) != 0 {
		B = 1
		goto r
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ds
	cg = Fn2550(m, b+352)
	a = m.M
	B = base.B2i32(cg == 0)
	goto r
Q:
	by = float64(0)
	goto R
S:
	if base.B2i32(aW == 0) != 0 {
		C = 1
		goto s
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	cm = Fn2550(m, b+256)
	a = m.M
	C = base.B2i32(cm == 0)
	goto s
N:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(aX+-1) {
		goto al
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto t
	}
e:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto h
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if s == 6 {
		goto e
	}
	if s != 33 {
		goto am
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dJ
	q = b + 976
	co = 0
	cp = m.G0
	d = cp - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = *(*float64)(unsafe.Add(a, uint32(b+224)))
	D = W + base.I32_trunc_sat_f64_u(eb)
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if cq == co {
		goto an
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cr != 0 {
		goto ao
	}
an:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a0
	dK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dK
	X = base.I32_wrap_i64(a0)
	if X == 33 {
		goto ap
	}
	if X != 6 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
u:
	m.G0 = d + 48
	dN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	ct = Fn2656(m, b+208, 7648, 8)
	a = m.M
	if ct != 0 {
		goto e
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	r = b + 1200
	cu = 0
	cv = m.G0
	e = cv - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(b+192)))
	E = Y + base.I32_trunc_sat_f64_u(ed)
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	if cw == cu {
		goto ar
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cx != 0 {
		goto as
	}
ar:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a1
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a3
	dT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dT
	Z = base.I32_wrap_i64(a3)
	if Z == 33 {
		goto at
	}
	if Z != 6 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665131079630323712
v:
	m.G0 = e + 48
d:
	aa = 72
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[3]))))
	F = ab * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(cz) <= uint32(u) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = u + ac
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(u)>>4)))) = uint8(aa)
	n = u
aw:
	v = A + n
	a4 = 3
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	a5 = 4642331606516760576
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	ad = b + 176
	i = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	a8 = a7 + -1
	if uint64(a4) < uint64(a8) {
		goto k
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ax
	}
	a9 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(a9) {
		goto ay
	}
	ba = a9
az:
	w = ba
w:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = cF + n
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	if w == 0 {
		goto aA
	}
	bc = w
aB:
	*(*int64)(unsafe.Add(a, uint32(ah+cE)+16)) = bc
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	ai = b + 160
	j = *(*float64)(unsafe.Add(a, uint32(ai)))
	bd = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto l
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aC
	}
	bf = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bf) {
		goto aD
	}
	bg = bf
aE:
	x = bg
x:
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	am = cI + n
	*(*int32)(unsafe.Add(a, uint32(am))) = 2
	if x == 0 {
		goto aF
	}
	bi = x
aG:
	*(*int64)(unsafe.Add(a, uint32(am+8)+16)) = bi
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d1
	an = b + 144
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	bj = *(*int64)(unsafe.Add(a, uint32(an)+8))
	bk = bj + -1
	if 3 < uint64(bk) {
		goto m
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aH
	}
	bl = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bl) {
		goto aI
	}
	bm = bl
aJ:
	y = bm
y:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = cL + n
	*(*int32)(unsafe.Add(a, uint32(ar))) = 3
	if y == 0 {
		goto aK
	}
	bo = y
aL:
	*(*int64)(unsafe.Add(a, uint32(ar+16)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	bp = 4642331606516760576
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	Fn841(m, b+992, b+128, b+112, b+96, b+80)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bt
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn1109(m, b+880, b+64, b+48, b+32, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	Fn2562(m, b)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if aX == 0 {
		goto e
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dH
	cn = Fn2550(m, b+240)
	a = m.M
	if cn == 0 {
		goto e
	}
	goto t
am:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dX
	switch s {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	case 3, 4:
		goto z
	case 5:
		goto aP
	default:
	}
	if s == 67 {
		goto aQ
	}
	if s != 195 {
		goto z
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4642648265865560064
	goto d
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(W+cs)))
	if o == 0 {
		aZ = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aZ
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aZ
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		Fn2545(m, d+32, o)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
aq:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto u
ap:
	dL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dM
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	ec = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ec))
	goto u
as:
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int64)(unsafe.Add(a, uint32(Y+cy)))
	if p == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a2
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a2
		goto g
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto g
	}
	if p&4398046511104 != 0 {
		Fn2545(m, e+32, p)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
au:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665148671816368128
	goto v
at:
	dU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dV
	Fn1237(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	ee = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ee))
	goto v
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4665148671816368128
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4679414835186761728
	goto d
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4657900691166068736
	goto d
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4679413735675133952
	goto d
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4658340495817179136
	goto d
av:
	cB = Fn2566(m, ac, aa)
	a = m.M
	n = cB
	goto aw
k:
	w = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ax:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
aR:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aS:
	w = base.I64_extend_i32_u(ag) | -2212217395085312
	goto w
ay:
	ba = 9221120237041090560
	goto az
A:
	cC = 0
	ae = Fn2544(m, cC, 4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ae + cD
	bb = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(i, float64(0))
	if uint64(bb) < 4294967296 {
		goto aT
	}
	af = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = af
	ag = ae
	goto aS
aT:
	af = 1
	goto aU
aA:
	bc = -2243003720663040
	goto aB
l:
	x = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto x
aC:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
aV:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aW:
	x = base.I64_extend_i32_u(al) | -2212217395085312
	goto x
aD:
	bg = 9221120237041090560
	goto aE
B:
	cG = 0
	aj = Fn2544(m, cG, 4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aj + cH
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(j, float64(0))
	if uint64(bh) < 4294967296 {
		goto aX
	}
	ak = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ak
	al = aj
	goto aW
aX:
	ak = 1
	goto aY
aF:
	bi = -2243003720663040
	goto aG
m:
	y = bj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto y
aH:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a0:
	y = base.I64_extend_i32_u(aq) | -2212217395085312
	goto y
aI:
	bm = 9221120237041090560
	goto aJ
C:
	cJ = 0
	ao = Fn2544(m, cJ, 4)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ao + cK
	bn = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(k, float64(0))
	if uint64(bn) < 4294967296 {
		goto a1
	}
	ap = 2
a2:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ap
	aq = ao
	goto a0
a1:
	ap = 1
	goto a2
aK:
	bo = -2243003720663040
	goto aL
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aS, b, aT, aU, t, d, u, aV, aW, K, aX, L, aY, N, aZ, v int32
	var a0, a1, w, a2, a3, e, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, x, bm, bn, bo, bp, y, bq, br int32
	var bs, f, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, g, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, O, b2, P, Q, z, o, b3, b4, b5, b6 int32
	var p, b7, b8, q, R, S, T, h, b9, U, ca, cb, i, cc, n, A int32
	var V, B, cd, ce, cf, C, D, E, cg, ch, W, X, ci, cj, j, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var c, cL, cM, Y, Z, cN, cO, aa, cP, ab, cQ, cR, cS, cT, cU, ac int64
	var ad, ae, cV, cW, cX, cY, af, ag, cZ, c0, ah, c1, c2, ai, c3, c4 int64
	var aj, c5, c6, ak, r, c7, c8, c9, da, db, al, dc, dd, am, de, df int64
	var an, ao, dg, dh, di, dj, F, ap, aq, ar, dk, dl, dm, dn, do, dp int64
	var as, at, dq, dr, au, ds, av, aw, dt, du, dv, dw, dx, dy, ax, dz int64
	var dA, ay, az, aA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, k, G, dQ, dR, dS, H, dT, dU, dV, dW, dX, dY, dZ int64
	var aB, aC, d0, aD, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var aE, aF, ed, ee, ef, eg, aG, aH, eh, ei, ej, ek, aI, aJ, aK, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, aL int64
	var I, J, aM, aN, aO, ey, ez, eA, eB, s, eC, eD, aP, eE, eF, eG float64
	var eH, l, aQ, aR, eI, eJ, eK, eL, eM, eN, eO float64
	aS = m.G0
	b = aS - 5520
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1376)) < 131073 {
		goto i
	}
	Fn947(m, b+1376)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	d = t + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	J = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto s
	}
	aM = float64(0)
	if base.F64_gt(J, aM)|base.F64_lt(J, aM) == 1 {
		goto j
	}
b:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 5520
	return
a:
	return
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Y&4294967167 != 67 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Z+-1) {
		goto t
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto k
	}
	goto b
s:
	if u&255 == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	aV = Fn2550(m, b+896)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto j
k:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto l
	}
	if aa != 7 {
		goto u
	}
	ey = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ey) == 0 {
		goto l
	}
u:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cP
	ez = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ez
	K = 0
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	L = Fn2544(m, K, 6)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	N = L + aY
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 204
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(L)
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	Fn1741(m, b+1328, b+864, b+848, b+832)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(ac)
	if v < 6 {
		goto d
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eA) == 0) != 0 {
		goto d
	}
	if v|128 == 195 {
		goto d
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	ae = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ae
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	Fn1255(m, b+1344, b+816, b+800)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
v:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	ag = 4681876641721352192
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	Fn1296(m, b+1312, b+784, b+768)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if w < 6 {
		goto e
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eB) == 0) != 0 {
		goto e
	}
	if w|128 == 195 {
		goto e
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ah
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c2
	ai = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	Fn1255(m, b+1296, b+752, b+736)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
w:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c6
	ak = 4681877741232979968
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	Fn1296(m, b+1280, b+720, b+704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	r = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if r&-129 != 67 {
		goto x
	}
	e = base.I32_trunc_sat_f64_u(s)
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a4 != e {
		goto y
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = a5
y:
	a6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a6 != e {
		goto z
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = a7
z:
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if a8 != e {
		goto A
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = a9
A:
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	if ba != e {
		goto B
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bb
B:
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	if bc != e {
		goto C
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bd
C:
	be = *(*int32)(unsafe.Add(a, _consts[30]))
	if be != e {
		goto D
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bf
D:
	bg = *(*int32)(unsafe.Add(a, _consts[32]))
	if bg != e {
		goto E
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bh
E:
	bi = *(*int32)(unsafe.Add(a, _consts[34]))
	if bi != e {
		goto F
	}
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = bj
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
m:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = db
	Fn1547(m, b+1248, b+688, b+672)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if x < 6 {
		goto c
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0) != 0 {
		goto c
	}
	if x|128 == 195 {
		goto c
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dd
	am = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	Fn1255(m, b+1232, b+656, b+640)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
G:
	an = 4681464324860936192
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ao
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	Fn1296(m, b+3472, b+624, b+608)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ap = F & 4294967167
	if ap == 67 {
		goto H
	}
	aP = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aP
	if ap != 67 {
		goto J
	}
	if (base.I32_wrap_i64(F)|128)&255 == 195 {
		goto K
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aq
	ar = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dk
	Fn1255(m, b+3472, b+592, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dn
L:
	as = 4681878840744607744
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dr
	Fn1296(m, b+3472, b+560, b+544)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ds
	y = base.I32_wrap_i64(au)
	if y < 6 {
		goto f
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eE) == 0) != 0 {
		goto f
	}
	if y|128 == 195 {
		goto f
	}
	av = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	Fn1255(m, b+3472, b+528, b+512)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dw
M:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dA
	ay = 4681464324860936192
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	Fn1296(m, b+1264, b+496, b+480)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if aA&4294967167 != 67 {
		goto N
	}
	if az&4294967167 != 67 {
		goto g
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dE
	Fn2650(m, b+3472, b+432, b+416)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dG
n:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dO
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = I
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dP
	eH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eH
	l = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	k = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	G = k & -129
	if G != 67 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(l)
	bt = *(*int32)(unsafe.Add(a, _consts[20]))
	if bt != f {
		goto O
	}
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = bu
O:
	bv = *(*int32)(unsafe.Add(a, _consts[22]))
	if bv != f {
		goto P
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bw
P:
	bx = *(*int32)(unsafe.Add(a, _consts[24]))
	if bx != f {
		goto Q
	}
	by = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = by
Q:
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	if bz != f {
		goto R
	}
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bA
R:
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	if bB != f {
		goto S
	}
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bC
S:
	bD = *(*int32)(unsafe.Add(a, _consts[30]))
	if bD != f {
		goto T
	}
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bE
T:
	bF = *(*int32)(unsafe.Add(a, _consts[32]))
	if bF != f {
		goto U
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bG
U:
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	if bH != f {
		goto o
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = bI
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	Fn1733(m, b+3472, b+400, b+384)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = H
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dT
	if 1 < uint64(H+-1) {
		goto V
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		goto h
	}
	goto b
t:
	if Z == 0 {
		goto b
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	aW = Fn2550(m, b+880)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto k
c:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
	goto G
l:
	Fn2564(m, 42, 68480)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cY
	goto v
e:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c4
	goto w
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r
	if r != 1 {
		goto m
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if c7 != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(s, eC)
	goto c
H:
	aP = float64(1)
	goto I
K:
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dp
	goto L
f:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dy
	goto M
g:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dK
	Fn1129(m, b+3472, b+464, b+448)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dM
	goto n
N:
	if aA != 1 {
		goto g
	}
	if az != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(eF, eG)
	goto n
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = I
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dW
	eI = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eI
	if G != 67 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(l)
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	if bL != g {
		goto W
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = bM
W:
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	if bN != g {
		goto X
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bO
X:
	bP = *(*int32)(unsafe.Add(a, _consts[24]))
	if bP != g {
		goto Y
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bQ
Y:
	bR = *(*int32)(unsafe.Add(a, _consts[26]))
	if bR != g {
		goto Z
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bS
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	if bT != g {
		goto aa
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bU
aa:
	bV = *(*int32)(unsafe.Add(a, _consts[30]))
	if bV != g {
		goto ab
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bW
ab:
	bX = *(*int32)(unsafe.Add(a, _consts[32]))
	if bX != g {
		goto ac
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bY
ac:
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	if bZ != g {
		goto p
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = b0
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dZ
	Fn1754(m, b+3472, b+352, b+336)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*float64)(unsafe.Add(a, uint32(l4)))
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = b + 1216
	b2 = 3
	P = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	z = P * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(b3) <= uint32(o) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = o + Q
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b5 = 7
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(o)>>4)))) = uint8(b5)
	p = o
ae:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(p)
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = b8 + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	R = p + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto af
	}
	T = S
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	h = t + base.I32_trunc_sat_f64_u(eM)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eL
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = eK
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = eJ
	b9 = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(b9)
	U = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	if U != 0 {
		goto ah
	}
	ca = 0
	cb = m.G0
	i = cb - 32
	m.G0 = i
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[39])))
	A = Fn2635(m, n, n)
	a = m.M
	V = n << 3
	if V == ca {
		goto ai
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+cd, B+103976, V)
ai:
	if n < 1 {
		goto aj
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 103976
	D = ce
	E = cf
ak:
	aB = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if aB&-8796093022208 != -1618481116086272 {
		W = E
		goto al
	}
	cg = Fn2644(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(cg)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	d0 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = d0
	Fn2641(m, A, D, i)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	W = ch
al:
	X = D + 1
	if n != X {
		C = C + 8
		D = X
		E = W
		goto ak
	}
aj:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(A)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d3
	Fn1501(m, b+3472, b+320, 1066904, b+304)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
am:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d5
	Fn2675(m, b+1200, b+288, 97768, 1301624)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if G != 67 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(l)
	ck = *(*int32)(unsafe.Add(a, _consts[20]))
	if ck != j {
		goto an
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cl
an:
	cm = *(*int32)(unsafe.Add(a, _consts[22]))
	if cm != j {
		goto ao
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cn
ao:
	co = *(*int32)(unsafe.Add(a, _consts[24]))
	if co != j {
		goto ap
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cp
ap:
	cq = *(*int32)(unsafe.Add(a, _consts[26]))
	if cq != j {
		goto aq
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = cr
aq:
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	if cs != j {
		goto ar
	}
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ct
ar:
	cu = *(*int32)(unsafe.Add(a, _consts[30]))
	if cu != j {
		goto as
	}
	cv = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cv
as:
	cw = *(*int32)(unsafe.Add(a, _consts[32]))
	if cw != j {
		goto at
	}
	cx = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = cx
at:
	cy = *(*int32)(unsafe.Add(a, _consts[34]))
	if cy != j {
		goto q
	}
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = cz
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ea
	Fn1729(m, b+944, b+272, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if cB != 7 {
		goto b
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(eN) != 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	Fn2675(m, b+1168, b+224, 69840, 1301696)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	aF = 4680784276919156736
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eg
	Fn1729(m, l3, b+208, b+192, b+176)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aG
	aH = 4680784276919156736
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aH
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn296(m, b+3472, l1, b+160, b+144, b+128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3472) {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cF-(b+3472)) < 131073 {
		goto r
	}
	Fn947(m, b+3472)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
r:
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aJ
	eO = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = eO
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aK
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn1732(m, b+3424, b+112, b+96, b+80)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	Fn2675(m, b+1152, b+64, 88144, 1301768)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	Fn2675(m, b+1136, b+48, 97168, 1301840)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	Fn1729(m, b+3472, b+32, b+16, b)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
V:
	if H == 0 {
		goto h
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dV
	bK = Fn2550(m, b+368)
	a = m.M
	if bK != 0 {
		goto b
	}
	goto h
ad:
	b6 = Fn2566(m, Q, 7)
	a = m.M
	p = b6
	goto ae
af:
	T = R
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(U)
	goto am
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aY, b, aZ, a0, g, t, u, n, i, a1, a2, a3, a4, d, a5, v int32
	var a6, w, a7, f, a8, x, a9, y, z, ba, bb, bc, o, bd, be, p int32
	var bf, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, bp, bq, B, br, bs int32
	var C, bt, bu, bv, bw, bx, D, E, F, q, j, by, bz, bA, h, k int32
	var G, bB, H, bC, r, I, J, bD, bE, K, bF, L, bG, bH, bI, bJ int32
	var bK, bL, bM, N, bN, bO, bP, bQ, bR, bS, bT, O, P, bU, Q, bV int32
	var bW, bX, R, bY, S, bZ, b0, b1, b2 int32
	var c, s, b3, b4, b5, b6, b7, b8, T, U, b9, ca, cb, cc, V, W int64
	var cd, ce, X, cf, cg, Y, ch, ci, Z, aa, cj, ck, ab, cl, cm, cn int64
	var co, cp, cq, ac, cr, cs, ad, ct, cu, cv, ae, af, cw, cx, cy, cz int64
	var ag, ah, ai, aj, cA, cB, cC, cD, ak, al, am, cE, cF, cG, an, cH int64
	var cI, cJ, ao, cK, cL, ap, aq, ar, as, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, at, au, cU, cV, cW, cX, cY, cZ, c0, c1, av, aw, ax, ay, az int64
	var l, aA, aB, aC, aD, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, aE, aF, dh, di, dj, dk, aG, aH, aI, dl, dm, dn int64
	var do, dp, aJ, aK, aL, aM, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, aN, aO, aP, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, aQ, aR, aS, dP, dQ, dR, dS, dT, aT int64
	var dU, dV, dW, aU, aV, dX, dY, dZ, d0, aW, aX, e, d1 float64
	aY = m.G0
	b = aY - 5712
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+1568)) < 131073 {
		goto f
	}
	Fn947(m, b+1568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	n = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(a1) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = i + u
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = 37
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>4)))) = uint8(a3)
	d = i
o:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a5+d))) = l1
	v = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	w = a6 + d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7+d)+4)) = 1
	f = g + d
	dU = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = dU
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto b
	}
	a8 = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if x == a8 {
		goto b
	}
	if uint32(d) < uint32(x) {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	y = int32(uint32(d) >> 5)
	z = a9 + y&134217472 + y&224
	b3 = *(*int64)(unsafe.Add(a, uint32(z)))
	b4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if b3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b4^-1) == 0 {
		goto b
	}
p:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(d)>>9)))) = uint8(bb)
b:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b8
	Fn2675(m, b+1536, b+1056, 97768, 1450160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 6 {
		goto c
	}
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dV) == 0) != 0 {
		goto c
	}
	if o|128 == 195 {
		goto c
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	U = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	Fn1255(m, b+1520, b+1040, b+1024)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
q:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	W = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ce
	Fn1296(m, b+1504, b+1008, b+992)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if p < 6 {
		goto d
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dW) == 0) != 0 {
		goto d
	}
	if p|128 == 195 {
		goto d
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cg
	Y = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Fn1255(m, b+1488, b+976, b+960)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
r:
	Z = s & 4294967295
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aa
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ck
	ab = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	Fn1296(m, b+1472, b+944, b+928)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	Fn1729(m, l3, b+912, b+896, b+880)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ac+-1) {
		goto s
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto g
	}
h:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	Fn2675(m, b+1456, b+784, 69840, 1450304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	aj = 4680784276919156736
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cA
	Fn1729(m, b+3664, b+768, b+752, b+736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cD
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ak
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	B = g + bq
	dZ = *(*float64)(unsafe.Add(a, uint32(B)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dZ
	al = int64(*(*uint8)(unsafe.Add(a, uint32(B)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = am
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	Fn1732(m, b+3664, b+720, b+704, b+688)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	C = g + bs
	an = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = an
	d0 = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = d0
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if an != 6 {
		goto t
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	Fn1553(m, b+1184, b+592)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ao+-1) {
		goto u
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto i
	}
j:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	q = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(by) <= uint32(j) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = j + F
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(j)>>4)))) = uint8(E)
	h = j
w:
	k = g + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c1
	G = b + 480
	e = *(*float64)(unsafe.Add(a, uint32(G)))
	av = *(*int64)(unsafe.Add(a, uint32(G)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto e
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto x
	}
	ax = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ax) {
		goto y
	}
	ay = ax
z:
	l = ay
k:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bE + h
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if l == 0 {
		goto A
	}
	aA = l
B:
	*(*int64)(unsafe.Add(a, uint32(K+bD)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(h)
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	Fn1266(m, b+1376, b+464, b+448, b+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
C:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c6
D:
	L = base.B2i32(cH != 0)
	if L == 0 {
		goto E
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = da
	Fn1577(m, b+3664, b+416, 98216, b+400, 1450448, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dc
	if L == 0 {
		goto F
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dg
	Fn1577(m, b+1360, b+384, 98200, b+368, 1450520, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = 4680784276919156736
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dk
	Fn296(m, b+3664, bI, b+352, b+336, b+320)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 33030144 <= uint32(b+3664) {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bL-(b+3664)) < 131073 {
		goto l
	}
	Fn947(m, b+3664)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
l:
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aG
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aH
	N = g + bK
	d1 = *(*float64)(unsafe.Add(a, uint32(N)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = d1
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(N)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aI
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	Fn1732(m, b+3616, b+304, b+288, b+272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dp
	Fn2675(m, b+3664, b+256, 88144, 1450592)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn2675(m, b+3664, b+240, 97168, 1450664)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	Fn1729(m, b+3664, b+224, b+208, b+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
G:
	if Z == 0 {
		goto H
	}
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dx
	Fn1577(m, b+1552, b+176, 71968, b+160, 1450736, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	Fn2675(m, b+3664, b+144, 81992, 1450808)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dD
	bT = 0
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	P = Fn2544(m, bT, 6)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + bU
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q))) = O + 808
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aN
	aO = 4681439036093497344
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(P)
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	Fn1736(m, b+3664, b+128, b+112, b+96, b+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	Fn2675(m, b+3664, b+64, 81992, 1450952)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dO
	bX = 0
	R = Fn2544(m, bX, 6)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + bY
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(S))) = O + 809
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aQ
	aR = 4679417034210017280
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(R)
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	Fn1736(m, b+3664, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
I:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 5712
	return
a:
	return
n:
	a4 = Fn2566(m, u, 37)
	a = m.M
	d = a4
	goto o
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cc
	goto q
d:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	goto r
H:
	Fn2564(m, 42, 67664)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2564(m, 42, 67664)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2564(m, 42, 67664)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	A = g + bj
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(A)+800)))
	dX = *(*float64)(unsafe.Add(a, uint32(A)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	Fn1730(m, b+1248, b+848, b+832)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bl != 2 {
		goto J
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(dY) == 1 {
		goto G
	}
J:
	if Z == 0 {
		goto K
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	Fn1577(m, b+1440, b+816, 98144, b+800, 1450232, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto I
s:
	if ac == 0 {
		goto h
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	bi = Fn2550(m, b+864)
	a = m.M
	if bi == 0 {
		goto h
	}
	goto g
K:
	Fn2564(m, 42, 67664)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cT
	Fn2675(m, b+1328, b+672, 69440, 1482200)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	Fn1736(m, b+1392, b+656, b+640, b+624, b+608)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto D
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	Fn2675(m, b+1344, b+560, 69440, 1450376)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	Fn1736(m, b+1376, b+544, b+528, b+512, b+496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto C
u:
	if ao == 0 {
		goto j
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	bt = Fn2550(m, b+576)
	a = m.M
	if bt == 0 {
		goto j
	}
	goto i
v:
	bA = Fn2566(m, F, E)
	a = m.M
	h = bA
	goto w
e:
	l = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
x:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
M:
	l = base.I64_extend_i32_u(J) | -2212217395085312
	goto k
y:
	ay = 9221120237041090560
	goto z
m:
	bB = 0
	H = Fn2544(m, bB, 4)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	r = H + bC
	az = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(e, float64(0))
	if uint64(az) < 4294967296 {
		goto N
	}
	I = 2
O:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	J = H
	goto M
N:
	I = 1
	goto O
A:
	aA = -2243003720663040
	goto B
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dm, b, dn, do, dp, dq, d, bb, bc, ao, J, dr, ds, dt, du, A int32
	var dv, bd, K, be, ap, u, dw, bf, bg, dx, dy, dz, dA, bh, aq, bi int32
	var dB, dC, dD, bj, dE, dF, bk, dG, bl, bm, ar, L, dH, dI, dJ, dK int32
	var N, dL, dM, O, bn, bo, bp, h, dN, bq, dO, dP, i, dQ, B, as int32
	var br, at, dR, dS, dT, au, av, aw, dU, dV, bs, bt, dW, bu, bv, ax int32
	var P, dX, dY, dZ, C, Q, bw, d0, bx, d1, ay, by, bz, d2, d3, bA int32
	var d4, d5, d6, bB, d7, d8, bC, d9, bD, bE, az, R, ea, eb, ec, ed int32
	var S, ee, ef, T, bF, bG, bH, j, eg, bI, eh, ei, k, ej, D, aA int32
	var bJ, aB, ek, el, em, aC, aD, aE, en, eo, bK, bL, ep, eq, er, es int32
	var bM, bN, aF, U, et, eu, ev, E, V, bO, ew, bP, ex, aG, bQ, bR int32
	var ey, ez, bS, eA, eB, eC, eD, eE, eF, bT, eG, bU, bV, aH, W, eH int32
	var eI, eJ, eK, X, eL, eM, Y, bW, bX, bY, v, eN, bZ, eO, eP, l int32
	var eQ, F, aI, b0, aJ, eR, eS, eT, aK, aL, aM, eU, eV, b1, b2, eW int32
	var eX, b3, eY, b4, b5, aN, Z, eZ, e0, e1, e2, aa, e3, e4, ab, b6 int32
	var b7, b8, w, e5, e6, b9, e7, e8, n, e9, G, aO, ca, aP, fa, fb int32
	var fc, aQ, aR, aS, fd, fe, cb, cc, ff, cd, ce, aT, ac, fg, fh, fi int32
	var H, ad, cf, fj, cg, fk, aU, ch, ci, fl, fm, cj, fn, fo, ck, fp int32
	var cl, cm, aV, ae, fq, fr, fs, ft, af, fu, fv, ag, cn, co, cp, x int32
	var fw, fx, cq, fy, fz, o, fA, I, aW, cr, aX, fB, fC, fD, aY, aZ int32
	var a0, fE, fF, cs, ct, fG, fH int32
	var c, fI, fJ, fK, cu, fL, fM, ah, ai, p, cv, fN, fO, fP, fQ, fR int64
	var fS, a1, fT, fU, a2, fV, fW, fX, cw, fY, fZ, f0, f1, cx, f2, f3 int64
	var f4, f5, f6, f7, a3, cy, cz, f8, cA, f9, ga, gb, gc, gd, ge, gf int64
	var cB, cC, cD, cE, cF, aj, cG, cH, gg, gh, gi, gj, gk, a4, gl, gm int64
	var gn, gp, gq, gr, gs, a5, cI, cJ, gt, cK, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, cL, cM, cN, cO, cP, ak, cQ int64
	var cR, gJ, gK, gL, gM, gN, cS, cT, gO, gP, gQ, gR, y, a6, r, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, g0, cU, cV, g1, cW, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, cX, cY, he, cZ, hf, hg, hh, hi int64
	var hj, c0, c1, c2, c3, c4, al, c5, c6, hk, hl, hm, hn, ho, hp, c7 int64
	var c8, hq, c9, hr, hs, ht, hu, hv, hw, hx, hy, hz, da int64
	var hA, a7, db, hB, hC, am, an, q, dc, a8, a9, ba, dd, de, s, df float64
	var dg, dh, di, hD, e, dj, dk, dl, hE, f, z, t, hF, hG, hH, hI float64
	var hJ, hK, hL, g, hM, hN float64
	_ = dw
	dm = m.G0
	b = dm - 5152
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dn-(b+1024)) < 131073 {
		goto k
	}
	Fn947(m, b+1024)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fJ
	Fn2675(m, b+3104, b+720, 82184, 1168568)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fK
	hA = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = hA
	dq = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[3]))))
	ao = bb * 12
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	if uint32(dr) <= uint32(J) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))) = J + bc
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(J)>>4)))) = uint8(dt)
	A = J
z:
	dv = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bd + A
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	be = A + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	ap = d + A
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	a7 = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a7
	u = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	db = *(*float64)(unsafe.Add(a, uint32(l4)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if cu != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto B
	}
A:
	fL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hB = *(*float64)(unsafe.Add(a, uint32(l4)))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+976))
	dw = base.B2i32(33030144 <= uint32(b+3104))
	am = db
	ah = cu
	ai = fL
	an = hB
	p = fM
	q = hC
l:
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(l5)))
	if ai != 1 {
		goto C
	}
	if cv != 1 {
		goto e
	}
	if base.F64_ne(an, dc) != 0 {
		goto e
	}
	r = p
	t = q
b:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = t
B:
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eC == 0 {
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eD != 72 {
		goto D
	}
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hF))+12))
	if eE == 0 {
		goto E
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gT
	Fn2675(m, b+3104, b+160, 68616, 1169000)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gU
	hG = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = hG
	gV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gY
	bT = b + 912
	eG = 2
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[3]))))
	aH = bU * 12
	W = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	eH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5])))
	if uint32(eH) <= uint32(W) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4]))) = W + bV
	eI = *(*int32)(unsafe.Add(a, _consts[6]))
	eJ = 7
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(W)>>4)))) = uint8(eJ)
	X = W
G:
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_convert_i32_u(X)
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = eM + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(eL)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	bW = X + 16
	bX = 2147483647
	if uint32(bW) < uint32(bX) {
		goto H
	}
	bY = bX
I:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bY
	hH = *(*float64)(unsafe.Add(a, uint32(b)+912))
	v = d + base.I32_trunc_sat_f64_u(hH)
	hI = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = hI
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(gZ)
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = hJ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(g0)
	eN = 2
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(eN)
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if bZ != 0 {
		goto J
	}
	eO = 0
	eP = m.G0
	l = eP - 32
	m.G0 = l
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[45])))
	aI = Fn2635(m, F, F)
	a = m.M
	b0 = F << 3
	if b0 == eO {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = *(*int32)(unsafe.Add(a, uint32(aJ+aI)+4))
	base.MemoryCopy(m, aJ+eR, aJ+94896, b0)
K:
	if F < 1 {
		goto L
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = 94896
	aL = eS
	aM = eT
M:
	cU = *(*int64)(unsafe.Add(a, uint32(aM+aK)))
	if cU&-8796093022208 != -1618481116086272 {
		b1 = aM
		goto N
	}
	eU = Fn2644(m, base.I32_wrap_i64(cU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(eU)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cV
	g1 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = g1
	Fn2641(m, aI, aL, l)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = eV
N:
	b2 = aL + 1
	if F != b2 {
		aK = aK + 8
		aL = b2
		aM = b1
		goto M
	}
L:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aI)
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g4
	Fn1501(m, b+3104, b+144, 1060568, b+128)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
O:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g7
	Fn1729(m, b+3104, b+112, b+96, b+80)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
f:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	m.G0 = b + 5152
	return
a:
	return
y:
	du = Fn2566(m, bc, 72)
	a = m.M
	A = du
	goto z
P:
	r = a6
	t = s
	goto b
e:
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fS
	Fn2675(m, b+3104, b+672, 87704, 1168640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fU
	Fn2675(m, b+3104, b+656, 87736, 1168712)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3112)))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fW
	Fn2675(m, b+3104, b+640, 87664, 1168784)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bh = base.I32_trunc_sat_f64_u(a8)
	aq = base.I32_wrap_i64(a1)
	if aq != 7 {
		goto Q
	}
	if bh == 0 {
		goto c
	}
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a1
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(l5)))
	if a1 != 1 {
		goto R
	}
	if cw != 1 {
		goto c
	}
	if base.F64_ne(a8, dd) != 0 {
		goto c
	}
	r = p
	t = q
	goto b
C:
	bf = base.I32_wrap_i64(cv)
	bg = base.I32_wrap_i64(ai)
	if bg&-129 != 67 {
		goto S
	}
	if bf&-129 == 67 {
		goto T
	}
S:
	if bg != bf {
		goto e
	}
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(dc) {
		goto e
	}
	r = p
	t = q
	goto b
T:
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fQ
	dx = Fn2657(m, b+704, b+688)
	a = m.M
	if dx != 0 {
		r = p
		t = q
		goto b
	}
	goto e
c:
	de = float64(1)
	if fX != 1 {
		s = de
		goto m
	}
	if base.F64_ne(ba, float64(5))&base.F64_ne(ba, float64(26))&base.F64_ne(ba, float64(27)) != 0 {
		s = de
		goto m
	}
	s = base.F64_convert_i32_u(base.B2i32(a2 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(a9) == 0))
m:
	df = float64(0)
	if base.F64_gt(s, df)|base.F64_lt(s, df) != 0 {
		goto d
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cx+-1) {
		goto U
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l6)))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto n
	}
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a4
	gl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gl
	if 1 < uint64(a4+-1) {
		goto V
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l6)))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) != 1 {
		goto g
	}
d:
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gR
	Fn2675(m, b+3104, b+272, 4488, 1168928)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	y = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	a6 = 2
	if base.I32_wrap_i64(y) != 7 {
		am = z
		ah = y
		ai = y
		an = z
		p = a6
		q = s
		goto l
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		am = z
		ah = y
		ai = y
		an = z
		p = a6
		q = s
		goto l
	}
	goto P
R:
	bi = base.I32_wrap_i64(cw)
	if aq&-129 != 67 {
		goto W
	}
	if bi&-129 == 67 {
		goto X
	}
W:
	if aq != bi {
		goto c
	}
	if bh != base.I32_trunc_sat_f64_u(dd) {
		goto c
	}
	r = p
	t = q
	goto b
X:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f1
	dB = Fn2657(m, b+624, b+608)
	a = m.M
	if dB != 0 {
		r = p
		t = q
		goto b
	}
	goto c
n:
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f7
	Fn479(m, b+3104, l1, b+576, b+560)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if a3 != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto d
U:
	if cx == 0 {
		goto o
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f3
	dC = Fn2550(m, b+592)
	a = m.M
	if dC == 0 {
		goto o
	}
	goto n
Y:
	di = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	bj = base.B2i32(a3 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(di) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bj)
	if bj != 1 {
		goto d
	}
	if 33030144 <= uint32(b+3104) {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dE-(b+3104)) < 131073 {
		goto p
	}
	Fn947(m, b+3104)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
p:
	bk = b + 832
	dG = 3
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[3]))))
	ar = bl * 12
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	dH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if uint32(dH) <= uint32(L) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))) = L + bm
	dI = *(*int32)(unsafe.Add(a, _consts[6]))
	dJ = 7
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(L)>>4)))) = uint8(dJ)
	N = L
aa:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_convert_i32_u(N)
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	O = dM + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(dG)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bn = N + 16
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto ab
	}
	bp = bo
ac:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bp
	hD = *(*float64)(unsafe.Add(a, uint32(b)+832))
	h = d + base.I32_trunc_sat_f64_u(hD)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = di
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = a9
	dN = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dN)
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if bq != 0 {
		goto ad
	}
	dO = 0
	dP = m.G0
	i = dP - 32
	m.G0 = i
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[47])))
	as = Fn2635(m, B, B)
	a = m.M
	br = B << 3
	if br == dO {
		goto ae
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*int32)(unsafe.Add(a, uint32(at+as)+4))
	base.MemoryCopy(m, at+dR, at+94592, br)
ae:
	if B < 1 {
		goto af
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	au = 94592
	av = dS
	aw = dT
ag:
	cy = *(*int64)(unsafe.Add(a, uint32(aw+au)))
	if cy&-8796093022208 != -1618481116086272 {
		bs = aw
		goto ah
	}
	dU = Fn2644(m, base.I32_wrap_i64(cy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(dU)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cz
	f8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = f8
	Fn2641(m, as, av, i)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = dV
ah:
	bt = av + 1
	if B != bt {
		au = au + 8
		av = bt
		aw = bs
		goto ag
	}
af:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(as)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cA
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gb
	Fn1501(m, b+3072, b+544, 1060352, b+528)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
ai:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gd
	bu = 72
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	ax = u * 12
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	if uint32(dX) <= uint32(P) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4]))) = P + bv
	dY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(P)>>4)))) = uint8(bu)
	C = P
ak:
	Q = d + C
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	ge = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gf
	bw = b + 512
	e = *(*float64)(unsafe.Add(a, uint32(bw)))
	cB = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto h
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto al
	}
	cD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cD) {
		goto am
	}
	cE = cD
an:
	aj = cE
q:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = d3 + C
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	if aj == 0 {
		goto ao
	}
	cG = aj
ap:
	*(*int64)(unsafe.Add(a, uint32(bA+d2)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(C)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	gg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gi
	Fn1184(m, b+928, b+496, b+480)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gk
	goto d
Z:
	dK = Fn2566(m, bm, 7)
	a = m.M
	N = dK
	goto aa
ab:
	bp = bn
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bq)
	goto ai
aj:
	dZ = Fn2566(m, bv, bu)
	a = m.M
	C = dZ
	goto ak
h:
	aj = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
al:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
aq:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ar:
	aj = base.I64_extend_i32_u(bz) | -2212217395085312
	goto q
am:
	cE = 9221120237041090560
	goto an
r:
	d0 = 0
	bx = Fn2544(m, d0, 4)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bx + d1
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(e, float64(0))
	if uint64(cF) < 4294967296 {
		goto as
	}
	by = 2
at:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = by
	bz = bx
	goto ar
as:
	by = 1
	goto at
ao:
	cG = -2243003720663040
	goto ap
g:
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gs
	Fn479(m, b+3104, l1, b+448, b+432)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if a5 != 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
s:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gP
	goto d
V:
	if a4 == 0 {
		goto g
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gn
	d5 = Fn2550(m, b+464)
	a = m.M
	if d5 != 0 {
		goto d
	}
	goto g
au:
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	bB = base.B2i32(a5 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dl) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bB)
	if bB != 1 {
		goto s
	}
	if 33030144 <= uint32(b+3104) {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d7-(b+3104)) < 131073 {
		goto t
	}
	Fn947(m, b+3104)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
t:
	bC = b + 832
	d9 = 3
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[3]))))
	az = bD * 12
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	if uint32(ea) <= uint32(R) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = R + bE
	eb = *(*int32)(unsafe.Add(a, _consts[6]))
	ec = 7
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(R)>>4)))) = uint8(ec)
	S = R
aw:
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_convert_i32_u(S)
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	T = ef + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(d9)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ee)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	bF = S + 16
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto ax
	}
	bH = bG
ay:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bH
	hE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	j = d + base.I32_trunc_sat_f64_u(hE)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dl
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = a9
	eg = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eg)
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if bI != 0 {
		goto az
	}
	eh = 0
	ei = m.G0
	k = ei - 32
	m.G0 = k
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[47])))
	aA = Fn2635(m, D, D)
	a = m.M
	bJ = D << 3
	if bJ == eh {
		goto aA
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	ek = *(*int32)(unsafe.Add(a, uint32(aB+aA)+4))
	base.MemoryCopy(m, aB+ek, aB+94592, bJ)
aA:
	if D < 1 {
		goto aB
	}
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = 94592
	aD = el
	aE = em
aC:
	cI = *(*int64)(unsafe.Add(a, uint32(aE+aC)))
	if cI&-8796093022208 != -1618481116086272 {
		bK = aE
		goto aD
	}
	en = Fn2644(m, base.I32_wrap_i64(cI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(en)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cJ
	gt = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = gt
	Fn2641(m, aA, aD, k)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = eo
aD:
	bL = aD + 1
	if D != bL {
		aC = aC + 8
		aD = bL
		aE = bK
		goto aC
	}
aB:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(aA)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cK
	gu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gw
	Fn1501(m, b+3072, b+416, 1060352, b+400)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
aE:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gy
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if eq == 0 {
		goto aF
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gA
	Fn2675(m, b+880, b+384, 68616, 1168856)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gG
	Fn1729(m, b+896, b+368, b+352, b+336)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
aG:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cS
	goto s
av:
	ed = Fn2566(m, bE, 7)
	a = m.M
	S = ed
	goto aw
ax:
	bH = bF
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bI)
	goto aE
aF:
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	aF = u * 12
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	et = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[5])))
	if uint32(et) <= uint32(U) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4]))) = U + bN
	eu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eu+int32(uint32(U)>>4)))) = uint8(bM)
	E = U
aI:
	V = d + E
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	gH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gI
	bO = b + 320
	f = *(*float64)(unsafe.Add(a, uint32(bO)))
	cL = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	cM = cL + -1
	if 3 < uint64(cM) {
		goto i
	}
	switch base.I32_wrap_i64(cM) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aJ
	}
	cN = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cN) {
		goto aK
	}
	cO = cN
aL:
	ak = cO
u:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = ez + E
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if ak == 0 {
		goto aM
	}
	cQ = ak
aN:
	*(*int64)(unsafe.Add(a, uint32(bS+ey)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(E)
	cR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gL
	Fn1264(m, b+3104, b+304, b+288)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gN
	goto aG
aH:
	ev = Fn2566(m, bN, bM)
	a = m.M
	E = ev
	goto aI
i:
	ak = cL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto u
aJ:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
aO:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aP:
	ak = base.I64_extend_i32_u(bR) | -2212217395085312
	goto u
aK:
	cO = 9221120237041090560
	goto aL
v:
	ew = 0
	bP = Fn2544(m, ew, 4)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bP + ex
	cP = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(f, float64(0))
	if uint64(cP) < 4294967296 {
		goto aQ
	}
	bQ = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bQ
	bR = bP
	goto aP
aQ:
	bQ = 1
	goto aR
aM:
	cQ = -2243003720663040
	goto aN
D:
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ho
	Fn2675(m, b+864, b+256, 68616, 1471256)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	hM = *(*float64)(unsafe.Add(a, uint32(l3)))
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ck = b + 848
	fp = 2
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[3]))))
	aV = cl * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	fq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(fq) <= uint32(ae) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = ae + cm
	fr = *(*int32)(unsafe.Add(a, _consts[6]))
	fs = 7
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(ae)>>4)))) = uint8(fs)
	af = ae
aT:
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_convert_i32_u(af)
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = fv + af
	*(*uint16)(unsafe.Add(a, uint32(ag)+2)) = uint16(fp)
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(fu)
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = 65536
	cn = af + 16
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto aU
	}
	cp = co
aV:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cp
	hN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	x = d + base.I32_trunc_sat_f64_u(hN)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(hp)
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(fw)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = a7
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = hM
	fx = 2
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(fx)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if cq != 0 {
		goto aW
	}
	fy = 0
	fz = m.G0
	o = fz - 32
	m.G0 = o
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[49])))
	aW = Fn2635(m, I, I)
	a = m.M
	cr = I << 3
	if cr == fy {
		goto aX
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*int32)(unsafe.Add(a, uint32(aX+aW)+4))
	base.MemoryCopy(m, aX+fB, aX+112208, cr)
aX:
	if I < 1 {
		goto aY
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = 112208
	aZ = fC
	a0 = fD
aZ:
	c7 = *(*int64)(unsafe.Add(a, uint32(a0+aY)))
	if c7&-8796093022208 != -1618481116086272 {
		cs = a0
		goto a0
	}
	fE = Fn2644(m, base.I32_wrap_i64(c7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(fE)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = c8
	hq = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = hq
	Fn2641(m, aW, aZ, o)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = fF
a0:
	ct = aZ + 1
	if I != ct {
		aY = aY + 8
		aZ = ct
		a0 = cs
		goto aZ
	}
aY:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aW)
	c9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	hr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ht
	Fn1501(m, b+3104, b+240, 1169072, b+224)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
a1:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hw
	Fn1729(m, b+3104, b+208, b+192, b+176)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto f
E:
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hc
	b3 = b + 960
	eY = 2
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[3]))))
	aN = b4 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if uint32(eZ) <= uint32(Z) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = Z + b5
	e0 = *(*int32)(unsafe.Add(a, _consts[6]))
	e1 = 7
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(Z)>>4)))) = uint8(e1)
	aa = Z
a3:
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_convert_i32_u(aa)
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = e4 + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(eY)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(e3)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	b6 = aa + 16
	b7 = 2147483647
	if uint32(b6) < uint32(b7) {
		goto a4
	}
	b8 = b7
a5:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = b8
	hK = *(*float64)(unsafe.Add(a, uint32(b)+960))
	w = d + base.I32_trunc_sat_f64_u(hK)
	hd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(hd)
	e5 = 72
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(e5)
	hL = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = hL
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = a7
	e6 = 2
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(e6)
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if b9 != 0 {
		goto a6
	}
	e7 = 0
	e8 = m.G0
	n = e8 - 32
	m.G0 = n
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[51])))
	aO = Fn2635(m, G, G)
	a = m.M
	ca = G << 3
	if ca == e7 {
		goto a7
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	fa = *(*int32)(unsafe.Add(a, uint32(aP+aO)+4))
	base.MemoryCopy(m, aP+fa, aP+94928, ca)
a7:
	if G < 1 {
		goto a8
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = 94928
	aR = fb
	aS = fc
a9:
	cX = *(*int64)(unsafe.Add(a, uint32(aS+aQ)))
	if cX&-8796093022208 != -1618481116086272 {
		cb = aS
		goto ba
	}
	fd = Fn2644(m, base.I32_wrap_i64(cX))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(fd)
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cY
	he = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = he
	Fn2641(m, aO, aR, n)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = fe
ba:
	cc = aR + 1
	if G != cc {
		aQ = aQ + 8
		aR = cc
		aS = cb
		goto a9
	}
a8:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aO)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	hf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	Fn1501(m, b+3104, b+64, 1060640, b+48)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
bb:
	cd = 72
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	aT = u * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	if uint32(fg) <= uint32(ac) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4]))) = ac + ce
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(ac)>>4)))) = uint8(cd)
	H = ac
bd:
	ad = d + H
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	hi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hj
	cf = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(cf)))
	c0 = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto j
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto be
	}
	c2 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(c2) {
		goto bf
	}
	c3 = c2
bg:
	al = c3
w:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = fm + H
	*(*int32)(unsafe.Add(a, uint32(cj))) = 1
	if al == 0 {
		goto bh
	}
	c5 = al
bi:
	*(*int64)(unsafe.Add(a, uint32(cj+fl)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(H)
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hk
	Fn1264(m, b+3104, b+16, b)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto f
F:
	eK = Fn2566(m, bV, 7)
	a = m.M
	X = eK
	goto G
H:
	bY = bW
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bZ)
	goto O
a2:
	e2 = Fn2566(m, b5, 7)
	a = m.M
	aa = e2
	goto a3
a4:
	b8 = b6
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(b9)
	goto bb
bc:
	fi = Fn2566(m, ce, cd)
	a = m.M
	H = fi
	goto bd
j:
	al = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
be:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
bj:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bk:
	al = base.I64_extend_i32_u(ci) | -2212217395085312
	goto w
bf:
	c3 = 9221120237041090560
	goto bg
x:
	fj = 0
	cg = Fn2544(m, fj, 4)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = cg + fk
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(g, float64(0))
	if uint64(c4) < 4294967296 {
		goto bl
	}
	ch = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ch
	ci = cg
	goto bk
bl:
	ch = 1
	goto bm
bh:
	c5 = -2243003720663040
	goto bi
aS:
	ft = Fn2566(m, cm, 7)
	a = m.M
	af = ft
	goto aT
aU:
	cp = cn
	goto aV
aW:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(cq)
	goto a1
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, A, e, k, aC, l, q, aD, B, C, D, aE, aF int32
	var aG, aH, E, n, aI, o, r, aJ, F, G, H, aK, aL, g, aM, aN int32
	var I, aO, J, aP, aQ, aR, aS, aT, s, K, h, L, t, aU, aV, aW int32
	var N, aX, aY, aZ, a0, a1, O, P, a2, a3, Q, R, a4, a5, a6, a7 int32
	var u, a8, S, p, a9, ba, v, bb, bc, bd, be int32
	var c, bf, bg, bh, bi, w, T, bj, bk, bl, bm, U, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, V, W, bx, by, bz, bA, bB, X, d, Y int64
	var bC, bD, bE, bF, bG, bH, bI, Z, bJ, bK, bL, x, bM, bN, bO, bP int64
	var i, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, aa, ab, b6, ac, b7, b8, b9, ad, ae, af, ag, ca, cb, cc, cd int64
	var ce, cf, ah, ai, cg, ch, ci, cj, ck, cl, cm, cn, aj, ak, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, al, am, an, c0, c1, c2, c3, c4, ao int64
	var c5, c6, c7, ap, aq, c8, c9, da, y, f, ar, db, z, as, at, au float64
	var av, aw, ax, j, ay float64
	az = m.G0
	b = az - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+1152)) < 131073 {
		goto g
	}
	Fn947(m, b+1152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	c = 0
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
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bf == 7 {
		goto t
	}
	k = A
u:
	if k == 0 {
		l = A
		goto v
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = aC
v:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[52])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	B = e + aD
	C = q & 65535
	D = C << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bg
	c6 = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = c6
w:
	w = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	T = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	if base.I32_wrap_i64(w) != 7 {
		goto x
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto c
	}
x:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	Fn1733(m, b+928, b+768, b+752)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(U+-1) {
		goto y
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto i
	}
c:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 0 {
		goto z
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
A:
	m.G0 = b + 3216
	return
a:
	return
t:
	k = base.I32_trunc_sat_f64_u(c5)
	goto u
h:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	Fn1571(m, b+3200, b+784, 91808, 1291040)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto w
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	Fn1748(m, b+3200, b+720, b+704)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt == 7 {
		goto B
	}
	n = E
C:
	if n == 0 {
		o = E
		goto D
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = aI
D:
	if o == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[53])))
	if int32(uint32(r)>>16) != o {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	F = e + aJ
	G = r & 65535
	H = G << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bu
	c9 = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = c9
E:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	Fn2675(m, b+1104, b+672, 87720, 1291184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = by
	g = e + l1
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	da = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = da
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bz
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	I = Fn2544(m, aM, 6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	J = I + aO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 133
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(I)
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	Fn843(m, b+3200, b+656, l1, b+640, b+624, b+608, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	y = base.F64_convert_i32_u(l1)
	f = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = f
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	ar = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ar
	if Z != 72 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ar))))
	x = 1
	z = base.F64_convert_i32_u(aQ)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = x
	if x != 1 {
		goto H
	}
	if base.F64_lt(f, z) != 0 {
		goto l
	}
I:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	ay = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(v)
	if v == 72 {
		goto J
	}
	if v == 0 {
		goto K
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
	Fn1577(m, b+3200, b+416, 304, b+400, 1291688, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
y:
	if U == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bo
	aG = Fn2550(m, b+736)
	a = m.M
	if aG == 0 {
		goto c
	}
	goto i
B:
	n = base.I32_trunc_sat_f64_u(c8)
	goto C
j:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	Fn1571(m, b+3200, b+688, 98424, 1291112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto E
F:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn1737(m, b+3200, b+512)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	db = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	x = bL
	z = db
	goto G
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = f
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	as = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto L
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_u(f)
M:
	if 2147483646 < uint32(h) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto n
	}
	L = base.I32_trunc_sat_f64_u(as)
	t = e + L
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aU) <= uint32(h) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aV) <= uint32(h) {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aW+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = i
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b6
	if base.I32_wrap_i64(ab) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(L)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	Fn1555(m, b+976, b+288, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
O:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	Fn2675(m, b+1072, b+272, 91840, 1291400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if ag != 1 {
		goto P
	}
	if af != 1 {
		goto b
	}
	if base.F64_ne(au, at) != 0 {
		goto b
	}
o:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	Fn2675(m, b+1056, b+224, 91864, 1291472)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if ai != 1 {
		goto Q
	}
	if ah != 1 {
		goto b
	}
	if base.F64_ne(aw, av) != 0 {
		goto b
	}
p:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	Fn2675(m, b+3200, b+176, 91976, 1291544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn2675(m, b+960, b+160, 91880, 1291616)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	Fn1729(m, b+3200, b+144, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	f = base.F64_add(f, float64(1))
	goto k
H:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	aS = Fn2669(m, b+496, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != -1 {
		goto I
	}
	goto l
d:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aa
	goto e
L:
	if s&127 != 67 {
		goto R
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	Fn1071(m, b+3200, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bZ
	goto f
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	K = 0
T:
	h = K
	goto M
S:
	K = -1
	goto T
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	Fn1730(m, b+992, b+320, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
N:
	if i&4398046511104 != 0 {
		N = b + 3200
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
R:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	Fn1730(m, b+3200, b+384, b+368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b5
	goto f
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	ax = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = y
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = base.I64_extend_i32_u(u)
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_add(j, float64(1))
	if u == 72 {
		goto U
	}
	if u != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = y
	Fn2564(m, 42, 67664)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	O = base.I32_wrap_i64(af)
	P = base.I32_wrap_i64(ag)
	if P&-129 != 67 {
		goto W
	}
	if O&-129 == 67 {
		goto X
	}
W:
	if P != O {
		goto b
	}
	if base.I32_trunc_sat_f64_u(au) == base.I32_trunc_sat_f64_u(at) {
		goto o
	}
	goto b
X:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	a2 = Fn2657(m, b+256, b+240)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto o
Q:
	Q = base.I32_wrap_i64(ah)
	R = base.I32_wrap_i64(ai)
	if R&-129 != 67 {
		goto Y
	}
	if Q&-129 == 67 {
		goto Z
	}
Y:
	if R != Q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aw) != base.I32_trunc_sat_f64_u(av) {
		goto b
	}
	goto p
Z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	a4 = Fn2657(m, b+208, b+192)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto p
q:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cV
	f = base.F64_add(f, float64(1))
	goto k
V:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	Fn1254(m, b+3200, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cT
	goto q
U:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto r
	}
	p = base.I32_trunc_sat_f64_u(j)
aa:
	if 2147483646 < uint32(p) {
		goto s
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto s
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	Fn2641(m, base.I32_trunc_sat_f64_u(ax), p, b+48)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
ab:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cL
	goto q
r:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ac
	}
	S = 0
ad:
	p = S
	goto aa
ac:
	S = -1
	goto ad
s:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	Fn1254(m, b+944, b+96, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto ab
K:
	Fn2564(m, 42, 67664)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ay))
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c2
	Fn1069(m, b+3200, b+464, b+448, b+432)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
z:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto A
}
func Fn1005(m *base.Module) {
	a := m.M
	var gw, b, bs, bt, aI, T, gx, gy, gz, gA, e, gB, bu, gC, bv, gD int32
	var bw, gE, bx, by, aJ, U, gF, gG, gH, gI, V, gJ, gK, W, bz, bA int32
	var bB, gL, f, F, gM, gN, v, gO, O, aK, bC, aL, gP, gQ, gR, aM int32
	var aN, aO, gS, gT, bD, bE, gU, bF, d, bG, gV, bH, bI, bJ, gW, bK int32
	var bL, bM, gX, bN, bO, bP, gY, bQ, bR, bS, gZ, bT, bU, bV, g0, bW int32
	var bX, bY, g1, bZ, b0, b1, g2, b2, b3, b4, g3, b5, b6, b7, g4, b8 int32
	var b9, g5, ca, cb, aP, X, g6, g7, g8, g9, Y, ha, hb, Z, cc, cd int32
	var ce, c, hc, hd, he, hf, w, hg, P, aQ, cf, aR, hh, hi, hj, aS int32
	var aT, aU, hk, hl, cg, ch, hm, hn, ho, hp, x, hq, Q, R, ci, aV int32
	var hr, hs, ht, aW, aX, aY, hu, hv, cj, ck, aa, B, hw, g, cl, aZ int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cm, hK, cn int32
	var co, hL, hM, hN, hO, hP, cp, cq, a0, ab, hQ, hR, hS, hT, G, hU int32
	var cr, hV, cs, hW, ct, hX, cu, hY, cv, cw, hZ, cx, cy, a1, ac, h0 int32
	var h1, h2, h3, ad, h4, h5, ae, cz, cA, cB, C, h6, cC, h7, h8, y int32
	var h9, S, a2, cD, a3, ia, ib, ic, a4, a5, a6, id, ie, cE, cF, ig int32
	var ih, ii, ij, ik, il, cG, cH, im, cI, in, io, ip, iq, cJ, cK, a7 int32
	var af, ir, is, it, iu, z, cL, iv, ag, iw, cM, cN, a8, ah, ix, iy int32
	var iz, iA, H, cO, iB, ai, cP, iC, cQ, iD, a9, cR, cS, iE, iF, cT int32
	var cU, iG, cV, iH, ba, cW, cX, iI, cY, iJ, cZ, c0, bb, aj, iK, iL int32
	var iM, iN, I, c1, iO, ak, c2, iP, c3, iQ, bc, c4, c5, iR, iS, c6 int32
	var c7, iT, c8, iU, bd, c9, da, iV, db, iW, dc, dd, be, al, iX, iY int32
	var iZ, i0, J, de, i1, am, df, i2, dg, i3, bf, dh, di, i4, i5, dj int32
	var dk, i6, dl, i7, bg, dm, dn, i8, do, dp, dq, dr, bh, an, i9, ja int32
	var jb, jc, K, ds, jd, ao, dt, je, du, jf, bi, dv, dw, jg, jh, dx int32
	var dy, ji, dz, jj, bj, dA, dB, jk, dC, jl, jm, jn, jo, jp, jq, dD int32
	var dE, dF, bk, ap, jr, js, jt, D, aq, dG, ju, dH, jv, bl, dI, dJ int32
	var jw, jx, dK, dL, jy, dM, jz, bm, dN, dO, jA, dP, dQ, jB, dR, jC int32
	var bn, dS, dT, jD, dU, jE, dV, dW, dX, bo, ar, jF, jG, jH, L, as int32
	var dY, jI, dZ, jJ, bp, d0, d1, jK, jL, d2, d3, jM, d4, jN, bq, d5 int32
	var d6, jO, d7, jP int32
	var jQ, d8, d9, ea, eb, ec, jR, ed, jS, jT, jU, jV, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u float64
	var at, ee, ef, jW, eg, jX, jY, jZ, j0, j1, eh, ei, j2, ej, j3, j4 int64
	var j5, j6, j7, ek, el, j8, em, E, en, eo, ep, j9, ka, br, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var eq, er, es, kt, et, ku, kv, kw, kx, ky, kz, kA, kB, kC, N, eu int64
	var ev, ew, ex, ey, kD, kE, kF, kG, ez, eA, eB, kH, kI, kJ, eC, eD int64
	var eE, eF, kK, kL, eG, eH, eI, eJ, eK, au, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, av, eT, eU, kM, kN, kO, eV, eW, eX, eY, eZ, aw, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, ax, e8, e9, kP, kQ, kR, fa, fb, fc, fd int64
	var fe, ay, ff, fg, fh, fi, fj, fk, fl, fm, az, fn, fo, kS, kT, kU int64
	var fp, fq, fr, fs, ft, aA, fu, fv, fw, fx, fy, fz, fA, fB, aB, fC int64
	var aC, kV, fD, fE, fF, fG, kW, kX, kY, A, fH, fI, fJ, fK, fL, kZ int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aD, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, aE, f4, f5, f6, f7, f8, f9, ga, gb, aF, gc, gd, k0 int64
	var k1, k2, ge, gf, gg, gh, gi, gj, gk, aG, gl, gm, gn, gp, gq, gr int64
	var gs, gt, aH, gu, gv, k3, k4, k5 int64
	_, _, _, _, _, _, _, _, _ = hn, hG, hH, ii, ij, jm, jn, jp, jq
	gw = m.G0
	b = gw - 1376
	m.G0 = b
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[3]))))
	aI = bs * 12
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	if uint32(gx) <= uint32(T) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))) = T + bt
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(T)>>4)))) = uint8(gz)
	e = T
R:
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gB+e))) = 0
	bu = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = gC + e + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gD+e)+4)) = 1
	bw = b + 1360
	gE = 4
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[3]))))
	aJ = bx * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	if uint32(gF) <= uint32(U) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = U + by
	gG = *(*int32)(unsafe.Add(a, _consts[6]))
	gH = 7
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(U)>>4)))) = uint8(gH)
	V = U
T:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_convert_i32_u(V)
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gK + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gE)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gJ)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bz = V + 16
	bA = 2147483647
	if uint32(bz) < uint32(bA) {
		goto U
	}
	bB = bA
V:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bB
	gL = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	F = f + base.I32_trunc_sat_f64_u(jQ)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 33686018
	gM = 4
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gM)
	gN = m.G0
	v = gN - 32
	m.G0 = v
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[59])))
	aK = Fn2635(m, O, O)
	a = m.M
	bC = O << 3
	if bC == gL {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gP = *(*int32)(unsafe.Add(a, uint32(aL+aK)+4))
	base.MemoryCopy(m, aL+gP, aL+64088, bC)
W:
	if O < 1 {
		goto X
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = 64088
	aN = gQ
	aO = gR
Y:
	ee = *(*int64)(unsafe.Add(a, uint32(aO+aM)))
	if ee&-8796093022208 != -1618481116086272 {
		bD = aO
		goto Z
	}
	gS = Fn2644(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(gS)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ef
	jW = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = jW
	Fn2641(m, aK, aN, v)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = gT
Z:
	bE = aN + 1
	if O != bE {
		aM = aM + 8
		aN = bE
		aO = bD
		goto Y
	}
X:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aK)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eg
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jZ
	Fn1501(m, b+1344, b+784, 1049752, b+768)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bF = 0
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, _consts[60])) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, _consts[61])) = j1
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	bG = Fn2544(m, bF, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = bG + gV
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	d8 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d8
	bI = 0
	bJ = Fn2544(m, bI, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = bJ + gW
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	d9 = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d9
	bL = 0
	bM = Fn2544(m, bL, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = bM + gX
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = d + 29
	bO = 0
	bP = Fn2544(m, bO, 6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = bP + gY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	ea = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ea
	bR = 0
	bS = Fn2544(m, bR, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + gZ
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	eb = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eb
	bU = 0
	bV = Fn2544(m, bU, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV + g0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW))) = d + 32
	bX = 0
	bY = Fn2544(m, bX, 6)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = bY + g1
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d + 33
	b0 = 0
	b1 = Fn2544(m, b0, 6)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = b1 + g2
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d + 34
	b3 = 0
	b4 = Fn2544(m, b3, 6)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = b4 + g3
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	ec = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ec
	b6 = 0
	b7 = Fn2544(m, b6, 6)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + g4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = d + 37
	b9 = b + 1280
	g5 = 16
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[3]))))
	aP = ca * 12
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	if uint32(g6) <= uint32(X) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))) = X + cb
	g7 = *(*int32)(unsafe.Add(a, _consts[6]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(X)>>4)))) = uint8(g8)
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(Y)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = hb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cc = Y + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto ac
	}
	ce = cd
ad:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ce
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c = f + base.I32_trunc_sat_f64_u(jR)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eb
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = ec
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(b7)
	hc = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(hc)
	hd = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hd)
	he = 0
	hf = m.G0
	w = hf - 32
	m.G0 = w
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[64])))
	aQ = Fn2635(m, P, P)
	a = m.M
	cf = P << 3
	if cf == he {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	hh = *(*int32)(unsafe.Add(a, uint32(aR+aQ)+4))
	base.MemoryCopy(m, aR+hh, aR+64696, cf)
ae:
	if P < 1 {
		goto af
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = 64696
	aT = hi
	aU = hj
ag:
	eh = *(*int64)(unsafe.Add(a, uint32(aU+aS)))
	if eh&-8796093022208 != -1618481116086272 {
		cg = aU
		goto ah
	}
	hk = Fn2644(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(hk)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ei
	j2 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = j2
	Fn2641(m, aQ, aT, w)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = hl
ah:
	ch = aT + 1
	if P != ch {
		aS = aS + 8
		aT = ch
		aU = cg
		goto ag
	}
af:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aQ)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ej
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j5
	Fn1501(m, b+1232, b+752, 1049752, b+736)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = 8
	*(*int64)(unsafe.Add(a, _consts[65])) = 6
	ho = 0
	*(*int64)(unsafe.Add(a, _consts[66])) = 4679329073279795200
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[67])) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[68])) = j7
	hp = m.G0
	x = hp - 32
	m.G0 = x
	hq = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[69])))
	R = Fn2635(m, Q, Q)
	a = m.M
	ci = Q << 3
	if ci == ho {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	hr = *(*int32)(unsafe.Add(a, uint32(aV+R)+4))
	base.MemoryCopy(m, aV+hr, aV+64872, ci)
ai:
	if Q < 1 {
		goto aj
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = 64872
	aX = hs
	aY = ht
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if ek&-8796093022208 != -1618481116086272 {
		cj = aY
		goto al
	}
	hu = Fn2644(m, base.I32_wrap_i64(ek))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(hu)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = el
	j8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = j8
	Fn2641(m, R, aX, x)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = hv
al:
	ck = aX + 1
	if Q != ck {
		aW = aW + 8
		aX = ck
		aY = cj
		goto ak
	}
aj:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	ed = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ed
	aa = f + e
	B = 0
am:
	hw = *(*int32)(unsafe.Add(a, uint32(f+R)))
	if hw <= B {
		goto an
	}
	g = b + 1232
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cl + R
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(hx) <= uint32(B) {
		goto ao
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(B) < uint32(hy) {
		goto ap
	}
ao:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(g))) = em
b:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(eo) != 0 {
		br = eo
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ed
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j9
	Fn1555(m, b+1232, b+144, B)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	br = ka
aq:
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[70])) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = jS
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, _consts[71])) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = br
	hB = Fn1372(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hB)
	hD = *(*int32)(unsafe.Add(a, _consts[70]))
	if hD != 1 {
		goto ar
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kf
	Fn1249(m, b+1312, b+96, b+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
as:
	hG = 0
	km = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, _consts[72])) = km
	hH = 8
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, _consts[73])) = kn
	jT = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = jT
	ko = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(ko)
	hI = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(hI) < 3 {
		goto c
	}
	hJ = 0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	if cm == hJ {
		goto c
	}
	if uint32(e) < uint32(cm) {
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = int32(uint32(e) >> 5)
	co = hK + cn&134217472 + cn&224
	kp = *(*int64)(unsafe.Add(a, uint32(co)))
	kq = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if kp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(kq^-1) == 0 {
		goto c
	}
at:
	hL = *(*int32)(unsafe.Add(a, _consts[9]))
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(e)>>9)))) = uint8(hM)
c:
	hN = Fn1372(m)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kr
	ks = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hN)
	jU = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[3]))))
	a0 = cp * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	if uint32(hQ) <= uint32(ab) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4]))) = ab + cq
	hR = *(*int32)(unsafe.Add(a, _consts[6]))
	hS = 37
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(ab)>>4)))) = uint8(hS)
	G = ab
av:
	hU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hU+G))) = e
	cr = 0
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = hV + G + cr
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+16)) = uint8(cr)
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hW+G)+4)) = 1
	ct = f + G
	*(*uint8)(unsafe.Add(a, uint32(ct)+16)) = uint8(hP)
	*(*float64)(unsafe.Add(a, uint32(ct)+8)) = jU
	hX = 0
	cu = Fn2544(m, hX, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = cu + hY
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cv))) = d + 40
	cw = b + 1296
	hZ = 4
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[3]))))
	a1 = cx * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(h0) <= uint32(ac) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = ac + cy
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(ac)>>4)))) = uint8(h2)
	ad = ac
ax:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ad)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = h5 + ad
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 65536
	cz = ad + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto ay
	}
	cB = cA
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cB
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	C = f + base.I32_trunc_sat_f64_u(jV)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 33686022
	eq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eq
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = base.F64_convert_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = eq
	h6 = 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h6)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if cC != 0 {
		goto aA
	}
	h7 = 0
	h8 = m.G0
	y = h8 - 32
	m.G0 = y
	h9 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[75])))
	a2 = Fn2635(m, S, S)
	a = m.M
	cD = S << 3
	if cD == h7 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ia = *(*int32)(unsafe.Add(a, uint32(a3+a2)+4))
	base.MemoryCopy(m, a3+ia, a3+64920, cD)
aB:
	if S < 1 {
		goto aC
	}
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = 64920
	a5 = ib
	a6 = ic
aD:
	er = *(*int64)(unsafe.Add(a, uint32(a6+a4)))
	if er&-8796093022208 != -1618481116086272 {
		cE = a6
		goto aE
	}
	id = Fn2644(m, base.I32_wrap_i64(er))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(id)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = es
	kt = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = kt
	Fn2641(m, a2, a5, y)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = ie
aE:
	cF = a5 + 1
	if S != cF {
		a4 = a4 + 8
		a5 = cF
		a6 = cE
		goto aD
	}
aC:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a2)
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kw
	Fn1501(m, b+1232, b+64, 1050192, b+48)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
aF:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kC
	Fn1268(m, b+1232, b+32, b+16, b)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	B = B + 1
	goto am
Q:
	gA = Fn2566(m, bt, 37)
	a = m.M
	e = gA
	goto R
S:
	gI = Fn2566(m, by, 7)
	a = m.M
	V = gI
	goto T
U:
	bB = bz
	goto V
a:
	return
aa:
	g9 = Fn2566(m, cb, 7)
	a = m.M
	Y = g9
	goto ab
ac:
	ce = cc
	goto ad
an:
	ii = 8
	N = 6
	*(*int64)(unsafe.Add(a, _consts[76])) = N
	ij = 0
	*(*int64)(unsafe.Add(a, _consts[77])) = 4679330722547236864
	*(*int64)(unsafe.Add(a, _consts[78])) = N
	*(*int64)(unsafe.Add(a, _consts[79])) = 4679332371814678528
	*(*int64)(unsafe.Add(a, _consts[80])) = N
	*(*int64)(unsafe.Add(a, _consts[81])) = 4679332921570492416
	*(*int64)(unsafe.Add(a, _consts[82])) = N
	*(*int64)(unsafe.Add(a, _consts[83])) = 4679333471326306304
	eu = 4683013536744472576
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	ev = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ew
	Fn1267(m, b+1344, b+720, b+704, 132808088)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ex
	ey = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ex
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kG
	Fn1564(m, b+1232, b+688, b+672, b+656, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cG = 0
	cH = Fn2544(m, cG, 6)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = cH + im
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI))) = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cH)
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = 4679084981698428928
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eA
	eB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kJ
	Fn1212(m, b+1232, b+640, b+624, b+608)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eC = 4679338419128631296
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	eD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	Fn997(m, b+1232, b+592)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eE = 4679189435303067648
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	Fn998(m, b+1232, b+576)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[3]))))
	a7 = cJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	ir = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	if uint32(ir) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4]))) = af + cK
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	it = 72
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(af)>>4)))) = uint8(it)
	z = af
aH:
	cL = 0
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = iv + z
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	iw = 2
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[3]))))
	a8 = cM * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	ix = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	if uint32(ix) <= uint32(ah) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4]))) = ah + cN
	iy = *(*int32)(unsafe.Add(a, _consts[6]))
	iz = 72
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(ah)>>4)))) = uint8(iz)
	H = ah
aJ:
	cO = 0
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = iB + H
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	kK = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kK
	kL = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kL
	cP = b + 560
	h = *(*float64)(unsafe.Add(a, uint32(cP)))
	eG = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto d
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aK
	}
	eI = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(eI) {
		goto aL
	}
	eJ = eI
aM:
	au = eJ
q:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = iF + H
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1
	if au == 0 {
		goto aN
	}
	eL = au
aO:
	*(*int64)(unsafe.Add(a, uint32(cT+iE)+16)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eM
	eN = 4679049797326340096
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	cU = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(cU)))
	eO = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	eP = eO + -1
	if 3 < uint64(eP) {
		goto e
	}
	switch base.I32_wrap_i64(eP) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aP
	}
	eQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eQ) {
		goto aQ
	}
	eR = eQ
aR:
	av = eR
r:
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = iI + H
	*(*int32)(unsafe.Add(a, uint32(cY))) = 2
	if av == 0 {
		goto aS
	}
	eT = av
aT:
	*(*int64)(unsafe.Add(a, uint32(cY+8)+16)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	eU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eU
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kM
	Fn2641(m, z, 0, b+528)
	a = m.M
	iJ = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[3]))))
	bb = cZ * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	iK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if uint32(iK) <= uint32(aj) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4]))) = aj + c0
	iL = *(*int32)(unsafe.Add(a, _consts[6]))
	iM = 72
	*(*uint8)(unsafe.Add(a, uint32(iL+int32(uint32(aj)>>4)))) = uint8(iM)
	I = aj
aV:
	c1 = 0
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = iO + I
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	kN = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kN
	kO = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kO
	c2 = b + 512
	j = *(*float64)(unsafe.Add(a, uint32(c2)))
	eV = *(*int64)(unsafe.Add(a, uint32(c2)+8))
	eW = eV + -1
	if 3 < uint64(eW) {
		goto f
	}
	switch base.I32_wrap_i64(eW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	eX = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eX) {
		goto aX
	}
	eY = eX
aY:
	aw = eY
s:
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = iS + I
	*(*int32)(unsafe.Add(a, uint32(c6))) = 1
	if aw == 0 {
		goto aZ
	}
	e0 = aw
a0:
	*(*int64)(unsafe.Add(a, uint32(c6+iR)+16)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e1
	e2 = 4679198231396089856
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	c7 = b + 496
	k = *(*float64)(unsafe.Add(a, uint32(c7)))
	e3 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto g
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	e5 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e5) {
		goto a2
	}
	e6 = e5
a3:
	ax = e6
t:
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	db = iV + I
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	if ax == 0 {
		goto a4
	}
	e8 = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(db+8)+16)) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(I)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kP
	Fn2641(m, z, 1, b+480)
	a = m.M
	iW = 2
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[3]))))
	be = dc * 12
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4])))
	iX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	if uint32(iX) <= uint32(al) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4]))) = al + dd
	iY = *(*int32)(unsafe.Add(a, _consts[6]))
	iZ = 72
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(al)>>4)))) = uint8(iZ)
	J = al
a7:
	de = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = i1 + J
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	kQ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kQ
	kR = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kR
	df = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(df)))
	fa = *(*int64)(unsafe.Add(a, uint32(df)+8))
	fb = fa + -1
	if 3 < uint64(fb) {
		goto h
	}
	switch base.I32_wrap_i64(fb) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a8
	}
	fc = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(fc) {
		goto a9
	}
	fd = fc
ba:
	ay = fd
u:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = i5 + J
	*(*int32)(unsafe.Add(a, uint32(dj))) = 1
	if ay == 0 {
		goto bb
	}
	ff = ay
bc:
	*(*int64)(unsafe.Add(a, uint32(dj+i4)+16)) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fh = 4679204828465856512
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fg
	dk = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dk)))
	fi = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto i
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bd
	}
	fk = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(fk) {
		goto be
	}
	fl = fk
bf:
	az = fl
v:
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	do = i8 + J
	*(*int32)(unsafe.Add(a, uint32(do))) = 2
	if az == 0 {
		goto bg
	}
	fn = az
bh:
	*(*int64)(unsafe.Add(a, uint32(do+8)+16)) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(J)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kS
	dp = 2
	Fn2641(m, z, dp, b+432)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[3]))))
	bh = dq * 12
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	if uint32(i9) <= uint32(an) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4]))) = an + dr
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	jb = 72
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(an)>>4)))) = uint8(jb)
	K = an
bj:
	ds = 0
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = jd + K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	kT = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kT
	kU = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kU
	dt = b + 416
	o = *(*float64)(unsafe.Add(a, uint32(dt)))
	fp = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	fq = fp + -1
	if 3 < uint64(fq) {
		goto j
	}
	switch base.I32_wrap_i64(fq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bk
	}
	fr = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fr) {
		goto bl
	}
	fs = fr
bm:
	aA = fs
w:
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = jh + K
	*(*int32)(unsafe.Add(a, uint32(dx))) = 1
	if aA == 0 {
		goto bn
	}
	fu = aA
bo:
	*(*int64)(unsafe.Add(a, uint32(dx+jg)+16)) = fu
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fv
	fw = 4679207027489112064
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	dy = b + 400
	p = *(*float64)(unsafe.Add(a, uint32(dy)))
	fx = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	fy = fx + -1
	if 3 < uint64(fy) {
		goto k
	}
	switch base.I32_wrap_i64(fy) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	fz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fz) {
		goto bq
	}
	fA = fz
br:
	aB = fA
x:
	jk = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = jk + K
	*(*int32)(unsafe.Add(a, uint32(dC))) = 2
	if aB == 0 {
		goto bs
	}
	fC = aB
bt:
	*(*int64)(unsafe.Add(a, uint32(dC+8)+16)) = fC
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(K)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	kV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kV
	Fn2641(m, z, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	fD = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fD
	fE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kW
	Fn1111(m, b+1232, b+368, b+352, b+336)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = 8
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[92])) = kX
	jn = 0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[93])) = kY
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	fH = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	fK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	Fn1736(m, b+1232, b+320, b+304, b+288, b+272)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = 8
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[94])) = fL
	jq = 0
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[95])) = kZ
	fM = 1
	*(*int64)(unsafe.Add(a, _consts[96])) = fM
	fN = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[97])) = fN
	*(*int64)(unsafe.Add(a, _consts[98])) = fM
	*(*int64)(unsafe.Add(a, _consts[99])) = fN
	*(*uint32)(unsafe.Add(a, _consts[100])) = uint32(fL)
	dD = 72
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[3]))))
	bk = dE * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	if uint32(jr) <= uint32(ap) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4]))) = ap + dF
	js = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(ap)>>4)))) = uint8(dD)
	D = ap
bv:
	aq = f + D
	fO = 3
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	fP = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	dG = b + 256
	q = *(*float64)(unsafe.Add(a, uint32(dG)))
	fR = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	fS = fR + -1
	if uint64(fO) < uint64(fS) {
		goto l
	}
	switch base.I32_wrap_i64(fS) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bw
	}
	fT = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fT) {
		goto bx
	}
	fU = fT
by:
	aD = fU
y:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = jx + D
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	if aD == 0 {
		goto bz
	}
	fW = aD
bA:
	*(*int64)(unsafe.Add(a, uint32(dK+jw)+16)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fX
	fY = 4679176241163534336
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	dL = b + 240
	r = *(*float64)(unsafe.Add(a, uint32(dL)))
	fZ = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	f0 = fZ + -1
	if 3 < uint64(f0) {
		goto m
	}
	switch base.I32_wrap_i64(f0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bB
	}
	f1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(f1) {
		goto bC
	}
	f2 = f1
bD:
	aE = f2
z:
	jA = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = jA + D
	*(*int32)(unsafe.Add(a, uint32(dP))) = 2
	if aE == 0 {
		goto bE
	}
	f4 = aE
bF:
	*(*int64)(unsafe.Add(a, uint32(dP+8)+16)) = f4
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	f6 = 4679216923093762048
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f5
	dQ = b + 224
	s = *(*float64)(unsafe.Add(a, uint32(dQ)))
	f7 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	f8 = f7 + -1
	if 3 < uint64(f8) {
		goto n
	}
	switch base.I32_wrap_i64(f8) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bG
	}
	f9 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f9) {
		goto bH
	}
	ga = f9
bI:
	aF = ga
A:
	jD = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = jD + D
	*(*int32)(unsafe.Add(a, uint32(dU))) = 3
	if aF == 0 {
		goto bJ
	}
	gc = aF
bK:
	*(*int64)(unsafe.Add(a, uint32(dU+16)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	gd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k0
	Fn999(m, b+1232, b+208)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[101])) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[102])) = k2
	dV = 72
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[3]))))
	bo = dW * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	jF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	if uint32(jF) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4]))) = ar + dX
	jG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(ar)>>4)))) = uint8(dV)
	L = ar
bM:
	as = f + L
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ge = 4679215823582134272
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	dY = b + 192
	t = *(*float64)(unsafe.Add(a, uint32(dY)))
	gg = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	gh = gg + -1
	if 3 < uint64(gh) {
		goto o
	}
	switch base.I32_wrap_i64(gh) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bN
	}
	gi = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gi) {
		goto bO
	}
	gj = gi
bP:
	aG = gj
B:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = jL + L
	*(*int32)(unsafe.Add(a, uint32(d2))) = 1
	if aG == 0 {
		goto bQ
	}
	gl = aG
bR:
	*(*int64)(unsafe.Add(a, uint32(d2+jK)+16)) = gl
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gm
	gn = 4679220221628645376
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gm
	d3 = b + 176
	u = *(*float64)(unsafe.Add(a, uint32(d3)))
	gp = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	gq = gp + -1
	if 3 < uint64(gq) {
		goto p
	}
	switch base.I32_wrap_i64(gq) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bS
	}
	gr = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gr) {
		goto bT
	}
	gs = gr
bU:
	aH = gs
C:
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = jO + L
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	if aH == 0 {
		goto bV
	}
	gu = aH
bW:
	*(*int64)(unsafe.Add(a, uint32(d7+8)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(L)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k3
	Fn999(m, b+1232, b+160)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[103])) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[104])) = k5
	m.G0 = b + 1376
	return
ap:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cl+hz+B<<3)))
	if E == 0 {
		en = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = en
		*(*int64)(unsafe.Add(a, uint32(g))) = en
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn2545(m, g, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
ar:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	Fn1249(m, b+1232, b+128, b+112)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kl
	goto as
au:
	hT = Fn2566(m, cq, 37)
	a = m.M
	G = hT
	goto av
aw:
	h3 = Fn2566(m, cy, 7)
	a = m.M
	ad = h3
	goto ax
ay:
	cB = cz
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(cC)
	goto aF
aG:
	iu = Fn2566(m, cK, 72)
	a = m.M
	z = iu
	goto aH
aI:
	iA = Fn2566(m, cN, 72)
	a = m.M
	H = iA
	goto aJ
d:
	au = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
bX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bY:
	au = base.I64_extend_i32_u(cS) | -2212217395085312
	goto q
aL:
	eJ = 9221120237041090560
	goto aM
D:
	iC = 0
	cQ = Fn2544(m, iC, 4)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cQ + iD
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(h, float64(0))
	if uint64(eK) < 4294967296 {
		goto bZ
	}
	cR = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cR
	cS = cQ
	goto bY
bZ:
	cR = 1
	goto b0
aN:
	eL = -2243003720663040
	goto aO
e:
	av = eO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
aP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
b1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b2:
	av = base.I64_extend_i32_u(cX) | -2212217395085312
	goto r
aQ:
	eR = 9221120237041090560
	goto aR
E:
	iG = 0
	cV = Fn2544(m, iG, 4)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = cV + iH
	eS = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(i, float64(0))
	if uint64(eS) < 4294967296 {
		goto b3
	}
	cW = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cW
	cX = cV
	goto b2
b3:
	cW = 1
	goto b4
aS:
	eT = -2243003720663040
	goto aT
aU:
	iN = Fn2566(m, c0, 72)
	a = m.M
	I = iN
	goto aV
f:
	aw = eV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	aw = base.I64_extend_i32_u(c5) | -2212217395085312
	goto s
aX:
	eY = 9221120237041090560
	goto aY
F:
	iP = 0
	c3 = Fn2544(m, iP, 4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = c3 + iQ
	eZ = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(j, float64(0))
	if uint64(eZ) < 4294967296 {
		goto b7
	}
	c4 = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c4
	c5 = c3
	goto b6
b7:
	c4 = 1
	goto b8
aZ:
	e0 = -2243003720663040
	goto a0
g:
	ax = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
b9:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ca:
	ax = base.I64_extend_i32_u(da) | -2212217395085312
	goto t
a2:
	e6 = 9221120237041090560
	goto a3
G:
	iT = 0
	c8 = Fn2544(m, iT, 4)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = c8 + iU
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(e7) < 4294967296 {
		goto cb
	}
	c9 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c9
	da = c8
	goto ca
cb:
	c9 = 1
	goto cc
a4:
	e8 = -2243003720663040
	goto a5
a6:
	i0 = Fn2566(m, dd, 72)
	a = m.M
	J = i0
	goto a7
h:
	ay = fa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
a8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
cd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	di = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ce:
	ay = base.I64_extend_i32_u(di) | -2212217395085312
	goto u
a9:
	fd = 9221120237041090560
	goto ba
H:
	i2 = 0
	dg = Fn2544(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dg + i3
	fe = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(fe) < 4294967296 {
		goto cf
	}
	dh = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dh
	di = dg
	goto ce
cf:
	dh = 1
	goto cg
bb:
	ff = -2243003720663040
	goto bc
i:
	az = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
bd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
ch:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ci:
	az = base.I64_extend_i32_u(dn) | -2212217395085312
	goto v
be:
	fl = 9221120237041090560
	goto bf
I:
	i6 = 0
	dl = Fn2544(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dl + i7
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(n, float64(0))
	if uint64(fm) < 4294967296 {
		goto cj
	}
	dm = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dm
	dn = dl
	goto ci
cj:
	dm = 1
	goto ck
bg:
	fn = -2243003720663040
	goto bh
bi:
	jc = Fn2566(m, dr, 72)
	a = m.M
	K = jc
	goto bj
j:
	aA = fp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
bk:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
cl:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	dw = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cm:
	aA = base.I64_extend_i32_u(dw) | -2212217395085312
	goto w
bl:
	fs = 9221120237041090560
	goto bm
J:
	je = 0
	du = Fn2544(m, je, 4)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = du + jf
	ft = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(o, float64(0))
	if uint64(ft) < 4294967296 {
		goto cn
	}
	dv = 2
co:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	dw = du
	goto cm
cn:
	dv = 1
	goto co
bn:
	fu = -2243003720663040
	goto bo
k:
	aB = fx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
bp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cp:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	dB = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cq:
	aB = base.I64_extend_i32_u(dB) | -2212217395085312
	goto x
bq:
	fA = 9221120237041090560
	goto br
K:
	ji = 0
	dz = Fn2544(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dz + jj
	fB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(p, float64(0))
	if uint64(fB) < 4294967296 {
		goto cr
	}
	dA = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dA
	dB = dz
	goto cq
cr:
	dA = 1
	goto cs
bs:
	fC = -2243003720663040
	goto bt
bu:
	jt = Fn2566(m, dF, dD)
	a = m.M
	D = jt
	goto bv
l:
	aD = fR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
bw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
ct:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cu:
	aD = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto y
bx:
	fU = 9221120237041090560
	goto by
L:
	ju = 0
	dH = Fn2544(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = dH + jv
	fV = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(q, float64(0))
	if uint64(fV) < 4294967296 {
		goto cv
	}
	dI = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dI
	dJ = dH
	goto cu
cv:
	dI = 1
	goto cw
bz:
	fW = -2243003720663040
	goto bA
m:
	aE = fZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto z
bB:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dO = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	aE = base.I64_extend_i32_u(dO) | -2212217395085312
	goto z
bC:
	f2 = 9221120237041090560
	goto bD
M:
	jy = 0
	dM = Fn2544(m, jy, 4)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = dM + jz
	f3 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(r, float64(0))
	if uint64(f3) < 4294967296 {
		goto cz
	}
	dN = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dN
	dO = dM
	goto cy
cz:
	dN = 1
	goto cA
bE:
	f4 = -2243003720663040
	goto bF
n:
	aF = f7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
bG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
cB:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cC:
	aF = base.I64_extend_i32_u(dT) | -2212217395085312
	goto A
bH:
	ga = 9221120237041090560
	goto bI
N:
	jB = 0
	dR = Fn2544(m, jB, 4)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = dR + jC
	gb = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(s, float64(0))
	if uint64(gb) < 4294967296 {
		goto cD
	}
	dS = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dS
	dT = dR
	goto cC
cD:
	dS = 1
	goto cE
bJ:
	gc = -2243003720663040
	goto bK
bL:
	jH = Fn2566(m, dX, dV)
	a = m.M
	L = jH
	goto bM
o:
	aG = gg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto B
bN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	aG = base.I64_extend_i32_u(d1) | -2212217395085312
	goto B
bO:
	gj = 9221120237041090560
	goto bP
O:
	jI = 0
	dZ = Fn2544(m, jI, 4)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dZ + jJ
	gk = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(t, float64(0))
	if uint64(gk) < 4294967296 {
		goto cH
	}
	d0 = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = d0
	d1 = dZ
	goto cG
cH:
	d0 = 1
	goto cI
bQ:
	gl = -2243003720663040
	goto bR
p:
	aH = gp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto C
bS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
cJ:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cK:
	aH = base.I64_extend_i32_u(d6) | -2212217395085312
	goto C
bT:
	gs = 9221120237041090560
	goto bU
P:
	jM = 0
	d4 = Fn2544(m, jM, 4)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = d4 + jN
	gt = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(u, float64(0))
	if uint64(gt) < 4294967296 {
		goto cL
	}
	d5 = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d5
	d6 = d4
	goto cK
cL:
	d5 = 1
	goto cM
bV:
	gu = -2243003720663040
	goto bW
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, a4, g, fa, fb, fc, fd, fe, ci, ff, fg, fh, cj, ck, fi, fj int64
	var cl, fk, fl, cm, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, cn, fw int64
	var fx, co, a5, fy, fz, cp, cq, a6, cr, a7, cs, ct, ad, cu, cv, cw int64
	var fA, fB, fC, cx, a8, fD, fE, cy, cz, a9, cA, ba, cB, cC, ae, cD int64
	var cE, cF, fF, cG, cH, cI, fG, cJ, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, cK, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, cL, bb, f1 int64
	var f2, cM, cN, bc, cO, bd, cP, cQ, af, cR, cS, cT, f3, f4, f5, cU int64
	var be, f6, f7, cV, cW, bf, cX, bg, cY, cZ, ag, c0, c1, c2, f8, c3 int64
	var n, c4, f9, ga, gb, gc, gd, c5, ge, gf, gg, gh, c6, bh, gi, gj int64
	var c7, c8, bi, c9, bj, da, db, ah, dc, dd, de, gk, gl, gm, df, bk int64
	var gn, gp, dg, dh, bl, di, bm, dj, dk, ai, dl, dm, dn, gq, do, o int64
	var dp, gr, gs, gt, gu, gv, dq, gw, gx, gy, gz, L int64
	var gA, b, bn, gB, dr, gC, gD, gE, ds, dt, gF, du, aj, gG, ak, al int32
	var dv, N, dw, dx, O, bo, gH, bp, bq, gI, dy, dz, gJ, gK, gL, gM int32
	var c, br, bs, dA, dB, gN, dC, am, gO, an, ao, dD, P, dE, dF, Q int32
	var bt, gP, bu, bv, gQ, dG, f, dH, dI, bw, dJ, dK, bx, by, ap, dL int32
	var aq, ar, dM, gR, dN, dO, bz, as, gS, gT, gU, gV, h, dP, dQ, at int32
	var dR, dS, dT, au, gW, w, R, gX, gY, gZ, bA, g0, av, bB, x, g1 int32
	var g2, g3, g4, g5, bC, g6, g7, g8, g9, dU, aw, bD, y, ha, hb, hc int32
	var hd, he, z, S, hf, hg, hh, bE, hi, ax, bF, A, hj, hk, hl, hm int32
	var hn, bG, ho, hp, hq, hr, T, dV, ay, bH, az, dW, B, hs, bI, ht int32
	var dX, dY, aA, hu, dZ, d0, hv, d1, aB, hw, aC, aD, d2, U, d3, d4 int32
	var V, bJ, hx, bK, bL, hy, d5, bM, hz, bN, aE, C, d6, d7, hA, D int32
	var W, hB, hC, hD, bO, hE, d8, bP, aF, hF, hG, d9, hH, hI, hJ, hK int32
	var ea, eb, bQ, aG, hL, hM, hN, ec, hO, E, X, hP, hQ, hR, bR, hS int32
	var ed, bS, aH, hT, hU, ee, hV, hW, hX, hY, F, ef, eg, bT, p, Y int32
	var eh, q, Z, hZ, h0, h1, ei, h2, ej, bU, aI, ek, el, h3, h4, em int32
	var en, eo, h5, G, aa, h6, h7, h8, bV, h9, ep, bW, aJ, ia, ib, eq int32
	var ic, id, ie, ig, er, es, bX, aK, ih, ii, ij, et, ik, H, ab, il int32
	var im, in, bY, io, eu, bZ, aL, ip, iq, ev, ir, is, it, iu, I, ew int32
	var ex, ey, b0, b1, ez, aM, r, s, b2, eA, b3, aN, aO, aP, iv, eB int32
	var iw, eC, ix, iy, b4, b5, b6, b7, eD, iz, eE, eF, t, u, iA, iB int32
	var iC, eG, iD, eH, b8, v, iE, eI, eJ, b9, ca, eK, aQ, aR, aS, iF int32
	var eL, iG, eM, iH, iI, cb, cc, cd, ce, eN, iJ, eO, eP, eQ, eR int32
	var iK, eS, aT, iL, aU, i, eT, iM, J, cf, eU, eV, aV, eW, eX, d float64
	var eY, iN, aW, iO, aX, j, k, K, cg, eZ, aY, e0, ch, iP, aZ, iQ float64
	var a0, l, e1, a1, e2, e3, e4, e5, a2, iR, e6, e7, e8, a3, iS, iT float64
	var e9, ac float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g6, g9, hg, ho, hr, hC, hH, hK, hQ, hV, hY, h7, ic, ig, im
	_, _ = ir, iu
	e = 0
	gA = m.G0
	b = gA - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == e {
		goto u
	}
	if a4 != 7 {
		goto Z
	}
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iK) == 0 {
		goto u
	}
Z:
	bn = base.I32_wrap_i64(a4)
	if uint32(bn+-1) < 2 {
		goto v
	}
	if bn == 195 {
		goto v
	}
	if bn != 67 {
		goto aa
	}
v:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fb
	Fn1408(m, b+480, b+320, b+304, b+288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
ab:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fe
	ci = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	eS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	dr = base.I32_wrap_i64(ci)
	if dr != 72 {
		goto ac
	}
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(eS))))
	d = base.F64_convert_i32_u(gD)
b:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4674799085373358080
	gL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gL == 0 {
		goto ad
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm&4294967167 != 67 {
		goto ae
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
af:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fs
ad:
	eY = float64(0)
	if base.F64_eq(d, eY) != 0 {
		L = cm
		ac = eY
		goto c
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto ag
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	br = base.I32_trunc_sat_f64_u(iN)
	bs = c + br
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dA != -1 {
		f = dA
		goto ah
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fu
	dB = b + 192
	aW = float64(0)
	gN = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	iO = *(*float64)(unsafe.Add(a, uint32(dB)))
	am = dC + base.I32_trunc_sat_f64_u(iO)
	gO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(dC+(gO-an)+-4)))
	if ao < gN {
		j = aW
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < dD {
		bv = dD
		goto w
	}
	fv = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	P = base.I32_wrap_i64(fv)
	if 83 <= P {
		goto ai
	}
	Q = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if -1 < bt {
		goto aj
	}
	if ao < an {
		j = aW
		goto d
	}
	aX = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ao-an), base.F64_convert_i32_u(Q)))
	if base.F64_gt(aX, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(aX, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bu = base.I32_trunc_sat_f64_s(aX)
ak:
	if bu < 0 {
		j = aW
		goto d
	}
	bv = bu
w:
	j = base.F64_convert_i32_u(bv)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto y
	}
	dG = base.I32_trunc_sat_f64_s(j)
al:
	f = dG
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	if base.F64_gt(d, float64(1)) != 0 {
		goto am
	}
	k = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bw = base.I32_trunc_sat_f64_s(k)
ao:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bx = base.I32_trunc_sat_f64_s(d)
ap:
	by = 0
	if by < bx {
		goto aq
	}
	ap = by
ar:
	dL = 4
	if dL < ap {
		goto as
	}
	aq = dL
at:
	if 16777217 <= ap {
		goto au
	}
	ar = aq << 3
	dM = ar + 16
	if uint32(dM) < 8193 {
		goto av
	}
	gR = Fn2566(m, dM, 72)
	a = m.M
	h = gR
B:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	at = dQ + h
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dR = h + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if ar == dP {
		goto aw
	}
	base.MemoryFill(m, dQ+dR, int32(0), ar)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	K = base.F64_mul(d, float64(4))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	au = base.I32_trunc_sat_f64_s(K)
ax:
	if uint32(au) < 8193 {
		goto ay
	}
	gW = m.G0
	w = gW - 32
	m.G0 = w
	R = au
D:
	gX = *(*int32)(unsafe.Add(a, _consts[7]))
	if gX != 0 {
		goto az
	}
	Fn2568(m)
	a = m.M
	goto D
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 528
	return
aA:
	em = C << 1
	en = em + 6
	if uint32(en) < 8193 {
		goto aB
	}
	eo = 67
	h5 = m.G0
	G = h5 - 32
	m.G0 = G
	aa = en
E:
	h6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if h6 != 0 {
		goto aC
	}
	Fn2568(m)
	a = m.M
	goto E
u:
	Fn2564(m, 42, 5200)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	goto ab
a:
	return
ac:
	if 11 < uint32(dr+-80) {
		goto aD
	}
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(eS))))
	if ds != -1 {
		dz = ds
		goto aE
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	dt = b + 224
	aT = float64(0)
	gF = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	iL = *(*float64)(unsafe.Add(a, uint32(dt)))
	aj = du + base.I32_trunc_sat_f64_u(iL)
	gG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(du+(gG-ak)+-4)))
	if al < gF {
		i = aT
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < dv {
		bq = dv
		goto F
	}
	fh = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	N = base.I32_wrap_i64(fh)
	if 83 <= N {
		goto aF
	}
	O = 1
k:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if -1 < bo {
		goto aG
	}
	if al < ak {
		i = aT
		goto e
	}
	aU = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(O)))
	if base.F64_gt(aU, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aU, float64(2.147483648e+09)) == 0 {
		goto G
	}
	bp = base.I32_trunc_sat_f64_s(aU)
aH:
	if bp < 0 {
		i = aT
		goto e
	}
	bq = bp
F:
	i = base.F64_convert_i32_u(bq)
e:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dy = base.I32_trunc_sat_f64_s(i)
aI:
	dz = dy
aE:
	d = base.F64_convert_i32_s(dz)
	goto b
aD:
	cj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	fi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn1249(m, b+512, b+272, b+256)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = eT
	if base.I32_wrap_i64(cl) == 1 {
		J = eT
		goto aJ
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fl
	Fn1114(m, b+512, b+240)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = iM
aJ:
	cf = float64(0)
	if base.F64_gt(J, cf)|base.F64_lt(J, cf) != 1 {
		d = cf
		goto b
	}
	if base.F64_eq(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aV = J
		goto aK
	}
	eU = float64(0)
	eV = base.F64_trunc(J)
	if base.F64_eq(eV, eU) != 0 {
		d = eU
		goto b
	}
	aV = eV
aK:
	eW = float64(0)
	if base.F64_le(aV, eW) != 0 {
		d = eW
		goto b
	}
	eX = float64(9.007199254740991e+15)
	if base.F64_gt(aV, eX) != 0 {
		d = eX
		goto b
	}
	d = aV
	goto b
aF:
	if !(85 <= uint32(N)) {
		O = 2
		goto k
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto k
	}
	if N == 90 {
		goto aL
	}
	dw = 8
aM:
	if N == 89 {
		goto aN
	}
	dx = dw
aO:
	O = dx
	goto k
aL:
	dw = 4
	goto aM
aN:
	dx = 2
	goto aO
G:
	gH = Fn2553(m, aU)
	a = m.M
	bp = gH
	goto aH
aG:
	if bo*O+ak <= al {
		bq = bo
		goto F
	}
	i = aT
	goto e
H:
	gI = Fn2553(m, i)
	a = m.M
	dy = gI
	goto aI
ae:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	Fn1107(m, b+512, b+208)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto af
ag:
	Fn2564(m, 45, 33232)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(85 <= uint32(P)) {
		Q = 2
		goto j
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto j
	}
	if P == 90 {
		goto aP
	}
	dE = 8
aQ:
	if P == 89 {
		goto aR
	}
	dF = dE
aS:
	Q = dF
	goto j
aP:
	dE = 4
	goto aQ
aR:
	dF = 2
	goto aS
x:
	gP = Fn2553(m, aX)
	a = m.M
	bu = gP
	goto ak
aj:
	if bt*Q+an <= ao {
		bv = bt
		goto w
	}
	j = aW
	goto d
y:
	gQ = Fn2553(m, j)
	a = m.M
	dG = gQ
	goto al
am:
	k = base.F64_mul(base.F64_add(d, float64(-1)), base.F64_convert_i32_s(f))
	goto an
z:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aT
	}
	dH = 2147483647
aU:
	if base.F64_ne(k, k) != 0 {
		goto aV
	}
	dI = dH
aW:
	bw = dI
	goto ao
aT:
	dH = -2147483648
	goto aU
aV:
	dI = 0
	goto aW
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aX
	}
	dJ = 2147483647
aY:
	if base.F64_ne(d, d) != 0 {
		goto aZ
	}
	dK = dJ
a0:
	bx = dK
	goto ap
aX:
	dJ = -2147483648
	goto aY
aZ:
	dK = 0
	goto a0
aq:
	ap = bx
	goto ar
as:
	aq = ap
	goto at
au:
	Fn2634(m, base.I64_extend_i32_u(aq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[105]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[3]))))
	bz = dN * 12
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	if !(uint32(gS) <= uint32(as)) {
		*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4]))) = as + dO
		gT = *(*int32)(unsafe.Add(a, _consts[6]))
		gU = 72
		*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(as)>>4)))) = uint8(gU)
		h = as
		goto B
	}
	gV = Fn2566(m, dO, 72)
	a = m.M
	h = gV
	goto B
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto a1
	}
	dS = 2147483647
a2:
	if base.F64_ne(K, K) != 0 {
		goto a3
	}
	dT = dS
a4:
	au = dT
	goto ax
a1:
	dS = -2147483648
	goto a2
a3:
	dT = 0
	goto a4
f:
	if cn == 195 {
		goto a5
	}
	cg = float64(0)
a6:
	dV = 2147483647
	if uint32(T) < uint32(dV) {
		goto a7
	}
	ay = dV
a8:
	if base.F64_gt(d, float64(0)) == 0 {
		e3 = cg
		C = bw
		goto a9
	}
	bH = 0
	eZ = float64(0)
	aY = cg
	az = bw
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = eZ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	fG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fG
	dW = bH + 1
	if dW < bH {
		goto bb
	}
	B = dW
bc:
	Fn1252(m, b+512, b+176, b+160)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bI = base.I32_wrap_i64(cJ)
	if bI != 0 {
		goto bd
	}
	bN = 0
	a1 = aY
	aE = az
I:
	*(*int32)(unsafe.Add(a, uint32(c+ay+B<<2+-4))) = bN
	e2 = base.F64_convert_i32_s(B)
	if base.F64_gt(d, e2) != 0 {
		bH = B
		eZ = e2
		aY = a1
		az = aE
		goto ba
	}
	e3 = a1
	C = aE
a9:
	if base.F64_eq(e3, float64(0)) != 0 {
		goto aA
	}
	d6 = C + 6
	if uint32(d6) < 8193 {
		goto be
	}
	d7 = 195
	hA = m.G0
	D = hA - 32
	m.G0 = D
	W = d6
J:
	hB = *(*int32)(unsafe.Add(a, _consts[7]))
	if hB != 0 {
		goto bf
	}
	Fn2568(m)
	a = m.M
	goto J
ay:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[105]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[3]))))
	bD = dU * 12
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	ha = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	if uint32(ha) <= uint32(y) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4]))) = y + aw
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[6]))
	hd = 254
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(y)>>4)))) = uint8(hd)
	if aw == hb {
		T = y
		goto f
	}
	base.MemoryFill(m, c+y, int32(0), aw)
	T = y
	goto f
bh:
	T = bC
	goto f
bi:
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = g7
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	fA = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fA) >> 20)
	g8 = *(*int32)(unsafe.Add(a, _consts[108]))
	g9 = Fn2538(m, g8, 33561962, w)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4]))) = x + av
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(x)>>4)))) = uint8(g3)
	if av == 0 {
		bC = x
		goto l
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g5+x, g4, av)
	bC = x
	goto l
az:
	gY = 0
	fw = *(*int64)(unsafe.Add(a, _consts[109]))
	fx = *(*int64)(unsafe.Add(a, _consts[110]))
	co = fw + fx
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	fy = *(*int64)(unsafe.Add(a, _consts[112]))
	if fy < 51 {
		a7 = a5
		goto bk
	}
	fz = *(*int64)(unsafe.Add(a, _consts[113]))
	cp = fz << 1
	cq = 134217728
	if cp < cq {
		goto bl
	}
	a6 = cq
bm:
	if a5 < a6 {
		goto bn
	}
	cr = a5
bo:
	a7 = cr
bk:
	cs = 134217728
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(ct) < uint64(cs) {
		goto bp
	}
	ad = 0
bq:
	cu = 1048576
	if uint64(cu) < uint64(ad) {
		goto br
	}
	cv = cu
bs:
	if uint64(ad) < uint64(a7) {
		goto bt
	}
	cw = a7
bu:
	if co < cw {
		goto bv
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, co)
	a = m.M
bv:
	if uint32(R) < 8193 {
		goto bw
	}
	gZ = Fn2588(m, R, 0)
	a = m.M
	bC = gZ
	goto l
bl:
	a6 = cp
	goto bm
bn:
	cr = a6
	goto bo
bp:
	ad = int64(uint64(cs-ct) >> 2)
	goto bq
br:
	cv = ad
	goto bs
bt:
	cw = cv
	goto bu
bw:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[105]))))
	g0 = Fn2586(m, bA)
	a = m.M
	if g0 == 0 {
		goto bi
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[3]))))
	bB = bA * 12
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	if uint32(g1) <= uint32(x) {
		R = av
		goto D
	}
	goto bj
bg:
	he = m.G0
	z = he - 32
	m.G0 = z
	S = aw
K:
	hf = *(*int32)(unsafe.Add(a, _consts[7]))
	if hf != 0 {
		goto bx
	}
	Fn2568(m)
	a = m.M
	goto K
by:
	T = bG
	goto f
bz:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	fF = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[108]))
	hr = Fn2538(m, hq, 33561962, z)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4]))) = A + ax
	hk = *(*int32)(unsafe.Add(a, _consts[6]))
	hl = -2
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(A)>>4)))) = uint8(hl)
	if ax == 0 {
		bG = A
		goto m
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hn+A, hm, ax)
	bG = A
	goto m
bx:
	hg = 0
	fB = *(*int64)(unsafe.Add(a, _consts[109]))
	fC = *(*int64)(unsafe.Add(a, _consts[110]))
	cx = fB + fC
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	fD = *(*int64)(unsafe.Add(a, _consts[112]))
	if fD < 51 {
		ba = a8
		goto bB
	}
	fE = *(*int64)(unsafe.Add(a, _consts[113]))
	cy = fE << 1
	cz = 134217728
	if cy < cz {
		goto bC
	}
	a9 = cz
bD:
	if a8 < a9 {
		goto bE
	}
	cA = a8
bF:
	ba = cA
bB:
	cB = 134217728
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(cC) < uint64(cB) {
		goto bG
	}
	ae = 0
bH:
	cD = 1048576
	if uint64(cD) < uint64(ae) {
		goto bI
	}
	cE = cD
bJ:
	if uint64(ae) < uint64(ba) {
		goto bK
	}
	cF = ba
bL:
	if cx < cF {
		goto bM
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, cx)
	a = m.M
bM:
	if uint32(S) < 8193 {
		goto bN
	}
	hh = Fn2588(m, S, 0)
	a = m.M
	bG = hh
	goto m
bC:
	a9 = cy
	goto bD
bE:
	cA = a9
	goto bF
bG:
	ae = int64(uint64(cB-cC) >> 2)
	goto bH
bI:
	cE = ae
	goto bJ
bK:
	cF = cE
	goto bL
bN:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[105]))))
	hi = Fn2586(m, bE)
	a = m.M
	if hi == 0 {
		goto bz
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[3]))))
	bF = bE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	hj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	if uint32(hj) <= uint32(A) {
		S = ax
		goto K
	}
	goto bA
a5:
	cg = float64(1)
	goto a6
a7:
	ay = T
	goto a8
bb:
	B = 2147483647
	goto bc
bd:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(base.I32_trunc_sat_f64_u(e0) != 0)|base.B2i32(bI != 7) == 0 {
		bN = 0
		a1 = aY
		aE = az
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e0
	if bI&-129 != 67 {
		goto bO
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fI
bP:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	dX = B + -1
	ch = base.F64_convert_i32_s(dX)
	if 0 < B {
		aA = dX
		goto bQ
	}
	if base.F64_gt(ch, float64(0)) != 0 {
		goto bR
	}
	dY = 0
bS:
	aA = dY
bQ:
	if 2147483646 < uint32(aA) {
		goto L
	}
	if base.F64_ne(ch, base.F64_convert_i32_u(aA)) != 0 {
		goto L
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	Fn2641(m, h, aA, b+80)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
bT:
	iP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iP))))
	if dZ != -1 {
		bM = dZ
		goto bU
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fX
	d0 = b + 64
	aZ = float64(0)
	hv = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	iQ = *(*float64)(unsafe.Add(a, uint32(d0)))
	aB = d1 + base.I32_trunc_sat_f64_u(iQ)
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d1+(hw-aC)+-4)))
	if aD < hv {
		l = aZ
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if -1 < d2 {
		bL = d2
		goto M
	}
	fY = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	U = base.I32_wrap_i64(fY)
	if 83 <= U {
		goto bV
	}
	V = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bJ {
		goto bW
	}
	if aD < aC {
		l = aZ
		goto g
	}
	a0 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(a0, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(a0, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bK = base.I32_trunc_sat_f64_s(a0)
bX:
	if bK < 0 {
		l = aZ
		goto g
	}
	bL = bK
M:
	l = base.F64_convert_i32_u(bL)
g:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto O
	}
	d5 = base.I32_trunc_sat_f64_s(l)
bY:
	bM = d5
bU:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hz == 195 {
		goto bZ
	}
	e1 = float64(0)
b0:
	bN = bM
	a1 = e1
	aE = bM + az
	goto I
bO:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	Fn1107(m, b+496, b+144)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bP
bR:
	dY = -1
	goto bS
L:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ch
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	fR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	fT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	Fn1254(m, b+432, b+128, b+112, b+96)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto bT
bV:
	if !(85 <= uint32(U)) {
		V = 2
		goto n
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto n
	}
	if U == 90 {
		goto b1
	}
	d3 = 8
b2:
	if U == 89 {
		goto b3
	}
	d4 = d3
b4:
	V = d4
	goto n
b1:
	d3 = 4
	goto b2
b3:
	d4 = 2
	goto b4
N:
	hx = Fn2553(m, a0)
	a = m.M
	bK = hx
	goto bX
bW:
	if bJ*V+aC <= aD {
		bL = bJ
		goto M
	}
	l = aZ
	goto g
O:
	hy = Fn2553(m, l)
	a = m.M
	d5 = hy
	goto bY
bZ:
	e1 = aY
	goto b0
o:
	*(*int32)(unsafe.Add(a, uint32(c+F))) = C
	e4 = float64(0)
	e5 = base.F64_convert_i32_u(F)
	c3 = 195
	if base.F64_gt(d, e4) == 0 {
		L = c3
		ac = e5
		goto c
	}
	ef = 2147483647
	if uint32(F) < uint32(ef) {
		goto b5
	}
	eg = ef
b6:
	bT = c + h
	p = 0
	a2 = e4
	Y = eg
b7:
	if p < 1 {
		goto b8
	}
	if f == 0 {
		goto b9
	}
	base.MemoryCopy(m, c+Y+4, bs+4, f)
b9:
	q = p
	Z = Y + f
P:
	if 2147483646 < uint32(q) {
		goto Q
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(q)) != 0 {
		goto Q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(hZ) <= uint32(q) {
		goto p
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(h0) <= uint32(q) {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+h1+q<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
q:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
cb:
	ej = p + 1
	if ej < p {
		goto cc
	}
	bU = ej
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(c+ay+p<<2)))
	if aI == 0 {
		el = Z
		goto ce
	}
	if aI == 0 {
		goto cf
	}
	ek = 4
	iR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	base.MemoryCopy(m, c+Z+ek, c+base.I32_trunc_sat_f64_u(iR)+ek, aI)
cf:
	el = aI + Z
ce:
	e6 = base.F64_convert_i32_s(bU)
	if base.F64_gt(d, e6) != 0 {
		p = bU
		a2 = e6
		Y = el
		goto b7
	}
	L = c3
	ac = e5
	goto c
be:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[105]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[3]))))
	bQ = ea * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	if uint32(hL) <= uint32(aG) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4]))) = aG + eb
	hM = *(*int32)(unsafe.Add(a, _consts[6]))
	hN = 195
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(aG)>>4)))) = uint8(hN)
	F = aG
	goto o
ch:
	F = d9
	goto o
ci:
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hI
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	f3 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(f3) >> 20)
	hJ = *(*int32)(unsafe.Add(a, _consts[108]))
	hK = Fn2538(m, hJ, 33561962, D)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = D + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4]))) = aF + d8
	hG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(aF)>>4)))) = uint8(d7)
	d9 = aF
	goto R
bf:
	hC = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[109]))
	f0 = *(*int64)(unsafe.Add(a, _consts[110]))
	cL = fZ + f0
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	f1 = *(*int64)(unsafe.Add(a, _consts[112]))
	if f1 < 51 {
		bd = bb
		goto ck
	}
	f2 = *(*int64)(unsafe.Add(a, _consts[113]))
	cM = f2 << 1
	cN = 134217728
	if cM < cN {
		goto cl
	}
	bc = cN
cm:
	if bb < bc {
		goto cn
	}
	cO = bb
co:
	bd = cO
ck:
	cP = 134217728
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(cQ) < uint64(cP) {
		goto cp
	}
	af = 0
cq:
	cR = 1048576
	if uint64(cR) < uint64(af) {
		goto cr
	}
	cS = cR
cs:
	if uint64(af) < uint64(bd) {
		goto ct
	}
	cT = bd
cu:
	if cL < cT {
		goto cv
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, cL)
	a = m.M
cv:
	if uint32(W) < 8193 {
		goto cw
	}
	hD = Fn2588(m, W, d7)
	a = m.M
	d9 = hD
	goto R
cl:
	bc = cM
	goto cm
cn:
	cO = bc
	goto co
cp:
	af = int64(uint64(cP-cQ) >> 2)
	goto cq
cr:
	cS = af
	goto cs
ct:
	cT = cS
	goto cu
cw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[105]))))
	hE = Fn2586(m, bO)
	a = m.M
	if hE == 0 {
		goto ci
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[3]))))
	bP = bO * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	if uint32(hF) <= uint32(aF) {
		W = d8
		goto J
	}
	goto cj
cg:
	ec = 195
	hO = m.G0
	E = hO - 32
	m.G0 = E
	X = eb
S:
	hP = *(*int32)(unsafe.Add(a, _consts[7]))
	if hP != 0 {
		goto cx
	}
	Fn2568(m)
	a = m.M
	goto S
cy:
	F = ee
	goto o
cz:
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = hW
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	f8 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(f8) >> 20)
	hX = *(*int32)(unsafe.Add(a, _consts[108]))
	hY = Fn2538(m, hX, 33561962, E)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = E + 32
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4]))) = aH + ed
	hU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(aH)>>4)))) = uint8(ec)
	ee = aH
	goto T
cx:
	hQ = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[109]))
	f5 = *(*int64)(unsafe.Add(a, _consts[110]))
	cU = f4 + f5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	f6 = *(*int64)(unsafe.Add(a, _consts[112]))
	if f6 < 51 {
		bg = be
		goto cB
	}
	f7 = *(*int64)(unsafe.Add(a, _consts[113]))
	cV = f7 << 1
	cW = 134217728
	if cV < cW {
		goto cC
	}
	bf = cW
cD:
	if be < bf {
		goto cE
	}
	cX = be
cF:
	bg = cX
cB:
	cY = 134217728
	cZ = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(cZ) < uint64(cY) {
		goto cG
	}
	ag = 0
cH:
	c0 = 1048576
	if uint64(c0) < uint64(ag) {
		goto cI
	}
	c1 = c0
cJ:
	if uint64(ag) < uint64(bg) {
		goto cK
	}
	c2 = bg
cL:
	if cU < c2 {
		goto cM
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, cU)
	a = m.M
cM:
	if uint32(X) < 8193 {
		goto cN
	}
	hR = Fn2588(m, X, ec)
	a = m.M
	ee = hR
	goto T
cC:
	bf = cV
	goto cD
cE:
	cX = bf
	goto cF
cG:
	ag = int64(uint64(cY-cZ) >> 2)
	goto cH
cI:
	c1 = ag
	goto cJ
cK:
	c2 = c1
	goto cL
cN:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[105]))))
	hS = Fn2586(m, bR)
	a = m.M
	if hS == 0 {
		goto cz
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[3]))))
	bS = bR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	hT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	if uint32(hT) <= uint32(aH) {
		X = ed
		goto S
	}
	goto cA
b5:
	eg = F
	goto b6
b8:
	if -1 < p {
		q = 0
		Z = Y
		goto P
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto cO
	}
	eh = 0
cP:
	q = eh
	Z = Y
	goto P
cO:
	eh = -1
	goto cP
p:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c5
	goto q
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c4
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	gb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	Fn1249(m, b+512, b+16, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	goto cb
ca:
	if n&4398046511104 != 0 {
		ei = b + 512
		*(*int64)(unsafe.Add(a, uint32(ei)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ei))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
cc:
	bU = 2147483647
	goto cd
r:
	*(*int32)(unsafe.Add(a, uint32(c+I))) = C
	e7 = float64(0)
	e8 = base.F64_convert_i32_u(I)
	do = 67
	if base.F64_gt(d, e7) == 0 {
		L = do
		ac = e8
		goto c
	}
	ew = 2147483647
	if uint32(I) < uint32(ew) {
		goto cQ
	}
	ex = ew
cR:
	ey = f & 3
	b0 = c + h
	b1 = f << 1
	ez = 4
	aM = c + ez
	a3 = e7
	r = 0
	s = ex
cS:
	if r < 1 {
		goto cT
	}
	if cn != 195 {
		goto cU
	}
	if f < 1 {
		goto h
	}
	if uint32(f) < 4 {
		b5 = 0
		goto cV
	}
	b2 = s
	eA = 0
	b3 = br
cW:
	aN = c + b2
	aO = 4
	aP = c + b3
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aO))))
	*(*uint16)(unsafe.Add(a, uint32(aN+aO))) = uint16(iv)
	eB = 6
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aP+5))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eB))) = uint16(iw)
	eC = 8
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aP+eB))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eC))) = uint16(ix)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aP+7))))
	*(*uint16)(unsafe.Add(a, uint32(aN+10))) = uint16(iy)
	b4 = eA + aO
	if f&2147483644 != b4 {
		b2 = b2 + eC
		eA = b4
		b3 = b3 + aO
		goto cW
	}
	if ey == 0 {
		goto h
	}
	b5 = b4
cV:
	b6 = aM + br + b5
	b7 = aM + (s + b5<<1)
	eD = ey
cX:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(iz)
	eE = eD + -1
	if eE != 0 {
		b6 = b6 + 1
		b7 = b7 + 2
		eD = eE
		goto cX
	}
h:
	t = r
	u = s + b1
U:
	if 2147483646 < uint32(t) {
		goto V
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(t)) != 0 {
		goto V
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(iA) <= uint32(t) {
		goto s
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(iB) <= uint32(t) {
		goto s
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+iC+t<<3)))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
t:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gx
cZ:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gz
	eH = r + 1
	if eH < r {
		goto c0
	}
	b8 = eH
c1:
	v = *(*int32)(unsafe.Add(a, uint32(c+ay+r<<2)))
	if v == 0 {
		eR = u
		goto c2
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iE != 195 {
		goto c3
	}
	if v < 1 {
		goto i
	}
	eI = v & 3
	iS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	eJ = base.I32_trunc_sat_f64_u(iS)
	if uint32(v) < 4 {
		cc = 0
		goto c4
	}
	b9 = eJ
	ca = u
	eK = 0
c5:
	aQ = c + ca
	aR = 4
	aS = c + b9
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+aR))) = uint16(iF)
	eL = 6
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aS+5))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eL))) = uint16(iG)
	eM = 8
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eL))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eM))) = uint16(iH)
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aS+7))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+10))) = uint16(iI)
	cb = eK + aR
	if v&2147483644 != cb {
		b9 = b9 + aR
		ca = ca + eM
		eK = cb
		goto c5
	}
	if eI == 0 {
		goto i
	}
	cc = cb
c4:
	cd = aM + (cc + eJ)
	ce = aM + (u + cc<<1)
	eN = eI
c6:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(iJ)
	eO = eN + -1
	if eO != 0 {
		cd = cd + 1
		ce = ce + 2
		eN = eO
		goto c6
	}
i:
	eR = v<<1 + u
c2:
	e9 = base.F64_convert_i32_s(b8)
	if base.F64_gt(d, e9) != 0 {
		a3 = e9
		r = b8
		s = eR
		goto cS
	}
	L = do
	ac = e8
	goto c
aB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(em+13)>>3))+uint32(_consts[105]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[3]))))
	bX = er * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5])))
	if uint32(ih) <= uint32(aK) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4]))) = aK + es
	ii = *(*int32)(unsafe.Add(a, _consts[6]))
	ij = 67
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(aK)>>4)))) = uint8(ij)
	I = aK
	goto r
c8:
	I = eq
	goto r
c9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = id
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	gk = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(gk) >> 20)
	ie = *(*int32)(unsafe.Add(a, _consts[108]))
	ig = Fn2538(m, ie, 33561962, G)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = G + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4]))) = aJ + ep
	ib = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ib+int32(uint32(aJ)>>4)))) = uint8(eo)
	eq = aJ
	goto W
aC:
	h7 = 0
	gg = *(*int64)(unsafe.Add(a, _consts[109]))
	gh = *(*int64)(unsafe.Add(a, _consts[110]))
	c6 = gg + gh
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	gi = *(*int64)(unsafe.Add(a, _consts[112]))
	if gi < 51 {
		bj = bh
		goto db
	}
	gj = *(*int64)(unsafe.Add(a, _consts[113]))
	c7 = gj << 1
	c8 = 134217728
	if c7 < c8 {
		goto dc
	}
	bi = c8
dd:
	if bh < bi {
		goto de
	}
	c9 = bh
df:
	bj = c9
db:
	da = 134217728
	db = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(db) < uint64(da) {
		goto dg
	}
	ah = 0
dh:
	dc = 1048576
	if uint64(dc) < uint64(ah) {
		goto di
	}
	dd = dc
dj:
	if uint64(ah) < uint64(bj) {
		goto dk
	}
	de = bj
dl:
	if c6 < de {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, c6)
	a = m.M
dm:
	if uint32(aa) < 8193 {
		goto dn
	}
	h8 = Fn2588(m, aa, eo)
	a = m.M
	eq = h8
	goto W
dc:
	bi = c7
	goto dd
de:
	c9 = bi
	goto df
dg:
	ah = int64(uint64(da-db) >> 2)
	goto dh
di:
	dd = ah
	goto dj
dk:
	de = dd
	goto dl
dn:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[105]))))
	h9 = Fn2586(m, bV)
	a = m.M
	if h9 == 0 {
		goto c9
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[3]))))
	bW = bV * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4])))
	ia = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	if uint32(ia) <= uint32(aJ) {
		aa = ep
		goto E
	}
	goto da
c7:
	et = 67
	ik = m.G0
	H = ik - 32
	m.G0 = H
	ab = es
X:
	il = *(*int32)(unsafe.Add(a, _consts[7]))
	if il != 0 {
		goto do
	}
	Fn2568(m)
	a = m.M
	goto X
dp:
	I = ev
	goto r
dq:
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = is
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	gq = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(gq) >> 20)
	it = *(*int32)(unsafe.Add(a, _consts[108]))
	iu = Fn2538(m, it, 33561962, H)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = H + 32
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4]))) = aL + eu
	iq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(aL)>>4)))) = uint8(et)
	ev = aL
	goto Y
do:
	im = 0
	gl = *(*int64)(unsafe.Add(a, _consts[109]))
	gm = *(*int64)(unsafe.Add(a, _consts[110]))
	df = gl + gm
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	gn = *(*int64)(unsafe.Add(a, _consts[112]))
	if gn < 51 {
		bm = bk
		goto ds
	}
	gp = *(*int64)(unsafe.Add(a, _consts[113]))
	dg = gp << 1
	dh = 134217728
	if dg < dh {
		goto dt
	}
	bl = dh
du:
	if bk < bl {
		goto dv
	}
	di = bk
dw:
	bm = di
ds:
	dj = 134217728
	dk = int64(*(*uint32)(unsafe.Add(a, _consts[106])))
	if uint64(dk) < uint64(dj) {
		goto dx
	}
	ai = 0
dy:
	dl = 1048576
	if uint64(dl) < uint64(ai) {
		goto dz
	}
	dm = dl
dA:
	if uint64(ai) < uint64(bm) {
		goto dB
	}
	dn = bm
dC:
	if df < dn {
		goto dD
	}
	*(*int64)(unsafe.Add(a, _consts[109])) = 0
	Fn2587(m, df)
	a = m.M
dD:
	if uint32(ab) < 8193 {
		goto dE
	}
	in = Fn2588(m, ab, et)
	a = m.M
	ev = in
	goto Y
dt:
	bl = dg
	goto du
dv:
	di = bl
	goto dw
dx:
	ai = int64(uint64(dj-dk) >> 2)
	goto dy
dz:
	dm = ai
	goto dA
dB:
	dn = dm
	goto dC
dE:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[105]))))
	io = Fn2586(m, bY)
	a = m.M
	if io == 0 {
		goto dq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[3]))))
	bZ = bY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4])))
	ip = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	if uint32(ip) <= uint32(aL) {
		ab = eu
		goto X
	}
	goto dr
cQ:
	ex = I
	goto cR
cT:
	if -1 < r {
		t = 0
		u = s
		goto U
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto dF
	}
	eF = 0
dG:
	t = eF
	u = s
	goto U
cU:
	if b1 == 0 {
		goto h
	}
	base.MemoryCopy(m, c+s+4, bs+ez, b1)
	goto h
dF:
	eF = -1
	goto dG
s:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	goto t
V:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	gr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	gt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	Fn1249(m, b+512, b+48, b+32)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gv
	goto cZ
cY:
	if o&4398046511104 != 0 {
		eG = b + 512
		*(*int64)(unsafe.Add(a, uint32(eG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
c0:
	b8 = 2147483647
	goto c1
c3:
	eP = v << 1
	if eP == 0 {
		goto i
	}
	eQ = 4
	iT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	base.MemoryCopy(m, c+u+eQ, c+base.I32_trunc_sat_f64_u(iT)+eQ, eP)
	goto i
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, U, V, bx, by, W, bz, bA, X, Y, bB, bC, bD, bE, bF, bG int64
	var Z, aa, bH, bI, ab, ac, bJ, ad, ae, bK, bL, bM, bN, bO, bP, af int64
	var bQ, bR, bS, j, bT, bU, k, ag, ah, bV, bW, bX, ai, l, aj, bY int64
	var bZ, b0, b1, ak, b2, b3, b4, al, n, am, an, b5, b6, b7, b8, o int64
	var ao, ap, b9, ca, cb, cc, aq, ar, cd, ce, cf, cg, ch, ci, as, at int64
	var cj, ck, cl, cm, au, cn, co, av, aw, ax, ay, p, az, aA, aB, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, aC, aD, cz, cA, cB, cC, cD int64
	var cE, aE, aF, cF, cG, cH, cI, aG, cJ, cK, aH, aI, aJ, aK, q, aL int64
	var aM, aN, cL, cM, cN, cO, cP, cQ, aO, cR, cS, aP, aQ, cT, cU, cV int64
	var cW, cX, cY int64
	var cZ, b, aR, aS, C, w, c0, c1, c2, c3, r, c4, aT, x, aU, aV int32
	var aW, D, y, c5, c6, c7, c8, s, c9, aX, z, aY, aZ, A, E, t int32
	var da, db, dc, dd, de, df, a0, f, a1, a2, a3, d, B, a4, a5, a6 int32
	var dg, a7, a8, dh, a9, ba, di, dj, dk, bb, dl, dm, F, dn, do, dp int32
	var G, dq, dr, bc, ds, dt, du, dv, H, bd, dw, dx, dy, I, dz, dA int32
	var be, g, bf, dB, dC, J, h, bg, dD, dE, bh, dF, K, dG, dH, dI int32
	var bi, dJ, dK, dL, e, bj, L, dM, dN, dO, dP, dQ, u, i, v, bk int32
	var N, dR, dS, dT, bl, dU, bm, O, dV, dW, dX, bn, dY, dZ, d0, d1 int32
	var d2, P, d3, d4, d5, bo, d6, d7, d8, d9, Q, ea, eb, ec, bp, ed int32
	var ee, ef, eg, eh, ei, ej, R, bq, ek int32
	var S, T, br, el, em, en, bs, eo, ep, eq, bt, bu, er, es, et, bv float64
	var bw, eu, ev float64
	_, _, _ = dz, dK, dP
	c = 0
	cZ = m.G0
	b = cZ - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if U == c {
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[3]))))
	C = aR * 12
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(c0) <= uint32(w) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = w + aS
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	c2 = 72
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(w)>>4)))) = uint8(c2)
	r = w
K:
	c4 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aT + r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aU = r + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aT+aU, int32(0), int32(32))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[3]))))
	D = aV * 12
	y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(c5) <= uint32(y) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = y + aW
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = 72
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(y)>>4)))) = uint8(c7)
	s = y
M:
	c9 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aX + s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	aY = s + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	E = aZ * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(da) <= uint32(t) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = t + A
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	dc = -2
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(t)>>4)))) = uint8(dc)
	if A == 0 {
		a0 = t
		goto x
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, de+t, dd, A)
	f = t
O:
	if -1 < r {
		a3 = r
		goto P
	}
	S = base.F64_convert_i32_u(r)
	if base.F64_lt(S, float64(0)) != 0 {
		goto Q
	}
	a1 = 2147483647
R:
	if base.F64_ne(S, S) != 0 {
		goto S
	}
	a2 = a1
T:
	a3 = a2
P:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = d + f
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if -1 < s {
		a6 = s
		goto U
	}
	T = base.F64_convert_i32_u(s)
	if base.F64_lt(T, float64(0)) != 0 {
		goto V
	}
	a4 = 2147483647
W:
	if base.F64_ne(T, T) != 0 {
		goto X
	}
	a5 = a4
Y:
	a6 = a5
U:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a6
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 12
	br = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = br
	if f == 0 {
		goto b
	}
	dg = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a7 == dg {
		goto b
	}
	a8 = int32(uint32(f) >> 4)
	if uint32(f) < uint32(a7) {
		goto Z
	}
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = int32(uint32(f) >> 5)
	ba = dh + a9&134217472 + a9&224
	bx = *(*int64)(unsafe.Add(a, uint32(ba)))
	by = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(a8))%64))&(by^-1) == 0 {
		goto aa
	}
Z:
	di = *(*int32)(unsafe.Add(a, _consts[9]))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(f)>>9)))) = uint8(dj)
aa:
	dk = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(dk+a8))))
	if bb == 12 {
		goto b
	}
	if bb == 246 {
		goto b
	}
	dl = 12
	dm = *(*int32)(unsafe.Add(a, _consts[114]))
	F = int32(uint32(f) >> 13)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+F))))
	switch dn + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if W == 0 {
		goto d
	}
	if W != 7 {
		goto ad
	}
	el = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto d
	}
ad:
	if U != 6 {
		goto ae
	}
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(em) == 57656 {
		goto e
	}
ae:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	X = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Fn1267(m, b+960, b+608, b+592, 132808088)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if H&-129 == 67 {
		goto e
	}
	if H < 6 {
		goto e
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bd = 0
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(en) != bd) == bd {
		goto e
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	Fn1276(m, b+928, b+576, b+560)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
e:
	Z = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	Fn1249(m, b+960, b+544, b+528)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if base.I32_wrap_i64(ab) != 6 {
		goto af
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	ae = ac & 4294967295
	if ae == 72 {
		goto ag
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn1560(m, b+896, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	I = b + 496
	dz = 0
	dA = m.G0
	be = 48
	g = dA - be
	m.G0 = g
	eo = *(*float64)(unsafe.Add(a, uint32(I)))
	bO = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bP
	bf = base.I32_trunc_sat_f64_u(eo)
	Fn2641(m, bf, 4, g+16)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	dC = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(dB - dC)
	af = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = bQ
	Fn2641(m, bf, 5, g)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, _consts[115])) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[116])) = bS
	m.G0 = g + be
ag:
	ep = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = d + base.I32_trunc_sat_f64_u(ep)
	h = 0
y:
	if ae != 72 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if bg <= h {
		goto i
	}
	if uint32(bg) <= uint32(h) {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dD) <= uint32(h) {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dE+h<<3)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b3
	u = h + 1
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b4
	al = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = al
	i = base.I32_wrap_i64(al)
	if i&-129 == 67 {
		goto m
	}
	if i < 6 {
		goto m
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+880))
	v = base.I32_trunc_sat_f64_u(et)
	if base.B2i32(i == 7)&base.B2i32(v == 0) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bs) != 58376 {
		goto aj
	}
	bk = i + -67
	switch bk {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	default:
	}
	if i == 195 {
		goto z
	}
ak:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn1249(m, b+960, b+208, b+192)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
am:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	switch bk {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto an
	case 5:
		goto B
	default:
	}
	if i == 195 {
		goto A
	}
an:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn1249(m, b+960, b+144, b+128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
C:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ed != 12 {
		goto ao
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn1112(m, b+960, b+112, b+96, b+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	h = u
	goto y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aO+-1) {
		goto ap
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto n
	}
c:
	m.G0 = b + 976
	return
I:
	Fn2564(m, 42, 7680)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c3 = Fn2566(m, aS, 72)
	a = m.M
	r = c3
	goto K
L:
	c8 = Fn2566(m, aW, 72)
	a = m.M
	s = c8
	goto M
x:
	f = a0
	goto O
N:
	df = Fn2566(m, A, 0)
	a = m.M
	a0 = df
	goto x
Q:
	a1 = -2147483648
	goto R
S:
	a2 = 0
	goto T
V:
	a4 = -2147483648
	goto W
X:
	a5 = 0
	goto Y
D:
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(f)>>4)))) = uint8(dl)
	goto b
ac:
	if f&8191 != 0 {
		goto b
	}
	goto D
ab:
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[118]))
	G = dp + F*12
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if dq&8 == do {
		bc = F
		goto aq
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bc = dr
aq:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	dt = base.I32_rem_u_s(f-bc<<13, ds)
	if dt == 0 {
		goto D
	}
	goto b
a:
	return
af:
	Fn2564(m, 42, 7720)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn2564(m, 42, 7792)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	goto k
i:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bX != 0 {
		goto ar
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(er) == 0 {
		goto d
	}
ar:
	dK = 0
	dL = m.G0
	e = dL - 16
	m.G0 = e
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*float64)(unsafe.Add(a, _consts[116]))
	L = bj + base.I32_trunc_sat_f64_u(es)
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dM) < 5 {
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 4 < uint32(dN) {
		goto at
	}
as:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
f:
	dP = 0
	bY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[115])) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[116])) = bZ
	m.G0 = e + 16
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b1
	Fn1108(m, b+960, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto d
ah:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	Fn1073(m, b+864, b+480)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	K = d + base.I32_trunc_sat_f64_u(eq)
	dG = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dG) < 3 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dH) <= 2 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dI)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
p:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ah+-1) {
		goto av
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		u = h
		goto l
	}
	goto i
ai:
	if j&4398046511104 != 0 {
		bh = b + 960
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
o:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	goto p
au:
	if k&4398046511104 != 0 {
		bi = b + 752
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
av:
	if ah == 0 {
		u = h
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	dJ = Fn2550(m, b+464)
	a = m.M
	if dJ == 0 {
		u = h
		goto l
	}
	goto i
at:
	dO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bj+dO)+32))
	if l == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(e))) = aj
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = l
		goto f
	}
	if l&4398046511104 != 0 {
		Fn2545(m, e, l)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
B:
	Q = d + v
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(ea) < 2 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eb) <= 1 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+ec)+8))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	goto C
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aJ
	goto B
s:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aI
	goto g
z:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn1071(m, b+960, b+240, b+224)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cC
	goto am
t:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn1736(m, b+960, b+304, b+288, b+272, b+256)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	h = u
	goto y
E:
	P = d + v
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(d3) < 2 {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(d4) <= 1 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+d5)+8))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	goto t
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	goto E
w:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aw
	goto h
F:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	switch bm {
	case 0:
		goto G
	case 1, 2, 3, 4:
		goto ay
	case 5:
		goto E
	default:
	}
	if i == 195 {
		goto G
	}
ay:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn1249(m, b+960, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	goto t
H:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	Fn1071(m, b+960, b+432, b+416)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	goto F
m:
	Fn2564(m, 42, 7760)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bs
	bm = i + -67
	switch bm {
	case 0:
		goto H
	case 1, 2, 3, 4:
		goto az
	case 5:
		goto aA
	default:
	}
	if i == 195 {
		goto H
	}
az:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	Fn1249(m, b+960, b+400, b+384)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	goto F
al:
	N = d + v
	dR = *(*int32)(unsafe.Add(a, uint32(N)))
	if dR == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dS == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dT)))
	if n == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		bl = b + 960
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aA:
	O = d + v
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if dV == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dW == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dX)))
	if o == 0 {
		goto w
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
		goto h
	}
	if o&4398046511104 != 0 {
		bn = b + 960
		*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
G:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	cn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = co
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	Fn1071(m, b+800, b+368, b+352)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto t
u:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	goto v
ax:
	if p&4398046511104 != 0 {
		bo = b + 960
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto v
A:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn1071(m, b+832, b+176, b+160)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto C
q:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	goto r
aw:
	if q&4398046511104 != 0 {
		bp = b + 960
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
n:
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eu) == 57656 {
		goto c
	}
	aP = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn1267(m, b+960, b+48, b+32, 132808088)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if R&-129 == 67 {
		goto c
	}
	if R < 6 {
		goto c
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bq = 0
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ev) != bq) == bq {
		goto c
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn1276(m, b+928, b+16, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
ap:
	if aO == 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	ei = Fn2550(m, b+64)
	a = m.M
	if ei == 0 {
		goto c
	}
	goto n
	goto n
}
func Fn1133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, bf, x, P, ag, i, ah, bg, bh, ai, aj, bi, bj, Q, ak int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, al, am, an, n, ao, j int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, ap, bI int64
	var bJ, bK, bL, o, bM, bN, aq, bO, bP, bQ, bR, bS, ar, B, bT, bU int64
	var bV, bW, as, bX, bY, at, bZ, b0, b1, b2, b3, b4, b5, b6, k, au int64
	var b7, b8, b9, ca, cb, av, cc, cd, ce, cf, cg, ch, ci, cj, aw, ck int64
	var cl, cm, cn, co, ax, ay, cp, cq, az, cr int64
	var cs, b, d, p, ct, cu, cv, aA, cw, cx, cy, aB, cz, C, cA, cB int32
	var cC, e, aC, l, aD, cD, D, E, aE, aF, y, R, aG, aH, S, aI int32
	var aJ, aK, F, aL, aM, T, G, cE, cF, cG, cH, q, cI, aN, H, aO int32
	var cJ, U, aP, r, cK, cL, cM, aQ, cN, cO, cP, V, aR, cQ, cR, aS int32
	var cS, cT, cU, W, aT, cV, cW, cX, cY, cZ, I, c0, c1, aU, aV, z int32
	var c2, A, s, aW, t, c3, c4, c5, aX, c6, c7, X, aY, c8, c9, aZ int32
	var da, db, J, dc, dd, a0, a1, a2, a3, K, a4, Y, de, a5, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, L, Z, a6, dr, ds, dt, N, u, f, a7, aa, du, ab, a8 float64
	var ac, ad, g, ae, a9, dv, ba, bb, dw, v, af, bc, w, dx, dy, O float64
	var dz, dA, bd, be float64
	c = 0
	cs = m.G0
	b = cs - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = d + base.I32_trunc_sat_f64_u(dp)
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ct) < 2 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cu) < 2 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+cv)+8))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	Z = base.F64_reinterpret_i64(h)
	P = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Z
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cx != 0 {
		goto H
	}
G:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
c:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	ai = 4675470886977929216
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	Fn1217(m, b+896, b+608, b+592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ak = Q & 4294967295
	if ak != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if C&-129 == 67 {
		goto g
	}
	if C < 6 {
		goto g
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dr) == 0) != 0 {
		goto g
	}
	if C != 33 {
		goto I
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn1133(m, b+896, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	ds = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ds))
K:
	m.G0 = b + 912
	return
b:
	Fn2564(m, 42, 7248)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if h&4398046511104 == 0 {
		goto L
	}
	aA = b + 896
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	L = dq
	x = bf
M:
	if x == 0 {
		goto b
	}
	if x != 7 {
		Z = L
		P = x
		goto p
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto b
	}
	Z = L
	P = x
	goto p
L:
	L = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	x = int64(uint64(h)>>43) & 255
	goto M
H:
	cy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cy)))
	if i == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = ah
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		aB = b + 896
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
g:
	Fn2564(m, 42, 31784)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2564(m, 42, 48064)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2564(m, 42, 48136)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2564(m, 42, 48184)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2564(m, 42, 48256)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2564(m, 42, 31784)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2564(m, 42, 48472)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2564(m, 42, 48392)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2564(m, 42, 48312)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if ak != 6 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	Fn1729(m, b+784, b+576, b+560, b+544)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	e = base.I32_wrap_i64(al)
	if e&-129 == 67 {
		goto h
	}
	if e < 6 {
		goto h
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aC = base.I32_trunc_sat_f64_u(dt)
	if base.B2i32(e == 7)&base.B2i32(aC == 0) != 0 {
		goto h
	}
	l = d + aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD != -1 {
		F = aD
		goto r
	}
	N = float64(0)
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d+(cD-D)+-4)))
	if E < 0 {
		f = N
		goto d
	}
	if 83 <= uint32(e) {
		goto T
	}
	y = 1
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < R {
		goto U
	}
	if E < D {
		f = N
		goto d
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(y)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto s
	}
	S = base.I32_trunc_sat_f64_s(u)
V:
	if S < 0 {
		f = N
		goto d
	}
	aI = S
W:
	f = base.F64_convert_i32_u(aI)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto t
	}
	F = base.I32_trunc_sat_f64_s(f)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	a7 = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a7
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[3]))))
	T = aL * 12
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(cE) <= uint32(G) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = G + aM
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(G)>>4)))) = uint8(cG)
	q = G
Y:
	cI = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aN + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aO = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aN+aO, int32(0), int32(32))
	am = 4678165789977608192
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	aa = float64(0)
	Fn1412(m, b+896, b+528, b+512, b+496)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.I32_trunc_sat_f64_u(du)
	ab = base.F64_convert_i32_u(U)
	a8 = float64(0)
	if F != 0 {
		goto Z
	}
	ac = a8
aa:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto ab
	}
	ad = ac
ac:
	if base.F64_gt(ad, float64(0)) == 0 {
		goto ad
	}
	g = float64(0)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	switch e + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto af
	case 5:
		goto ag
	default:
	}
	if e == 195 {
		goto u
	}
af:
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	Fn1249(m, b+896, b+416, b+400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bD
v:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+768))
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	V = base.I32_wrap_i64(o)
	if V == 5 {
		goto w
	}
	if V == 67 {
		goto w
	}
	if V != 195 {
		goto O
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(d+U)+8))
	if aR == 0 {
		goto x
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	cQ = Fn1419(m, b+384)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(cQ)
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	aS = Fn1420(m, b+368, b+352, b+336)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aS == -1 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+aR+aS<<2)))
	if cT != 0 {
		goto P
	}
x:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ae
	ar = 11
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	Fn1112(m, b+880, b+320, b+304, b+288)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	Fn2649(m, b+896, q, b+272)
	a = m.M
	a9 = base.F64_add(g, float64(1))
	if base.F64_lt(a9, ad) != 0 {
		g = a9
		goto ae
	}
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if W&-129 == 67 {
		w = aa
		goto k
	}
	if W < 6 {
		w = aa
		goto k
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
		w = aa
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bW
	as = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	aT = base.I32_wrap_i64(as)
	if aT == 7 {
		goto y
	}
	if aT != 33 {
		goto ah
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	Fn1192(m, b+896, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(at+-1) {
		goto ai
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bb = float64(0)
	v = base.F64_convert_i32_u(base.F64_gt(ba, bb) | base.F64_lt(ba, bb) ^ 1)
e:
	af = float64(0)
	if base.F64_gt(v, af)|base.F64_lt(v, af) != 0 {
		goto aj
	}
	bc = float64(1)
ak:
	w = bc
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if I&-129 == 67 {
		goto i
	}
	if I < 6 {
		goto i
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dx) == 0) != 0 {
		goto i
	}
	if I != 33 {
		goto al
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn1133(m, b+896, b+192)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aU = base.I32_trunc_sat_f64_u(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(d+q)))
	z = d + aU
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c2 == 0 {
		a5 = aV
		goto an
	}
	A = 0
	O = float64(0)
	s = aV
ao:
	if -1 < A {
		t = A
		goto ap
	}
	if base.F64_gt(O, float64(0)) != 0 {
		goto aq
	}
	aW = 0
ar:
	t = aW
ap:
	if 2147483646 < uint32(t) {
		goto z
	}
	if base.F64_ne(O, base.F64_convert_i32_u(t)) != 0 {
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(c3) <= uint32(t) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(c4) <= uint32(t) {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+c5+t<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
m:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cd
at:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn1269(m, b+720, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ab
	X = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d+U)+8))
	if aY == X {
		J = X
		goto A
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	c8 = Fn1419(m, b+112)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(c8)
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	aZ = Fn1420(m, b+96, b+80, b+64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aZ == -1 {
		J = X
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+aY+aZ<<2)))
	J = base.B2i32(db != 0)
A:
	ax = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1267(m, b+896, b+48, b+32, 378559351)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	if base.I32_wrap_i64(az) != 2 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+728))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if dd|base.I32_trunc_sat_f64_u(dz) == 0 {
		goto n
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(dA) != 0 {
		goto n
	}
	if J == 0 {
		goto S
	}
	a0 = -2147483648
	if s == a0 {
		goto au
	}
	a1 = s + -1
av:
	K = a1
B:
	a4 = A + 1
	if a4 < A {
		goto aw
	}
	Y = a4
ax:
	bd = base.F64_convert_i32_s(Y)
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(bd, base.F64_convert_i32_u(de)) != 0 {
		A = Y
		O = bd
		s = K
		goto ao
	}
	a5 = K
an:
	be = float64(0)
	if base.F64_gt(w, be)|base.F64_lt(w, be) != 0 {
		goto ay
	}
	if a5 != 0 {
		goto Q
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto K
I:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn1274(m, b+896, b+16, 3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto J
T:
	if !(85 <= uint32(e)) {
		y = 2
		goto j
	}
	if !(87 <= uint32(e)) {
		y = 4
		goto j
	}
	if e == 90 {
		goto az
	}
	aE = 8
aA:
	if e == 89 {
		goto aB
	}
	aF = aE
aC:
	y = aF
	goto j
az:
	aE = 4
	goto aA
aB:
	aF = 2
	goto aC
s:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aD
	}
	aG = 2147483647
aE:
	if base.F64_ne(u, u) != 0 {
		goto aF
	}
	aH = aG
aG:
	S = aH
	goto V
U:
	if R*y+D <= E {
		aI = R
		goto W
	}
	f = N
	goto d
aD:
	aG = -2147483648
	goto aE
aF:
	aH = 0
	goto aG
t:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aH
	}
	aJ = 2147483647
aI:
	if base.F64_ne(f, f) != 0 {
		goto aJ
	}
	aK = aJ
aK:
	F = aK
	goto r
aH:
	aJ = -2147483648
	goto aI
aJ:
	aK = 0
	goto aK
X:
	cH = Fn2566(m, aM, 72)
	a = m.M
	q = cH
	goto Y
Z:
	ac = a7
	goto aa
ab:
	ad = a8
	goto ac
C:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	goto v
f:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	goto C
o:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	goto f
u:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	Fn1071(m, b+768, b+480, b+464)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto v
ag:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	r = base.I32_trunc_sat_f64_u(g)
aL:
	if 2147483646 < uint32(r) {
		goto E
	}
	if base.F64_ne(g, base.F64_convert_i32_u(r)) != 0 {
		goto E
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cK) <= uint32(r) {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cL) <= uint32(r) {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cM+r<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j
	goto f
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aN
	}
	aP = 0
aO:
	r = aP
	goto aL
aN:
	aP = -1
	goto aO
E:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	Fn1249(m, b+752, b+448, b+432)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto C
aM:
	if j&4398046511104 != 0 {
		aQ = b + 896
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
y:
	dw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dw))+4)))
	v = base.F64_convert_i32_u(cZ & 1)
	goto e
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn1257(m, b+880, b+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cY != 7 {
		v = float64(0)
		goto e
	}
	goto y
ai:
	if base.B2i32(at == 0) != 0 {
		v = base.F64_convert_i32_u(int32(1))
		goto e
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	cW = Fn2550(m, b+240)
	a = m.M
	v = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto e
aj:
	bc = af
	goto ak
al:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	Fn1274(m, b+896, b+208, 3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto am
aq:
	aW = -1
	goto ar
l:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = av
	goto m
z:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = O
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	Fn1249(m, b+896, b+176, b+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	goto at
as:
	if k&4398046511104 != 0 {
		aX = b + 896
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
n:
	if base.F64_ne(w, float64(0)) != 0 {
		K = s
		goto B
	}
	if J == 0 {
		goto R
	}
	a2 = -2147483648
	if s == a2 {
		goto aP
	}
	a3 = s + -1
aQ:
	K = a3
	goto B
au:
	a1 = a0
	goto av
aP:
	a3 = a2
	goto aQ
aw:
	Y = 2147483647
	goto ax
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, cj, ck, cl, cm, n, aF, aG, cn, co, o, cp, cq, cr, cs, aH int64
	var aI, ct, cu, p, aJ, aK, cv, cw, q, cx, cy, cz, cA, aL, cB, cC int64
	var cD, ac, cE, cF, cG, r, aM, aN, cH, cI, s, cJ, cK, cL, cM, aO int64
	var aP, cN, cO, aQ, cP, cQ, aR, aS, aT, cR, cS, aU, aV, cT, cU, aW int64
	var cV, cW, aX, aY, cX, cY, aZ, cZ, c0, c1, c2, c3, t, a0, c4, a1 int64
	var c5, c6, c7, c8, a2, a3, c9, da, a4, a5 int64
	var db, b, ad, e, dc, a6, dd, de, df, a7, dg, dh, di, dj, a8, G int32
	var dk, H, I, a9, u, ba, bb, v, ae, bc, bd, af, ag, be, bf, bg int32
	var dl, bh, dm, f, dn, bi, J, do, dp, dq, bj, ah, dr, ds, dt, du int32
	var dv, bk, bl, bm, ai, dw, dx, dy, dz, dA, dB, dC, bn, aj, bo, k int32
	var K, ak, bp, bq, br, bs, al, bt, w, am, bu, bv, bw, bx, L, an int32
	var x, by, bz, bA, ao, ap, bB, bC, bD, bE, bF, aq, N, bG, bH, dD int32
	var bI, O, ar, dE, bJ, as, bK, bL, y, bM, bN, z, bO, g, at, dF int32
	var au, A, bP, bQ, bR, bS, P, bT, dG, dH, bU, bV, B, av, dI, bW int32
	var dJ, bX, bY, dK, bZ, Q, dL, aw, ax, R, b0, b1, dM, S, ay, T int32
	var dN, b2, C, b3, b4, dO, b5, b6, dP, b7, az, dQ, dR, b8, aA, b9 int32
	var ca, D, cb, dS, dT, aB, aC, aD, dU, cc, dV, h, d, dW, dX, dY int32
	var i, cd, dZ, d0, d1, ce, d2, cf, d3, d4, d5, d6, d7 int32
	var d8, U, d9, V, ea, W, eb, X, Y, ec, j, Z, ed, l, c, aa float64
	var ee, ab, cg, ef, ch, eg, eh, ci, E, ei, F, ej float64
	_ = dZ
	aE = 0
	db = m.G0
	b = db - 576
	m.G0 = b
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = base.I32_trunc_sat_f64_u(d8)
	if ad == 0 {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if e != 33 {
		goto F
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(n) != 7 {
		V = U
		o = n
		goto m
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		V = U
		o = n
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	aF = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn1255(m, b+528, b+64, b+48)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	V = d9
	o = co
m:
	a6 = base.I32_wrap_i64(o)
	if a6 != 5 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = V
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1271(m, b+560, b+16, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 576
	return
o:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	bn = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bn == 5 {
		z = 0
		goto p
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aj = base.I32_trunc_sat_f64_u(eh)
	bo = 2147483647
	if uint32(aj) < uint32(bo) {
		goto I
	}
	k = bo
J:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(K+aj)))
	if bn != 67 {
		goto K
	}
	bp = 1
	bq = ak << (uint(bp) % 32)
	if bp <= bq {
		goto L
	}
	y = 374761393
h:
	bM = (int32(uint32(y)>>15) ^ y) * -2048144777
	bN = (int32(uint32(bM)>>13) ^ bM) * -1028477379
	z = int32(uint32(bN)>>16) ^ bN
p:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bO = base.I32_trunc_sat_f64_u(ci)
	if bO == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+504))
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	Fn1550(m, b+560, b+176)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	at = g + bO
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	au = dF * 20
	A = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bP = au + A
	if base.I32_wrap_i64(t) != 5 {
		goto M
	}
	if au < 1 {
		goto d
	}
	bQ = base.I32_trunc_sat_f64_u(E)
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto N
	}
	bS = bR
O:
	P = A
P:
	bT = g + P
	dG = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if dG != bS {
		goto Q
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bT+18))))
	if dH&255 == 5 {
		h = P
		goto e
	}
Q:
	bU = P + 20
	if bU < bP {
		P = bU
		goto P
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
c:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	Fn1257(m, b+560, b+192)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	if base.I32_wrap_i64(aZ) == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = base.I32_trunc_sat_f64_u(ef)
	bm = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	ai = Fn1068(m, b+432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ai == -1 {
		goto R
	}
	if ai < bm {
		goto S
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
f:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if dB != 0 {
		goto T
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto c
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
E:
	Fn2564(m, 42, 3136)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 11 < uint32(e+-80) {
		goto U
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(p) != 7 {
		X = W
		q = p
		goto q
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		X = W
		q = p
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aJ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn1255(m, b+528, b+256, b+240)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	X = eb
	q = cw
q:
	a7 = base.I32_wrap_i64(q)
	if a7 != 5 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	cB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	if aL&4294967167 != 67 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	Fn1211(m, b+560, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(ac) != 1 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	if ac == 1 {
		j = Y
		goto W
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	Fn1126(m, b+560, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+560))
	j = ec
W:
	if base.F64_gt(j, float64(0)) == 0 {
		goto s
	}
	if base.F64_le(j, float64(2.147483647e+09)) == 0 {
		goto s
	}
	if base.F64_eq(j, base.F64_trunc(j)) != 0 {
		goto X
	}
s:
	if base.F64_ne(base.F64_sub(j, base.F64_trunc(j)), float64(0)) != 0 {
		goto t
	}
X:
	Z = float64(0)
	dj = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = a8 + base.I32_trunc_sat_f64_u(ed)
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(a8+(dk-H)+-4)))
	if I < dj {
		c = Z
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < a9 {
		ag = a9
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(cG)
	if 83 <= u {
		goto Y
	}
	v = 1
j:
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ae {
		goto Z
	}
	if I < H {
		c = Z
		goto g
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(v)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto v
	}
	af = base.I32_trunc_sat_f64_s(l)
aa:
	if af < 0 {
		c = Z
		goto g
	}
	ag = af
u:
	c = base.F64_convert_i32_u(ag)
g:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bg = base.I32_trunc_sat_f64_s(c)
ab:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(Y, base.F64_convert_i32_s(bg)) != 0 {
		goto ac
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a:
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = V
	if a6&-129 == 67 {
		cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
		goto n
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn1107(m, b+544, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto n
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
U:
	if 66 < e {
		goto ad
	}
	if e == 7 {
		goto o
	}
	if e != 36 {
		goto c
	}
	goto i
V:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	if a7&-129 == 67 {
		cx = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
		goto r
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn1107(m, b+544, b+224)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto r
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	if !(85 <= uint32(u)) {
		v = 2
		goto j
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto j
	}
	if u == 90 {
		goto ae
	}
	ba = 8
af:
	if u == 89 {
		goto ag
	}
	bb = ba
ah:
	v = bb
	goto j
ae:
	ba = 4
	goto af
ag:
	bb = 2
	goto ah
v:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ai
	}
	bc = 2147483647
aj:
	if base.F64_ne(l, l) != 0 {
		goto ak
	}
	bd = bc
al:
	af = bd
	goto aa
Z:
	if ae*v+H <= I {
		ag = ae
		goto u
	}
	c = Z
	goto g
ai:
	bc = -2147483648
	goto aj
ak:
	bd = 0
	goto al
w:
	if base.F64_lt(c, float64(0)) != 0 {
		goto am
	}
	be = 2147483647
an:
	if base.F64_ne(c, c) != 0 {
		goto ao
	}
	bf = be
ap:
	bg = bf
	goto ab
am:
	be = -2147483648
	goto an
ao:
	bf = 0
	goto ap
ad:
	switch e + -67 {
	case 0:
		goto i
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto aq
	default:
	}
	if e == 195 {
		goto i
	}
	goto c
aq:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(r) != 7 {
		ab = aa
		s = r
		goto x
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		ab = aa
		s = r
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	aM = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	cH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	Fn1255(m, b+528, b+320, b+304)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ab = ee
	s = cI
x:
	bh = base.I32_wrap_i64(s)
	if bh != 5 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ab
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	f = Fn1068(m, b+272)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bi + ad
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(do) <= uint32(f) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dp) <= uint32(f) {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int64)(unsafe.Add(a, uint32(bi+dq+f<<3)))
	if cN == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bj + ad
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dr) <= uint32(f) {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(ds) <= uint32(f) {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int64)(unsafe.Add(a, uint32(bj+dt+f<<3))) = 0
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	if bh&-129 == 67 {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
		goto y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	Fn1107(m, b+544, b+288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
k:
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
R:
	if base.I32_wrap_i64(aQ) != 195 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
	dz = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(cg))))
	if dz != 6 {
		goto l
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	cV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	aX = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	dA = Fn2657(m, b+352, b+336)
	a = m.M
	if dA == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bm)
	goto f
S:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bl)
	ch = base.F64_convert_i32_s(ai)
	if cO != 195 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cS
	Fn1071(m, b+480, b+384, b+368)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto f
as:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	cT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	Fn1071(m, b+480, b+416, b+400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto f
l:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	goto f
I:
	k = aj
	goto J
K:
	aq = k + ak
	if ak < 4 {
		O = k
		ar = 374761393
		goto at
	}
	N = k
	bG = 374761393
au:
	bH = N + 4
	dD = *(*int32)(unsafe.Add(a, uint32(K+4+N)))
	bI = base.I32_rotl(dD*-1028477379+bG, int32(17)) * 668265263
	if N+8 <= aq {
		N = bH
		bG = bI
		goto au
	}
	O = bH
	ar = bI
at:
	if aq == O {
		as = ar
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(K+O)+4))
	bJ = -1
	as = base.I32_rotl(dE&int32(int64(bJ<<(uint((aq-O)<<3)%32))^int64(bJ))*-1028477379+ar, int32(17)) * 668265263
av:
	bK = (int32(uint32(as)>>15) ^ as) * -2048144777
	bL = (int32(uint32(bK)>>13) ^ bK) * -1028477379
	z = int32(uint32(bL)>>16) ^ bL
	goto p
L:
	br = bq + k
	bs = 0
	al = bs
	bt = bs
	w = k + 2
	am = 374761393
aw:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(K+w+2))))
	bv = int32(int64(bu&255<<(uint(al)%32)) | int64(bt))
	bw = al + 8
	if bw != 32 {
		L = bw
		an = bv
		x = am
		goto ax
	}
	bx = 0
	L = bx
	an = bx
	x = base.I32_rotl(bv*-1028477379+am, int32(17)) * 668265263
ax:
	by = int32(uint32(bu) >> 8)
	if by == 0 {
		ao = L
		ap = an
		goto ay
	}
	bz = int32(int64(by<<(uint(L)%32)) | int64(an))
	bA = L + 8
	if bA == 32 {
		goto az
	}
	ao = bA
	ap = bz
ay:
	if br <= w {
		goto aA
	}
	bD = ao
	bE = ap
	bF = x
aB:
	al = bD
	bt = bE
	w = w + 2
	am = bF
	goto aw
aA:
	if ao == 0 {
		y = x
		goto h
	}
	y = base.I32_rotl(ap*-1028477379+x, int32(17)) * 668265263
	goto h
az:
	bB = base.I32_rotl(bz*-1028477379+x, int32(17)) * 668265263
	bC = 0
	if w < br {
		bD = bC
		bE = bC
		bF = bB
		goto aB
	}
	y = bB
	goto h
aC:
	d = g + h
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dW&2 != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	if h != 0 {
		goto aC
	}
	goto d
M:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bV&8 != 0 {
		goto aE
	}
	if au < 1 {
		goto d
	}
	B = A
aF:
	av = g + B
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if dI != z {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if bW == base.I32_trunc_sat_f64_u(E) {
		h = B
		goto e
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(av+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(bW)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	dJ = Fn2657(m, b+112, b+96)
	a = m.M
	if dJ != 0 {
		h = B
		goto e
	}
aG:
	bX = B + 20
	if bX < bP {
		B = bX
		goto aF
	}
	goto d
N:
	bS = bQ
	goto O
aE:
	if bV&32 == 0 {
		goto aH
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	bY = b + 560
	dK = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(b+160)))
	Q = bZ + base.I32_trunc_sat_f64_u(ei)
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aw = bZ + dL
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	R = ax & 31
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = int32(1) << (uint(ax) % 32)
	if b1 < 16 {
		S = dK
		goto A
	}
	if 15 < uint32(R) {
		goto aI
	}
	F = base.F64_convert_i32_u(int32(5) << (uint(R) % 32))
aJ:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto B
	}
	S = base.I32_trunc_sat_f64_s(F)
A:
	ay = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if S == 0 {
		goto aK
	}
	base.MemoryFill(m, ay, int32(0), S)
aK:
	if b0 < 1 {
		goto aL
	}
	T = 0
aM:
	dN = *(*int32)(unsafe.Add(a, uint32(aw+T*20)))
	b2 = dN
aN:
	C = b2 & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if b1 < 32769 {
		goto aO
	}
	b3 = 2
	b4 = ay + int32(uint32(C)>>(uint(b3)%32))*20 + C<<(uint(b3)%32)&12
	dO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dO != 0 {
		goto C
	}
	b5 = T + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	az = b5
aP:
	if az != b0 {
		T = az
		goto aM
	}
aL:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(bY))) = a2
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = a2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	dR = dQ & 223
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(dR)
aH:
	b8 = g + A
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+19)))
	b9 = int32(int64(b8) + int64(int32(20)<<(uint(aA)%32)))
	ca = z
aQ:
	D = ca & int32(int64(int32(2)<<(uint(aA)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aA)%32) < 32769 {
		goto aR
	}
	cb = 2
	dS = *(*int32)(unsafe.Add(a, uint32(b9+int32(uint32(D)>>(uint(cb)%32))*20+D<<(uint(cb)%32)&12)))
	aB = dS
aS:
	if aB == 0 {
		goto d
	}
	aC = A + -20 + aB*20
	aD = g + aC
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dU != z {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cc == base.I32_trunc_sat_f64_u(E) {
		h = aC
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(cc)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	dV = Fn2657(m, b+144, b+128)
	a = m.M
	if dV != 0 {
		h = aC
		goto e
	}
aT:
	ca = D + 1
	goto aQ
B:
	dM = Fn2553(m, F)
	a = m.M
	S = dM
	goto A
aI:
	F = base.F64_convert_i32_s(int32(10) << (uint(R) % 32))
	goto aJ
aU:
	b7 = T + 1
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(b7)
	az = b7
	goto aP
C:
	b2 = C + 1
	goto aN
aO:
	b6 = ay + C>>3*20 + C<<1&14
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if dP == 0 {
		goto aU
	}
	goto C
aR:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b9+D>>3*20+D<<1&14))))
	aB = dT
	goto aS
aD:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = dY + 1
	ej = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = g + base.I32_trunc_sat_f64_u(ej)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cd&16 == dX {
		ce = cd
		goto aV
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = d0 + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ce = d1
aV:
	if ce&8 != 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = d2 + -1
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h != cf*20+d3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
D:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(d4)
	d5 = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d7 = d6 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(d7)
	goto aW
}
func Fn1371(m *base.Module) int32 {
	b := m.M
	var A, a, B, C, D, E, F, G, H, I, J, K int32
	var d, e, f, g, h, i, j, L, N, k, l, c, O, P, Q, R int64
	var n, o, p, q, S, T, r, s, t, u, U, V, v, w, x, y int64
	var W, X, z, Y, Z, aa, ab, ac int64
	A = m.G0
	a = A - 560
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	B = *(*int32)(unsafe.Add(b, _consts[121]))
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[121])) = 1
	e = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	Fn1257(m, a+544, a+304)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g
	h = 4675641311280234496
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h
	i = 4678844188651945984
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	L = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	Fn1564(m, a+480, a+288, a+272, a+256, 10)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 4678834293047296000
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	O = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Q = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	Fn1567(m, a+480, a+240, a+224, a+208, a+192, 3)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 4676117399815061504
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	p = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn1564(m, a+480, a+176, a+160, a+144, 10)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 4676118499326689280
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	t = 4678836492070551552
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	U = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn1564(m, a+480, a+128, a+112, a+96, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 4676120698349944832
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	x = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn1564(m, a+480, a+80, a+64, a+48, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4644477853214179328
	I = Fn1372(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(I)
	z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Y = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	Fn1564(m, a+480, a+32, a+16, a, 0)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = a + 560
	return 57680
a:
	return 0
}
func Fn1378(m *base.Module) int32 {
	b := m.M
	var a6, a, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var x, y, z, A, B, c, bx, by, bz, bA, C, D, E, d, F, bB int64
	var bC, G, H, I, e, J, bD, bE, K, L, N, O, f, bF, bG, P int64
	var Q, R, S, g, bH, bI, T, U, V, W, h, bJ, bK, X, Y, Z int64
	var aa, i, bL, bM, ab, ac, ad, ae, j, bN, bO, af, ag, ah, ai, k int64
	var bP, bQ, aj, ak, al, am, l, bR, bS, an, ao, ap, aq, n, bT, bU int64
	var ar, as, at, au, o, bV, bW, av, aw, ax, ay, p, bX, bY, az, aA int64
	var aB, aC, q, bZ, b0, aD, aE, aF, aG, r, b1, b2, aH, aI, aJ, aK int64
	var s, b3, b4, aL, aM, aN, aO, b5, b6, aP, b7, b8, b9, ca, cb, aQ int64
	var aR, aS, aT, t, cc, cd, aU, aV, aW, aX, u, ce, cf, aY, aZ, a0 int64
	var a1, v, cg, ch, a2, a3, a4, a5, w, ci, cj int64
	a6 = m.G0
	a = a6 - 2448
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = x
	a7 = *(*int32)(unsafe.Add(b, _consts[124]))
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[124])) = 1
	y = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = z
	Fn1257(m, a+2432, a+1376)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = A
	B = 4678871676442640384
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = by
	bz = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bz
	bA = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bA
	Fn1567(m, a+2368, a+1360, a+1344, a+1328, a+1312, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	C = 4674239433954820096
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = D
	E = 4678873875465895936
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	F = 4678874974977523712
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bC
	Fn1567(m, a+2368, a+1296, a+1280, a+1264, a+1248, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = 4676365889442938880
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = H
	I = 4678869477419384832
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e
	J = 4678870576931012608
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bE
	Fn1567(m, a+2368, a+1232, a+1216, a+1200, a+1184, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 4676366988954566656
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = L
	N = 4678876074489151488
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = f
	Fn1567(m, a+2368, a+1168, a+1152, a+1136, a+1120, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = 4676369187977822208
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Q
	R = 4678877174000779264
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	Fn1567(m, a+2368, a+1104, a+1088, a+1072, a+1056, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = 4676371387001077760
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = U
	V = 4678878273512407040
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bK
	Fn1567(m, a+2368, a+1040, a+1024, a+1008, a+992, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = 4676373586024333312
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4678898064721707008
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bM
	Fn1567(m, a+2368, a+976, a+960, a+944, a+928, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = 4676375785047588864
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ac
	ad = 4678859581814734848
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bO
	Fn1567(m, a+2368, a+912, a+896, a+880, a+864, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = 4676376884559216640
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ag
	ah = 4678860681326362624
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bQ
	Fn1567(m, a+2368, a+848, a+832, a+816, a+800, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = 4676377984070844416
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ak
	al = 4678861780837990400
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = l
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bS
	Fn1567(m, a+2368, a+784, a+768, a+752, a+736, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = 4676379083582472192
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ao
	ap = 4678862880349618176
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	Fn1567(m, a+2368, a+720, a+704, a+688, a+672, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = 4676380183094099968
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = as
	at = 4678863979861245952
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bW
	Fn1567(m, a+2368, a+656, a+640, a+624, a+608, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = 4676381282605727744
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	ax = 4678865079372873728
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bY
	Fn1567(m, a+2368, a+592, a+576, a+560, a+544, 3)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = 4676382382117355520
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	aB = 4678866178884501504
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b0
	Fn1567(m, a+2368, a+528, a+512, a+496, a+480, 3)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = 4676383481628983296
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aE
	aF = 4678867278396129280
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b2
	Fn1567(m, a+2368, a+464, a+448, a+432, a+416, 3)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = 4676384581140611072
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	aJ = 4678868377907757056
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b4
	Fn1567(m, a+2368, a+400, a+384, a+368, a+352, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aL = 4676025040838328320
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aM
	aN = 4678872775954268160
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aO
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	Fn1564(m, a+2368, a+336, a+320, a+304, 10)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4644477853214179328
	bq = Fn1379(m)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(bq)
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	Fn1564(m, a+2368, a+288, a+272, a+256, 0)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 4676385680652238848
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	aS = 4678876074489151488
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aT
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cd
	Fn1567(m, a+2368, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aU = 4676386780163866624
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	aW = 4678877174000779264
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cf
	Fn1567(m, a+2368, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aY = 4676387879675494400
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	a0 = 4678878273512407040
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ch
	Fn1567(m, a+2368, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a2 = 4676388979187122176
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a3
	a4 = 4678898064721707008
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a5
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	Fn1567(m, a+2368, a+48, a+32, a+16, a, 3)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = a + 2448
	return 57712
a:
	return 0
}
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, et, b, bi, bj, bk, bl, B, h, i, C, bm, ai, bn, bo, K int32
	var aj, L, bp, eu, ev, bq, N, br, ak, ew, e, bs, bt, bu, D, al int32
	var O, P, bv, bw, am, an, bx, f, by, ao, bz, bA, bB, bC, d, bD int32
	var Q, R, bE, bF, S, bG, bH, k, bI, bJ, ap, bK, bL, bM, E, bN int32
	var bO, bP, bQ, bR, ex, bS, bT, aq, T, ar, as, bU, bV, F, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8, b9, av, ca int32
	var ey, G, r, cb, cc, v, cd, ce, cf, ez, eA, eB, eC, aw, cg, ch int32
	var ci, cj, ck, ax, cl, cm, eD, cn, co, cp, ay, cq, cr, cs, ct, eE int32
	var az, cu, aA, eF, aB, aC, cv, U, eG, V, W, cw, cx, aD, aE, cy int32
	var l, cz, cA, aF, cB, cC, cD, cE, cF, cG, c, n, aG, cH, aH, eH int32
	var X, Y, Z, cI, eI, eJ, cJ, aa, ab, aI, ac, cK, cL, cM, aJ, t int32
	var cN, ad, aK, cO, ae, cP, cQ, cR, cS, aL, cT, cU, cV, cW, cX, aM int32
	var w, cY, cZ, c0, c1, c2, x, aN, c3, c4, aO, c5, c6, c7, c8, aP int32
	var c9, da, db, dc, dd, aQ, y, de, df, dg, dh, di, aR, z, dj, dk int32
	var dl, dm, H, dn, do, aS, dp, dq int32
	var dr, ds, dt, du, dv, dw, eK, eL, eM, eN, aT, dx, eO, eP, dy, dz float64
	var dA, dB, dC, aU, aV, dD, dE, dF, eQ, dG, dH, eR, aW, aX, dI, eS float64
	var o, aY, s, dJ, A, dK, dL, g, dM, eT, eU, eV, eW, aZ, dN, eX float64
	var eY, dO, a0, j, u, dP, a1, dQ, dR, dS, eZ, e0, e1, e2, e3, e4 float64
	var e5, e6, a2, dT, dU, e7, e8, dV, a3, dW, e9, dX, a4, dY, fa, fb float64
	var fc, fd, dZ, I, d0, fe, a5, d1, ff, fg, fh, fi, a6, d2, d3, fj float64
	var d4, af, d5, d6, fk, d7, a7, d8, fl, fm, fn, fo, d9, ag, ea, a8 float64
	var a9, eb, ba, ec, bb, ed, ee, bc, bd, fp, be, ef, bf, eg, fq, eh float64
	var J, ei, fr, fs float64
	var ej, p, bg, ek, el, em, en, q, bh, eo, ep, eq, er, es int64
	ah = 0
	et = m.G0
	b = et - 560
	m.G0 = b
	bi = l2 + -3
	bj = 24
	bk = base.I32_div_s(base.I32_extend16_s(bi), bj)
	bl = base.I32_extend16_s(int32(uint32(base.I32_extend16_s(bi-bk*bj))>>15) + bk)
	if ah < bl {
		goto r
	}
	B = ah
s:
	h = B*-24 + l2
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[125])))
	C = l3 + -1
	bm = i + C
	if bm < 0 {
		goto i
	}
	ai = B - C
	if bm == 0 {
		br = ah
		ak = ai
		goto t
	}
	bn = i + l3
	bo = 2
	K = b + 80
	aj = 0
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 33769024
u:
	dr = float64(0)
	bp = ai + aj
	if bp <= -1 {
		ds = dr
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	ds = base.F64_convert_i32_s(eu)
v:
	*(*float64)(unsafe.Add(a, uint32(K))) = ds
	if bp < -1 {
		dt = dr
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(L)))
	dt = base.F64_convert_i32_s(ev)
w:
	bq = 8
	*(*float64)(unsafe.Add(a, uint32(K+bq))) = dt
	N = aj + 2
	if bn&-2 != N {
		K = K + 16
		aj = N
		L = L + bq
		goto u
	}
	if bn&1 == 0 {
		goto i
	}
	br = N
	ak = ai + N
t:
	if 0 <= ak {
		goto x
	}
	du = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b+80+br<<3))) = du
i:
	e = h + -24
	bs = 0
	if bs < i {
		goto z
	}
	bt = bs
A:
	bu = 0
	D = bu
	al = l3<<3 + (b + 80) + -16
B:
	dv = float64(0)
	if C != 0 {
		goto C
	}
	an = 0
	dx = dv
D:
	bx = 3
	eO = *(*float64)(unsafe.Add(a, uint32(l0+an<<(uint(bx)%32))))
	eP = *(*float64)(unsafe.Add(a, uint32(b+80+(D+C-an)<<(uint(bx)%32))))
	dy = base.F64_add(dx, base.F64_mul(eO, eP))
E:
	*(*float64)(unsafe.Add(a, uint32(b+400+D<<3))) = dy
	if base.B2i32(D == bt) == 0 {
		D = D + 1
		al = al + 8
		goto B
	}
	f = 24 - h
	by = -998 - h
	if f < by {
		goto F
	}
	ao = by
G:
	ej = 1
	if h < -1051 {
		goto H
	}
	dz = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(ao+-1))%64))+ej)>>(uint(ej)%64)) & (base.I64_extend_i32_u(base.B2i32(ao == 53)) ^ -1))
I:
	if -999 < h {
		goto J
	}
	dA = dz
K:
	if 1047 < h {
		goto L
	}
	dB = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + 4607182418800017408)
M:
	if h < 24 {
		goto N
	}
	dC = dB
O:
	if e == 1 {
		goto P
	}
	bz = 4194303
Q:
	bA = 48 - h
	bB = b + -4
	bC = 2
	d = i
R:
	bD = d << 3
	aU = *(*float64)(unsafe.Add(a, uint32(b+400+bD)))
	if d == 0 {
		o = aU
		goto j
	}
	if d != 1 {
		goto S
	}
	bG = d
	bH = 0
	aX = aU
T:
	dI = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aX, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+bH<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, base.F64_mul(dI, float64(-1.6777216e+07))))
	eS = *(*float64)(unsafe.Add(a, uint32(b+400+bG<<3+-8)))
	o = base.F64_add(eS, dI)
j:
	if base.F64_ne(o, o) != 0 {
		aY = o
		goto e
	}
	p = base.I64_reinterpret_f64(o)
	if 9218868437227405312 <= uint64(p&9223372036854775807) {
		aY = o
		goto e
	}
	bg = p & int64(-9223372036854775807-1)
	ek = p << 1
	el = int64(uint64(ek) >> 53)
	if el == 0 {
		goto U
	}
	k = base.I32_wrap_i64(el)
V:
	if e < 0 {
		goto W
	}
	if e <= 2046-k {
		goto X
	}
	s = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), o)
a:
	dJ = base.F64_add(s, base.F64_mul(base.F64_floor(base.F64_mul(s, float64(0.125))), float64(-8)))
	E = base.I32_trunc_sat_f64_s(dJ)
	A = base.F64_sub(dJ, base.F64_convert_i32_s(E))
	bN = base.B2i32(24 < h)
	if bN == 0 {
		goto Y
	}
	bO = b + d<<2 + -4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bA) % 32)
	bR = bP - bQ<<(uint(bA)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	aq = bQ + E
	T = bR >> (uint(47-h) % 32)
Z:
	if T < 1 {
		g = A
		G = aq
		r = T
		goto c
	}
	ar = aq + 1
	as = T
aa:
	bU = 0
	if d == 1 {
		b5 = bU
		b6 = bU
		goto ab
	}
	bV = 0
	F = b
	bW = bV
	bX = bV
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bW == 0 {
		goto ad
	}
	bZ = 16777215
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ - bY
	b0 = 0
af:
	b1 = F + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b0 != 0 {
		goto ag
	}
	b3 = 16777215
ah:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - b2
	b4 = 0
	at = 1
ai:
	au = bX + 2
	if d&-2 != au {
		F = F + 8
		bW = at
		bX = au
		goto ac
	}
	if d&1 == 0 {
		av = b4
		goto k
	}
	b5 = at
	b6 = au
ab:
	b7 = b + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b5 == 0 {
		goto aj
	}
	b9 = 16777215
ak:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - b8
	av = 0
k:
	if bN == 0 {
		goto al
	}
	ca = b + d<<2 + -4
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey & bz
al:
	if as != 2 {
		g = A
		G = ar
		r = as
		goto c
	}
	dK = base.F64_sub(float64(1), A)
	if av != 0 {
		goto am
	}
	dL = base.F64_sub(dK, dC)
an:
	g = dL
	G = ar
	r = 2
c:
	if base.F64_ne(g, float64(0)) != 0 {
		goto ao
	}
	if d <= i {
		goto l
	}
	cb = d - i
	cc = cb & 3
	if 4294967292 < uint32(i-d) {
		cj = 0
		ck = d
		goto ap
	}
	v = b + -16 + d<<2
	cd = 0
	ce = cb & -4
	cf = d
aq:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	eA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = ez | (eA | (eB | (eC | cd)))
	cg = -4
	ch = cf + cg
	ci = ce + cg
	if ci != 0 {
		v = v + -16
		cd = aw
		ce = ci
		cf = ch
		goto aq
	}
	if cc == 0 {
		cp = aw
		goto ar
	}
	cj = aw
	ck = ch
ap:
	ax = bB + ck<<2
	cl = cj
	cm = cc
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = eD | cl
	co = cm + -1
	if co != 0 {
		ax = ax + -4
		cl = cn
		cm = co
		goto as
	}
	cp = cn
ar:
	if cp == 0 {
		goto l
	}
	ay = b + d<<2 + -4
	cq = d
	cr = e
at:
	cs = cq + -1
	ct = cr + -24
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eE == 0 {
		ay = ay + -4
		cq = cs
		cr = ct
		goto at
	}
	c = cs
	n = ct
m:
	if n < 0 {
		goto au
	}
	if uint32(n) <= 1023 {
		goto av
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	if c < 0 {
		goto aw
	}
	if c&1 == 0 {
		goto ax
	}
	X = c
	dP = u
ay:
	if c == 0 {
		goto az
	}
	Y = X<<3 + (b + 400) + -8
	Z = X<<2 + b + -4
	cI = X + 1
	a1 = dP
aA:
	dQ = float64(5.960464477539063e-08)
	dR = base.F64_mul(a1, dQ)
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_mul(dR, base.F64_convert_i32_s(eI))
	eJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = base.F64_mul(a1, base.F64_convert_i32_s(eJ))
	cJ = cI + -2
	if cJ != 0 {
		Y = Y + -16
		Z = Z + -8
		cI = cJ
		a1 = base.F64_mul(dR, dQ)
		goto aA
	}
az:
	aa = c
	ab = b + 400 + c<<3
aB:
	aI = c - aa
	if i < aI {
		goto aC
	}
	ac = aI
aD:
	if 0 <= ac {
		goto aE
	}
	a3 = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b+240+aI<<3))) = a3
	if 0 < aa {
		aa = aa + -1
		ab = ab + -8
		goto aB
	}
aw:
	switch l4 {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto aG
	}
	if 0 <= c {
		goto aH
	}
	ag = float64(0)
o:
	if r != 0 {
		goto aI
	}
	ea = ag
aJ:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
f:
	m.G0 = b + 560
	return G & 7
r:
	B = bl
	goto s
x:
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[126])))
	du = base.F64_convert_i32_s(ew)
	goto y
z:
	bt = i
	goto A
C:
	O = al
	P = l0
	bv = 0
	dw = dv
aK:
	eK = *(*float64)(unsafe.Add(a, uint32(P)))
	bw = 8
	eL = *(*float64)(unsafe.Add(a, uint32(O+bw)))
	eM = *(*float64)(unsafe.Add(a, uint32(P+bw)))
	eN = *(*float64)(unsafe.Add(a, uint32(O)))
	aT = base.F64_add(base.F64_add(dw, base.F64_mul(eK, eL)), base.F64_mul(eM, eN))
	am = bv + -2
	if bu-l3&-2 != am {
		O = O + -16
		P = P + 16
		bv = am
		dw = aT
		goto aK
	}
	if l3&1 == 0 {
		dy = aT
		goto E
	}
	an = 0 - am
	dx = aT
	goto D
F:
	ao = f
	goto G
H:
	dz = float64(0)
	goto I
J:
	dA = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(f)<<52)
	goto K
L:
	dB = math.Float64frombits(uint64(0x7ff0000000000000))
	goto M
N:
	dC = dA
	goto O
P:
	bz = 8388607
	goto Q
ao:
	if base.F64_ne(g, g) != 0 {
		a0 = g
		goto g
	}
	q = base.I64_reinterpret_f64(g)
	if 9218868437227405312 <= uint64(q&9223372036854775807) {
		a0 = g
		goto g
	}
	bh = q & int64(-9223372036854775807-1)
	eo = q << 1
	ep = int64(uint64(eo) >> 53)
	if ep == 0 {
		goto aL
	}
	l = base.I32_wrap_i64(ep)
aM:
	if f < 0 {
		goto aN
	}
	if f <= 2046-l {
		goto aO
	}
	j = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
b:
	if base.F64_ge(j, float64(1.6777216e+07)) == 0 {
		goto aP
	}
	cE = d + 1
	cF = 2
	cG = base.I32_trunc_sat_f64_s(base.F64_mul(j, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(cF)%32)))) = cG
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(cF)%32)))) = base.I32_trunc_sat_f64_s(base.F64_add(j, base.F64_mul(base.F64_convert_i32_s(cG), float64(-1.6777216e+07))))
	c = cE
	n = h
	goto m
S:
	Q = b + 384 + bD
	R = b
	bE = 0
	aV = aU
aQ:
	dD = float64(5.960464477539063e-08)
	dE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aV, dD)))
	dF = float64(1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(R))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_mul(dE, dF)))
	bF = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(Q+bF)))
	dG = base.F64_add(eQ, dE)
	dH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dG, dD)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = base.I32_trunc_sat_f64_s(base.F64_sub(dG, base.F64_mul(dH, dF)))
	eR = *(*float64)(unsafe.Add(a, uint32(Q)))
	aW = base.F64_add(eR, dH)
	S = bE + 2
	if d&-2 != S {
		Q = Q + -16
		R = R + bF
		bE = S
		aV = aW
		goto aQ
	}
	if d&1 == 0 {
		o = aW
		goto j
	}
	bG = d - S
	bH = S
	aX = aW
	goto T
aR:
	s = base.F64_reinterpret_i64(p - base.I64_extend_i32_u(ap)<<52)
	goto a
e:
	s = aY
	goto a
U:
	k = 11 - base.I32_wrap_i64(base.I64_clz(ek))
	goto V
W:
	bJ = 0
	ap = bJ - e
	if bJ-k < e {
		goto aR
	}
	if -52-k <= e {
		goto aS
	}
	s = base.F64_reinterpret_i64(bg)
	goto a
X:
	bI = k + e
	if !(0 < bI) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(e))%64) | bg)
		goto a
	}
	if !(0 < k) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(1-k))%64)&4503599627370495 | base.I64_extend_i32_u(bI)<<52 | bg)
		goto a
	}
	s = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + p)
	goto a
aS:
	if 0 < k {
		goto aT
	}
	em = 0
aU:
	bK = 1 - (e + k)
	if ap < bK {
		goto aV
	}
	bL = bK
aW:
	bM = bL + -1
	en = 1
	aY = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(em|p&4503599627370495)>>(uint(base.I64_extend_i32_u(bM))%64))+en)>>(uint(en)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(p) == base.I64_extend_i32_u(bM&63)))^-1)), o)
	goto e
aT:
	em = 4503599627370496
	goto aU
aV:
	bL = ap
	goto aW
Y:
	if e == 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(b+d<<2+-4)))
		aq = E
		T = ex >> 23
		goto Z
	}
	bS = 0
	if base.F64_ge(A, float64(0.5)) == bS {
		g = A
		G = E
		r = bS
		goto c
	}
	bT = E + 1
	if d != 0 {
		ar = bT
		as = 2
		goto aa
	}
	g = base.F64_sub(float64(1), A)
	G = bT
	r = 2
	goto c
ad:
	if bY != 0 {
		bZ = 16777216
		goto ae
	}
	b0 = 1
	goto af
aX:
	b4 = 1
	at = 0
	goto ai
ag:
	if b2 == 0 {
		goto aX
	}
	b3 = 16777216
	goto ah
aY:
	av = 1
	goto k
aj:
	if b8 == 0 {
		goto aY
	}
	b9 = 16777216
	goto ak
am:
	dL = dK
	goto an
l:
	az = bB + i<<(uint(bC)%32)
	cu = d
aZ:
	aA = cu + 1
	eF = *(*int32)(unsafe.Add(a, uint32(az)))
	if eF == 0 {
		az = az + -4
		cu = aA
		goto aZ
	}
	aB = d
	aC = b + 72 + (l3+d)<<3
a0:
	cv = aB + l3
	U = aB + 1
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+33769016+U<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+80+cv<<3))) = base.F64_convert_i32_s(eG)
	if C != 0 {
		goto a1
	}
	aE = 0
	dN = float64(0)
a2:
	cy = 3
	eX = *(*float64)(unsafe.Add(a, uint32(l0+aE<<(uint(cy)%32))))
	eY = *(*float64)(unsafe.Add(a, uint32(b+80+(cv-aE)<<(uint(cy)%32))))
	dO = base.F64_add(dN, base.F64_mul(eX, eY))
a3:
	*(*float64)(unsafe.Add(a, uint32(b+400+U<<3))) = dO
	if uint32(U) < uint32(aA) {
		aB = U
		aC = aC + 8
		goto a0
	}
	d = aA
	goto R
a1:
	V = aC
	W = l0
	cw = 0
	dM = float64(0)
a4:
	eT = *(*float64)(unsafe.Add(a, uint32(W)))
	cx = 8
	eU = *(*float64)(unsafe.Add(a, uint32(V+cx)))
	eV = *(*float64)(unsafe.Add(a, uint32(W+cx)))
	eW = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.F64_add(base.F64_add(dM, base.F64_mul(eT, eU)), base.F64_mul(eV, eW))
	aD = cw + -2
	if 0-l3&-2 != aD {
		V = V + -16
		W = W + 16
		cw = aD
		dM = aZ
		goto a4
	}
	if l3&1 == 0 {
		dO = aZ
		goto a3
	}
	aE = 0 - aD
	dN = aZ
	goto a2
aP:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = base.I32_trunc_sat_f64_s(j)
	c = d
	n = e
	goto m
a5:
	j = base.F64_reinterpret_i64(q - base.I64_extend_i32_u(aF)<<52)
	goto b
g:
	j = a0
	goto b
aL:
	l = 11 - base.I32_wrap_i64(base.I64_clz(eo))
	goto aM
aN:
	cA = 0
	aF = cA - f
	if cA-l < f {
		goto a5
	}
	if -52-l <= f {
		goto a6
	}
	j = base.F64_reinterpret_i64(bh)
	goto b
aO:
	cz = l + f
	if !(0 < cz) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(f))%64) | bh)
		goto b
	}
	if !(0 < l) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(1-l))%64)&4503599627370495 | base.I64_extend_i32_u(cz)<<52 | bh)
		goto b
	}
	j = base.F64_reinterpret_i64(base.I64_extend_i32_u(f)<<52 + q)
	goto b
a6:
	if 0 < l {
		goto a7
	}
	eq = 0
a8:
	cB = 1 - (f + l)
	if aF < cB {
		goto a9
	}
	cC = cB
ba:
	cD = cC + -1
	er = 1
	a0 = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(eq|q&4503599627370495)>>(uint(base.I64_extend_i32_u(cD))%64))+er)>>(uint(er)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(q) == base.I64_extend_i32_u(cD&63)))^-1)), g)
	goto g
a7:
	eq = 4503599627370496
	goto a8
a9:
	cC = aF
	goto ba
au:
	aG = 0 - n
	if 4294966273 < uint32(n) {
		goto bb
	}
	if 4294966221 <= uint32(n) {
		goto bc
	}
	u = float64(0)
	goto d
av:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(n)<<52 + 4607182418800017408)
	goto d
bc:
	cH = -1022 - n
	if aG < cH {
		goto bd
	}
	aH = cH
be:
	es = 1
	u = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(aH+-1))%64))+es)>>(uint(es)%64)) & (base.I64_extend_i32_u(base.B2i32(aH == 53)) ^ -1))
	goto d
bb:
	u = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(aG)<<52)
	goto d
bd:
	aH = aG
	goto be
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+400+c<<3))) = base.F64_mul(u, base.F64_convert_i32_s(eH))
	X = c + -1
	dP = base.F64_mul(u, float64(5.960464477539063e-08))
	goto ay
aE:
	cK = ac + 1
	cL = 3
	cM = cK & cL
	if uint32(cL) <= uint32(ac) {
		goto bf
	}
	cO = 0
	dT = float64(0)
bg:
	ae = cO << 3
	cP = cM
	dU = dT
bh:
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ab+ae)))
	dV = base.F64_add(dU, base.F64_mul(e7, e8))
	cQ = cP + -1
	if cQ != 0 {
		ae = ae + 8
		cP = cQ
		dU = dV
		goto bh
	}
	a3 = dV
	goto n
aC:
	ac = i
	goto aD
bf:
	aJ = 0
	t = aJ
	cN = aJ
	dS = float64(0)
bi:
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	e6 = *(*float64)(unsafe.Add(a, uint32(ad+24)))
	a2 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dS, base.F64_mul(eZ, e0)), base.F64_mul(e1, e2)), base.F64_mul(e3, e4)), base.F64_mul(e5, e6))
	aK = cN + -4
	if aJ-cK&-4 != aK {
		t = t + 32
		cN = aK
		dS = a2
		goto bi
	}
	if cM == 0 {
		a3 = a2
		goto n
	}
	cO = 0 - aK
	dT = a2
	goto bg
aG:
	a8 = float64(0)
	if c < 1 {
		J = a8
		goto h
	}
	dg = b + 240 + c<<3
	a9 = *(*float64)(unsafe.Add(a, uint32(dg)))
	if c&1 != 0 {
		goto bj
	}
	aR = c
	ec = a9
bk:
	if c == 1 {
		J = a8
		goto h
	}
	z = aR<<3 + (b + 240) + -16
	dj = aR + 2
	bb = ec
bl:
	ed = *(*float64)(unsafe.Add(a, uint32(z)))
	dk = z + 8
	ee = *(*float64)(unsafe.Add(a, uint32(dk)))
	bc = base.F64_add(ee, bb)
	bd = base.F64_add(ed, bc)
	*(*float64)(unsafe.Add(a, uint32(z))) = bd
	*(*float64)(unsafe.Add(a, uint32(z+16))) = base.F64_add(bb, base.F64_sub(ee, bc))
	*(*float64)(unsafe.Add(a, uint32(dk))) = base.F64_add(bc, base.F64_sub(ed, bd))
	dl = dj + -2
	if 2 < dl {
		z = z + -16
		dj = dl
		bb = bd
		goto bl
	}
	if c == 1 {
		J = a8
		goto h
	}
	dm = b + 240 + c<<3
	fp = *(*float64)(unsafe.Add(a, uint32(dm)))
	H = dm + -8
	dn = c + 1
	be = fp
bm:
	ef = *(*float64)(unsafe.Add(a, uint32(H)))
	bf = base.F64_add(ef, be)
	*(*float64)(unsafe.Add(a, uint32(H))) = bf
	*(*float64)(unsafe.Add(a, uint32(H+8))) = base.F64_add(be, base.F64_sub(ef, bf))
	do = dn + -1
	if 2 < uint32(do) {
		H = H + -8
		dn = do
		be = bf
		goto bm
	}
	aS = b + 240 + c<<3
	dp = c + 1
	eg = float64(0)
bn:
	fq = *(*float64)(unsafe.Add(a, uint32(aS)))
	eh = base.F64_add(eg, fq)
	dq = dp + -1
	if 2 < uint32(dq) {
		aS = aS + -8
		dp = dq
		eg = eh
		goto bn
	}
	J = eh
h:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if r != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ei
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	fr = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	goto f
aF:
	if 0 <= c {
		goto bp
	}
	I = float64(0)
p:
	if r != 0 {
		goto bq
	}
	d0 = I
br:
	*(*float64)(unsafe.Add(a, uint32(l1))) = d0
	fe = *(*float64)(unsafe.Add(a, uint32(b)+240))
	a5 = base.F64_sub(fe, I)
	c0 = 1
	if c < c0 {
		af = a5
		goto q
	}
	c1 = 3
	c2 = c & c1
	if uint32(c+-1) < uint32(c1) {
		c4 = c0
		d2 = a5
		goto bs
	}
	x = b + 272
	aN = 0
	d1 = a5
bt:
	ff = *(*float64)(unsafe.Add(a, uint32(x+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(x+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(x+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(x)))
	a6 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d1, ff), fg), fh), fi)
	c3 = aN + 4
	if c&2147483644 != c3 {
		x = x + 32
		aN = c3
		d1 = a6
		goto bt
	}
	if c2 == 0 {
		af = a6
		goto q
	}
	c4 = aN + 5
	d2 = a6
bs:
	aO = b + 240 + c4<<3
	c5 = c2
	d3 = d2
bu:
	fj = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, fj)
	c6 = c5 + -1
	if c6 != 0 {
		aO = aO + 8
		c5 = c6
		d3 = d4
		goto bu
	}
	af = d4
q:
	if r != 0 {
		goto bv
	}
	d5 = af
bw:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = d5
	goto f
bp:
	cR = 3
	if c&cR != cR {
		goto bx
	}
	aM = c
	a4 = float64(0)
by:
	if uint32(c) < 3 {
		I = a4
		goto p
	}
	w = aM<<3 + (b + 240) + -24
	cY = aM + 1
	dY = a4
bz:
	fa = *(*float64)(unsafe.Add(a, uint32(w+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(w+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(w+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(w)))
	dZ = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dY, fa), fb), fc), fd)
	cZ = cY + -4
	if cZ != 0 {
		w = w + -32
		cY = cZ
		dY = dZ
		goto bz
	}
	I = dZ
	goto p
bx:
	cS = 3
	aL = b + 240 + c<<(uint(cS)%32)
	cT = c
	cU = (c + 1) & cS
	dW = float64(0)
bA:
	cV = -1
	cW = cT + cV
	e9 = *(*float64)(unsafe.Add(a, uint32(aL)))
	dX = base.F64_add(dW, e9)
	cX = cU + cV
	if cX != 0 {
		aL = aL + -8
		cT = cW
		cU = cX
		dW = dX
		goto bA
	}
	aM = cW
	a4 = dX
	goto by
bq:
	d0 = base.F64_neg(I)
	goto br
bv:
	d5 = base.F64_neg(af)
	goto bw
aH:
	c7 = 3
	if c&c7 != c7 {
		goto bB
	}
	aQ = c
	a7 = float64(0)
bC:
	if uint32(c) < 3 {
		ag = a7
		goto o
	}
	y = aQ<<3 + (b + 240) + -24
	de = aQ + 1
	d8 = a7
bD:
	fl = *(*float64)(unsafe.Add(a, uint32(y+24)))
	fm = *(*float64)(unsafe.Add(a, uint32(y+16)))
	fn = *(*float64)(unsafe.Add(a, uint32(y+8)))
	fo = *(*float64)(unsafe.Add(a, uint32(y)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, fl), fm), fn), fo)
	df = de + -4
	if df != 0 {
		y = y + -32
		de = df
		d8 = d9
		goto bD
	}
	ag = d9
	goto o
bB:
	c8 = 3
	aP = b + 240 + c<<(uint(c8)%32)
	c9 = c
	da = (c + 1) & c8
	d6 = float64(0)
bE:
	db = -1
	dc = c9 + db
	fk = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, fk)
	dd = da + db
	if dd != 0 {
		aP = aP + -8
		c9 = dc
		da = dd
		d6 = d7
		goto bE
	}
	aQ = dc
	a7 = d7
	goto bC
aI:
	ea = base.F64_neg(ag)
	goto aJ
bj:
	dh = c + -1
	di = b + 240 + dh<<3
	eb = *(*float64)(unsafe.Add(a, uint32(di)))
	ba = base.F64_add(eb, a9)
	*(*float64)(unsafe.Add(a, uint32(di))) = ba
	*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_add(a9, base.F64_sub(eb, ba))
	aR = dh
	ec = ba
	goto bk
bo:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ei)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fs)
	goto f
}
